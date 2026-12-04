package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestPublishing(t *testing.T) {
	for _, mode := range []string{"success", "denied", "public", "rejected", "malformed"} {
		t.Run(mode, func(t *testing.T) {
			var sends atomic.Int32
			tg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var input map[string]any
				if json.NewDecoder(r.Body).Decode(&input) != nil {
					t.Error("invalid input")
				}
				var result string
				switch r.URL.Path {
				case "/bot123:fake/getMe":
					result = `{"id":42,"is_bot":true,"username":"test_bot"}`
				case "/bot123:fake/getChat":
					result = `{"id":-100123,"type":"channel"}`
					if mode == "public" {
						result = `{"id":-100123,"type":"channel","username":"public_test"}`
					}
				case "/bot123:fake/getChatMember":
					result = `{"status":"administrator","can_post_messages":true}`
					if mode == "denied" {
						result = `{"status":"member"}`
					}
				case "/bot123:fake/sendMessage":
					sends.Add(1)
					if input["text"] != "dynamic test" || input["chat_id"] != float64(-100123) || input["allow_paid_broadcast"] != false {
						t.Error("unexpected send payload")
					}
					if mode == "rejected" {
						w.WriteHeader(429)
						w.Write([]byte(`{"ok":false,"error_code":429,"parameters":{"retry_after":10}}`))
						return
					}
					if mode == "malformed" {
						w.Write([]byte("invalid"))
						return
					}
					result = `{"message_id":8,"chat":{"id":-100123,"type":"channel"}}`
				default:
					t.Error("unexpected method")
					http.NotFound(w, r)
					return
				}
				w.Write([]byte(`{"ok":true,"result":` + result + `}`))
			}))
			defer tg.Close()
			s := &service{&telegramClient{tg.URL, "123:fake", tg.Client()}, config{key: strings.Repeat("a", 64), state: t.TempDir(), target: -100123}}
			request := func(s *service, method, path, body string, auth bool) *httptest.ResponseRecorder {
				r := httptest.NewRequest(method, path, strings.NewReader(body))
				if auth {
					r.Header.Set("Authorization", "Bearer "+s.cfg.key)
				}
				w := httptest.NewRecorder()
				s.routes().ServeHTTP(w, r)
				return w
			}
			const input = `{"request_id":"job-1","channel":"engineering","text":"dynamic test"}`
			post := func(body string, auth bool) *httptest.ResponseRecorder {
				return request(s, "POST", "/posts", body, auth)
			}
			if w := post(input, false); w.Code != 401 {
				t.Fatal(w.Code)
			}
			for _, body := range []string{`{"request_id":"../bad","channel":"engineering","text":"test"}`, `{"request_id":"probe","channel":"engineering","text":"test"}`, `{"request_id":"job-1","channel":"other","text":"test"}`, `{"request_id":"job-1","channel":"engineering","text":"  "}`, `{"request_id":"job-1","channel":"engineering","text":"` + strings.Repeat("😀", 2049) + `"}`, input + ` {}`, strings.TrimSuffix(input, "}") + `,"chat_id":-123}`} {
				if w := post(body, true); w.Code != 400 {
					t.Fatal(w.Code, w.Body.String())
				}
			}
			if w := request(s, "GET", "/posts/job-1", "", true); w.Code != 404 {
				t.Fatal(w.Code)
			}
			if mode == "success" {
				var wg sync.WaitGroup
				var created atomic.Int32
				for i := 0; i < 8; i++ {
					wg.Add(1)
					go func() {
						defer wg.Done()
						w := post(input, true)
						if w.Code == 201 {
							created.Add(1)
						} else if w.Code != 200 && w.Code != 409 {
							t.Error(w.Code, w.Body.String())
						}
					}()
				}
				wg.Wait()
				if created.Load() != 1 || sends.Load() != 1 {
					t.Fatal(created.Load(), sends.Load())
				}
			} else {
				if w := post(input, true); w.Code != 502 {
					t.Fatal(w.Code, w.Body.String())
				}
			}
			// A new service instance reads the same durable volume.
			s = &service{s.client, s.cfg}
			w := request(s, "GET", "/posts/job-1", "", true)
			if mode == "denied" || mode == "public" {
				if w.Code != 404 || sends.Load() != 0 {
					t.Fatal(w.Code, sends.Load())
				}
				return
			}
			if w.Code != 200 {
				t.Fatal(w.Code, w.Body.String())
			}
			want, code := unknownStatus, 409
			if mode == "success" {
				want, code = "sent", 200
				if !strings.Contains(w.Body.String(), `"message_id":8`) {
					t.Fatal(w.Body.String())
				}
			}
			if !strings.Contains(w.Body.String(), want) {
				t.Fatal(w.Body.String())
			}
			if w := post(input, true); w.Code != code {
				t.Fatal(w.Code, w.Body.String())
			}
			if w := post(strings.Replace(input, "dynamic test", "changed", 1), true); w.Code != 409 || !strings.Contains(w.Body.String(), "request_id_conflict") {
				t.Fatal(w.Code, w.Body.String())
			}
			if sends.Load() != 1 {
				t.Fatal(sends.Load())
			}
		})
	}
}
