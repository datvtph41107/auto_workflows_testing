package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHistory(t *testing.T) {
	s := &service{cfg: config{key: strings.Repeat("a", 64), state: t.TempDir(), target: -100123}}
	request := func(query string, auth bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/posts"+query, nil)
		if auth {
			r.Header.Set("Authorization", "Bearer "+s.cfg.key)
		}
		w := httptest.NewRecorder()
		s.routes().ServeHTTP(w, r)
		return w
	}
	page := func(query string) historyPage {
		t.Helper()
		w := request(query, true)
		var p historyPage
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &p) != nil || strings.Contains(w.Body.String(), "fingerprint") {
			t.Fatal(w.Code, w.Body.String())
		}
		return p
	}
	if w := request("", false); w.Code != 401 {
		t.Fatal(w.Code)
	}
	for _, q := range []string{"?limit=0", "?limit=101", "?limit=2&limit=3", "?offset=-1", "?offset=10001", "?status=failed", "?foo=1", "?status=", "?limit=%ZZ"} {
		if w := request(q, true); w.Code != 400 {
			t.Fatal(q, w.Code)
		}
	}
	if p := page(""); p.Items == nil || len(p.Items) != 0 || p.Summary.Total != 0 || p.NextOffset != nil {
		t.Fatal(p)
	}
	at := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	for _, r := range []postResult{
		{RequestID: "older", Status: "sent", ChatID: s.cfg.target, MessageID: 7, CreatedAt: at},
		{RequestID: "b", Status: unknownStatus, ChatID: s.cfg.target, CreatedAt: at.Add(time.Hour)},
		{RequestID: "a", Status: "sent", ChatID: s.cfg.target, MessageID: 8, CreatedAt: at.Add(time.Hour)},
	} {
		if err := writePost(s.postPath(r.RequestID), postRecord{postResult: r, Fingerprint: strings.Repeat("b", 64)}, true); err != nil {
			t.Fatal(err)
		}
	}
	// Legacy probe and temporary files are not dynamic post history.
	for _, name := range []string{"probe-v1.json", ".post-temp"} {
		if err := os.WriteFile(filepath.Join(s.cfg.state, name), []byte("ignored"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	p := page("?limit=2")
	if p.Total != 3 || p.Summary != (historySummary{3, 2, 1}) || len(p.Items) != 2 || p.Items[0].RequestID != "a" || p.Items[1].RequestID != "b" || p.NextOffset == nil || *p.NextOffset != 2 {
		t.Fatal(p)
	}
	p = page("?limit=2&offset=2")
	if len(p.Items) != 1 || p.Items[0].RequestID != "older" || p.NextOffset != nil {
		t.Fatal(p)
	}
	p = page("?status=sent")
	if p.Total != 2 || p.Summary.Total != 3 || len(p.Items) != 2 || p.Items[1].RequestID != "older" {
		t.Fatal(p)
	}
	p = page("?status=attempted_outcome_unknown")
	if p.Total != 1 || len(p.Items) != 1 || p.Items[0].RequestID != "b" {
		t.Fatal(p)
	}
	if p := page("?offset=99"); p.Items == nil || len(p.Items) != 0 || p.Total != 3 || p.NextOffset != nil {
		t.Fatal(p)
	}
	// A reconstructed service has exactly the same receipts.
	s = &service{cfg: s.cfg}
	if p := page(""); p.Items[0].MessageID != 8 || p.Summary.Total != 3 {
		t.Fatal(p)
	}
	if err := os.WriteFile(s.postPath("corrupt"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if w := request("", true); w.Code != 503 || !strings.Contains(w.Body.String(), "state_unreadable") {
		t.Fatal(w.Code, w.Body.String())
	}
}
