package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProbe(t *testing.T) {
	for _, mode := range []string{"success", "denied", "timeout", "wrong_chat"} {
		t.Run(mode, func(t *testing.T) {
			sends := 0
			tg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var input map[string]any
				if json.NewDecoder(r.Body).Decode(&input) != nil {
					t.Error("invalid input")
				}
				result := ""
				switch r.URL.Path {
				case "/bot123:fake/getMe":
					result = `{"id":42,"is_bot":true,"username":"test_bot"}`
				case "/bot123:fake/getChat":
					result = `{"id":-100123,"type":"channel"}`
					if mode == "wrong_chat" {
						result = `{"id":-100124,"type":"channel"}`
					}
				case "/bot123:fake/getChatMember":
					result = `{"status":"administrator","can_post_messages":true}`
					if mode == "denied" {
						result = `{"status":"member"}`
					}
				case "/bot123:fake/sendMessage":
					sends++
					if input["text"] != probeText || input["chat_id"] != float64(-100123) || input["allow_paid_broadcast"] != false {
						t.Error("unexpected send payload")
					}
					if mode == "timeout" {
						http.Error(w, "invalid upstream response", 502)
						return
					}
					result = `{"message_id":7,"chat":{"id":-100123,"type":"channel"}}`
				default:
					t.Error("unexpected API method")
					http.NotFound(w, r)
					return
				}
				w.Write([]byte(`{"ok":true,"result":` + result + `}`))
			}))
			defer tg.Close()
			s := &service{&telegramClient{tg.URL, "123:fake", tg.Client()}, config{key: strings.Repeat("a", 64), state: t.TempDir(), target: -100123}}
			request := func(method, path, body string, auth bool) *httptest.ResponseRecorder {
				w := httptest.NewRecorder()
				r := httptest.NewRequest(method, path, strings.NewReader(body))
				if auth {
					r.Header.Set("Authorization", "Bearer "+s.cfg.key)
				}
				s.routes().ServeHTTP(w, r)
				return w
			}
			if w := request("POST", "/posts/probe", `{"confirm":"telegram-probe-v1"}`, false); w.Code != 401 {
				t.Fatal(w.Code)
			}
			if w := request("POST", "/posts/probe", `{"confirm":"telegram-probe-v1","text":"other"}`, true); w.Code != 400 {
				t.Fatal(w.Code)
			}
			if w := request("GET", "/health", "", false); w.Code != 200 {
				t.Fatal(w.Code)
			}
			if w := request("GET", "/posts/probe", "", true); !strings.Contains(w.Body.String(), "not_attempted") {
				t.Fatal(w.Body.String())
			}
			w := request("POST", "/posts/probe", `{"confirm":"telegram-probe-v1"}`, true)
			if mode == "denied" || mode == "wrong_chat" {
				if w.Code != 502 || sends != 0 {
					t.Fatal(w.Code, sends)
				}
				return
			}
			if mode == "success" {
				if w.Code != 200 || !strings.Contains(w.Body.String(), `"message_id":7`) {
					t.Fatal(w.Code, w.Body.String())
				}
			} else if w.Code != 502 {
				t.Fatal(w.Code)
			}
			// Reconstruct service to prove claim survives a new instance using the same state.
			s = &service{s.client, s.cfg}
			if w := request("POST", "/posts/probe", `{"confirm":"telegram-probe-v1"}`, true); w.Code != 409 || sends != 1 {
				t.Fatal(w.Code, sends)
			}
			status := request("GET", "/posts/probe", "", true).Body.String()
			want := "sent"
			if mode == "timeout" {
				want = "attempted_outcome_unknown"
			}
			if !strings.Contains(status, want) {
				t.Fatal(status)
			}
		})
	}
}
