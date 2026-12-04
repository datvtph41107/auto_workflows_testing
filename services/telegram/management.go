package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
)

// One local service instance. Serialize management requests; never wait behind
// an upstream call. The durable record blocks further changes after a crash.
var managementMu sync.Mutex

const maxOperations = 100

type operationReceipt struct {
	OperationID string     `json:"operation_id"`
	Action      string     `json:"action"`
	Status      string     `json:"status"`
	Revision    int        `json:"revision"`
	StartedAt   time.Time  `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

type messageOperation struct {
	operationReceipt
	Fingerprint string `json:"fingerprint,omitempty"`
}

type managementInput struct {
	OperationID      string `json:"operation_id"`
	ExpectedRevision *int   `json:"expected_revision"`
	MessageID        int64  `json:"message_id"`
	Confirm          string `json:"confirm"`
	Text             string `json:"text,omitempty"`
}

type managementReceipt struct {
	Post      postResult       `json:"post"`
	Operation operationReceipt `json:"operation"`
}

func validateManagement(rec postRecord) bool {
	if len(rec.Operations) > maxOperations || rec.Revision != len(rec.Operations) {
		return false
	}
	if len(rec.Operations) == 0 {
		return rec.MessageState == ""
	}
	if rec.Status != "sent" {
		return false
	}
	seen := make(map[string]bool)
	state := ""
	for i, op := range rec.Operations {
		if state == "deleted" || state == unknownStatus || !validRequestID(op.OperationID) || seen[op.OperationID] || op.Revision != i+1 || op.StartedAt.IsZero() {
			return false
		}
		seen[op.OperationID] = true
		if !((op.Action == "edit" && keyPattern.MatchString(op.Fingerprint)) || (op.Action == "delete" && op.Fingerprint == "")) {
			return false
		}
		switch op.Status {
		case unknownStatus:
			if op.CompletedAt != nil {
				return false
			}
			state = unknownStatus
		case "applied":
			if op.CompletedAt == nil || op.CompletedAt.IsZero() {
				return false
			}
			if op.Action == "edit" {
				state = "edited"
			} else {
				state = "deleted"
			}
		default:
			return false
		}
	}
	return rec.MessageState == state
}

func (c *telegramClient) changeMessage(ctx context.Context, rec postRecord, action, text string) error {
	input := map[string]any{"chat_id": rec.ChatID, "message_id": rec.MessageID}
	if action == "delete" {
		var ok bool
		if err := c.call(ctx, "deleteMessage", input, &ok); err != nil {
			return err
		}
		if !ok {
			return errors.New("unexpected delete result")
		}
		return nil
	}
	input["text"] = text
	var m message
	if err := c.call(ctx, "editMessageText", input, &m); err != nil {
		return err
	}
	if m.ID != rec.MessageID || m.Chat.ID != rec.ChatID || m.Chat.Type != "channel" {
		return errors.New("unexpected edit result")
	}
	return nil
}

func (s *service) operations(w http.ResponseWriter, r *http.Request) {
	rec, ok := s.managementPost(w, r)
	if !ok {
		return
	}
	ops := make([]operationReceipt, 0, len(rec.Operations))
	for _, op := range rec.Operations {
		ops = append(ops, op.operationReceipt)
	}
	respond(w, 200, map[string]any{"post": rec.postResult, "operations": ops})
}

func (s *service) managementPost(w http.ResponseWriter, r *http.Request) (postRecord, bool) {
	id := r.PathValue("request_id")
	if !validRequestID(id) {
		problem(w, 400, "invalid_request_id")
		return postRecord{}, false
	}
	rec, err := readPost(s.postPath(id), id)
	if errors.Is(err, os.ErrNotExist) {
		problem(w, 404, "post_not_found")
		return postRecord{}, false
	}
	if err != nil || rec.ChatID != s.cfg.target {
		problem(w, 503, "state_unreadable")
		return postRecord{}, false
	}
	return rec, true
}

func (s *service) manage(w http.ResponseWriter, r *http.Request) {
	action := "edit"
	if r.Method == http.MethodDelete {
		action = "delete"
	}
	id := r.PathValue("request_id")
	r.Body = http.MaxBytesReader(w, r.Body, 32768)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	var in managementInput
	if d.Decode(&in) != nil || d.Decode(new(any)) != io.EOF || !validRequestID(id) || !validRequestID(in.OperationID) || in.ExpectedRevision == nil || *in.ExpectedRevision < 0 || in.MessageID <= 0 || in.Confirm != action+":"+id || (action == "edit" && (strings.TrimSpace(in.Text) == "" || len(utf16.Encode([]rune(in.Text))) > 4096)) || (action == "delete" && in.Text != "") {
		problem(w, 400, "invalid_management_request")
		return
	}
	if !managementMu.TryLock() {
		problem(w, 409, "management_busy")
		return
	}
	defer managementMu.Unlock()
	rec, ok := s.managementPost(w, r)
	if !ok {
		return
	}
	fingerprint := ""
	if action == "edit" {
		sum := sha256.Sum256([]byte(in.Text))
		fingerprint = hex.EncodeToString(sum[:])
	}
	if rec.Status != "sent" || rec.MessageID != in.MessageID {
		problem(w, 409, "message_mismatch_or_not_sent")
		return
	}
	for _, op := range rec.Operations {
		if op.OperationID != in.OperationID {
			continue
		}
		if op.Action != action || op.Fingerprint != fingerprint || op.Revision-1 != *in.ExpectedRevision {
			problem(w, 409, "operation_id_conflict")
			return
		}
		code := 200
		if op.Status != "applied" {
			code = 409
		}
		respond(w, code, managementReceipt{rec.postResult, op.operationReceipt})
		return
	}
	if rec.Revision != *in.ExpectedRevision || rec.MessageState == "deleted" || rec.MessageState == unknownStatus || len(rec.Operations) >= maxOperations {
		problem(w, 409, "message_state_conflict")
		return
	}
	if action == "delete" && time.Since(rec.CreatedAt) >= 48*time.Hour {
		problem(w, 409, "delete_window_expired")
		return
	}
	if action == "edit" {
		current := rec.Fingerprint
		if len(rec.Operations) > 0 {
			current = rec.Operations[len(rec.Operations)-1].Fingerprint
		}
		if current == fingerprint {
			problem(w, 409, "message_not_changed")
			return
		}
	}
	if _, err := s.client.check(r.Context(), s.cfg.target); err != nil {
		upstreamError(w, err)
		return
	}
	rec.Revision++
	rec.MessageState = unknownStatus
	op := messageOperation{operationReceipt: operationReceipt{OperationID: in.OperationID, Action: action, Status: unknownStatus, Revision: rec.Revision, StartedAt: time.Now().UTC()}, Fingerprint: fingerprint}
	rec.Operations = append(rec.Operations, op)
	if err := writePost(s.postPath(id), rec, false); err != nil {
		problem(w, 503, "operation_claim_failed")
		return
	}
	if err := s.client.changeMessage(r.Context(), rec, action, in.Text); err != nil {
		upstreamError(w, err)
		return
	}
	now := time.Now().UTC()
	op.Status, op.CompletedAt = "applied", &now
	rec.Operations[len(rec.Operations)-1] = op
	rec.MessageState = "edited"
	if action == "delete" {
		rec.MessageState = "deleted"
	}
	if err := writePost(s.postPath(id), rec, false); err != nil {
		problem(w, 503, "operation_applied_but_state_write_failed")
		return
	}
	respond(w, 200, managementReceipt{rec.postResult, op.operationReceipt})
}
