package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"syscall"
	"time"
)

var tokenPattern = regexp.MustCompile(`^[0-9]+:[A-Za-z0-9_-]+$`)
var keyPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

type config struct {
	token, key, state string
	target            int64
}

func loadConfig() (config, error) {
	c := config{token: os.Getenv("TELEGRAM_BOT_TOKEN"), key: os.Getenv("INTERNAL_API_KEY"), state: os.Getenv("STATE_DIR")}
	target, err := strconv.ParseInt(os.Getenv("TELEGRAM_CHAT_ID"), 10, 64)
	if err != nil || target >= 0 || !tokenPattern.MatchString(c.token) || !keyPattern.MatchString(c.key) || c.state == "" {
		return config{}, errors.New("invalid token, internal key, negative channel ID or state directory configuration")
	}
	c.target = target
	return c, nil
}

type service struct {
	client *telegramClient
	cfg    config
}
type record struct {
	Status    string `json:"status"`
	ChatID    int64  `json:"chat_id"`
	MessageID int64  `json:"message_id,omitempty"`
}

func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Print("response write failed")
	}
}
func problem(w http.ResponseWriter, status int, code string) {
	respond(w, status, map[string]string{"error": code})
}
func upstreamError(w http.ResponseWriter, err error) {
	var api *apiError
	if errors.As(err, &api) {
		respond(w, http.StatusBadGateway, map[string]any{"error": "telegram_rejected", "telegram_code": api.Code, "retry_after": api.RetryAfter})
		return
	}
	problem(w, http.StatusBadGateway, "telegram_check_or_transport_failed")
}
func (s *service) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+s.cfg.key)) != 1 {
			problem(w, 401, "unauthorized")
			return
		}
		next(w, r)
	}
}
func (s *service) path() string { return filepath.Join(s.cfg.state, "probe-v1.json") }
func (s *service) check(w http.ResponseWriter, r *http.Request) {
	result, err := s.client.check(r.Context(), s.cfg.target)
	if err != nil {
		upstreamError(w, err)
		return
	}
	respond(w, 200, result)
}
func (s *service) status(w http.ResponseWriter, r *http.Request) {
	b, err := os.ReadFile(s.path())
	if errors.Is(err, os.ErrNotExist) {
		respond(w, 200, map[string]string{"status": "not_attempted"})
		return
	}
	var result record
	if err != nil || json.Unmarshal(b, &result) != nil {
		problem(w, 503, "state_unreadable")
		return
	}
	respond(w, 200, result)
}
func (s *service) send(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 256)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	var input struct {
		Confirm string `json:"confirm"`
	}
	if d.Decode(&input) != nil || input.Confirm != "telegram-probe-v1" || d.Decode(new(any)) != io.EOF {
		problem(w, 400, "invalid_probe_confirmation")
		return
	}
	if _, err := s.client.check(r.Context(), s.cfg.target); err != nil {
		upstreamError(w, err)
		return
	}
	// Durable one-shot claim. Never retry a claimed send, including timeout/crash.
	f, err := os.OpenFile(s.path(), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) {
		problem(w, 409, "probe_already_attempted")
		return
	}
	if err != nil {
		problem(w, 503, "state_claim_failed")
		return
	}
	err = json.NewEncoder(f).Encode(record{Status: "attempted_outcome_unknown", ChatID: s.cfg.target})
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		problem(w, 503, "state_claim_failed")
		return
	}
	// Flush the directory entry before the external side effect.
	dir, err := os.Open(s.cfg.state)
	if err != nil {
		problem(w, 503, "state_claim_failed")
		return
	}
	err = dir.Sync()
	dir.Close()
	if err != nil {
		problem(w, 503, "state_claim_failed")
		return
	}
	m, err := s.client.sendProbe(r.Context(), s.cfg.target)
	if err != nil {
		upstreamError(w, err)
		return
	}
	result := record{Status: "sent", ChatID: m.Chat.ID, MessageID: m.ID}
	tmp, err := os.CreateTemp(s.cfg.state, ".result-")
	if err != nil {
		problem(w, 503, "sent_but_state_write_failed")
		return
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(result)
	if err == nil {
		err = tmp.Sync()
	}
	closeErr = tmp.Close()
	if err != nil || closeErr != nil || os.Rename(tmp.Name(), s.path()) != nil {
		problem(w, 503, "sent_but_state_write_failed")
		return
	}
	respond(w, 200, result)
}
func (s *service) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		respond(w, 200, map[string]string{"status": "ok", "service": "telegram-service"})
	})
	mux.HandleFunc("GET /bot/check", s.auth(s.check))
	mux.HandleFunc("GET /posts/probe", s.auth(s.status))
	mux.HandleFunc("POST /posts/probe", s.auth(s.send))
	mux.HandleFunc("POST /posts", s.auth(s.publish))
	mux.HandleFunc("GET /posts", s.auth(s.listPosts))
	mux.HandleFunc("GET /posts/{request_id}", s.auth(s.getPost))
	mux.HandleFunc("PATCH /posts/{request_id}", s.auth(s.manage))
	mux.HandleFunc("DELETE /posts/{request_id}", s.auth(s.manage))
	mux.HandleFunc("GET /posts/{request_id}/operations", s.auth(s.operations))
	return mux
}
func main() {
	cfg, err := loadConfig()
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(cfg.state, 0700); err != nil {
		log.Fatal("state directory unavailable")
	}
	client := &telegramClient{base: "https://api.telegram.org", token: cfg.token, http: &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	srv := &http.Server{Addr: ":8080", Handler: (&service{client, cfg}).routes(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 8192}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe() }()
	log.Print("telegram service listening on :8080")
	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("server failed")
		}
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		if srv.Shutdown(shutdown) != nil {
			log.Fatal("shutdown failed")
		}
		if err := <-done; !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("server failed")
		}
	}
}
