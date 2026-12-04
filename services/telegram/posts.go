package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf16"
)

var requestIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

const unknownStatus = "attempted_outcome_unknown"

type postInput struct {
	RequestID string `json:"request_id"`
	Channel   string `json:"channel"`
	Text      string `json:"text"`
}

type postResult struct {
	RequestID    string    `json:"request_id"`
	Status       string    `json:"status"`
	ChatID       int64     `json:"chat_id"`
	MessageID    int64     `json:"message_id,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	Revision     int       `json:"revision"`
	MessageState string    `json:"message_state,omitempty"`
}

type postRecord struct {
	postResult
	Fingerprint string             `json:"fingerprint"`
	Operations  []messageOperation `json:"operations,omitempty"`
}

func validRequestID(id string) bool { return id != "probe" && requestIDPattern.MatchString(id) }

func (s *service) postPath(id string) string { return filepath.Join(s.cfg.state, "post-"+id+".json") }

func readPost(path string, id string) (postRecord, error) {
	var rec postRecord
	b, err := os.ReadFile(path)
	if err != nil {
		return rec, err
	}
	if json.Unmarshal(b, &rec) != nil || rec.RequestID != id || rec.ChatID >= 0 || rec.CreatedAt.IsZero() || !keyPattern.MatchString(rec.Fingerprint) || !((rec.Status == "sent" && rec.MessageID > 0) || (rec.Status == unknownStatus && rec.MessageID == 0)) {
		return postRecord{}, errors.New("invalid post record")
	}
	if !validateManagement(rec) {
		return postRecord{}, errors.New("invalid management history")
	}
	return rec, nil
}

// Write and sync a complete file before publishing it. Link is an exclusive
// claim; rename replaces only our own claim. Both stay on the same volume.
func writePost(path string, rec postRecord, claim bool) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".post-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(rec)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if claim {
		err = os.Link(f.Name(), path)
	} else {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		return err
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

func (s *service) getPost(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("request_id")
	if !validRequestID(id) {
		problem(w, 400, "invalid_request_id")
		return
	}
	rec, err := readPost(s.postPath(id), id)
	if errors.Is(err, os.ErrNotExist) {
		problem(w, 404, "post_not_found")
		return
	}
	if err != nil {
		problem(w, 503, "state_unreadable")
		return
	}
	respond(w, 200, rec.postResult)
}

// A replay returns the previous receipt, never another external send.
func existingPost(w http.ResponseWriter, path string, wanted postRecord) bool {
	rec, err := readPost(path, wanted.RequestID)
	if errors.Is(err, os.ErrNotExist) {
		return false
	}
	if err != nil {
		problem(w, 503, "state_unreadable")
		return true
	}
	if rec.Fingerprint != wanted.Fingerprint || rec.ChatID != wanted.ChatID {
		problem(w, 409, "request_id_conflict")
		return true
	}
	if rec.Status != "sent" {
		respond(w, 409, rec.postResult)
		return true
	}
	respond(w, 200, rec.postResult)
	return true
}

func (s *service) publish(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 32768)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	var in postInput
	if d.Decode(&in) != nil || d.Decode(new(any)) != io.EOF || !validRequestID(in.RequestID) || in.Channel != "engineering" || strings.TrimSpace(in.Text) == "" || len(utf16.Encode([]rune(in.Text))) > 4096 {
		problem(w, 400, "invalid_post")
		return
	}
	sum := sha256.Sum256([]byte(in.Text))
	rec := postRecord{postResult: postResult{RequestID: in.RequestID, Status: unknownStatus, ChatID: s.cfg.target, CreatedAt: time.Now().UTC()}, Fingerprint: hex.EncodeToString(sum[:])}
	path := s.postPath(in.RequestID)
	if existingPost(w, path, rec) {
		return
	}
	if _, err := s.client.check(r.Context(), s.cfg.target); err != nil {
		upstreamError(w, err)
		return
	}
	if err := writePost(path, rec, true); err != nil {
		if errors.Is(err, os.ErrExist) && existingPost(w, path, rec) {
			return
		}
		problem(w, 503, "state_claim_failed")
		return
	}
	// The claim is durable. On any ambiguous upstream failure, do not resend.
	m, err := s.client.sendText(r.Context(), s.cfg.target, in.Text)
	if err != nil {
		upstreamError(w, err)
		return
	}
	rec.Status, rec.MessageID = "sent", m.ID
	if err := writePost(path, rec, false); err != nil {
		problem(w, 503, "sent_but_state_write_failed")
		return
	}
	respond(w, 201, rec.postResult)
}
