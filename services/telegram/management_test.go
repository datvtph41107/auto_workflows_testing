package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMessageManagement(t *testing.T) {
	for _, mode := range []string{"success", "uncertain", "expired"} {
		t.Run(mode, func(t *testing.T) {
			var edits, deletes atomic.Int32
			tg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var in map[string]any
				if json.NewDecoder(r.Body).Decode(&in) != nil {
					t.Error("invalid request")
				}
				var result string
				switch r.URL.Path {
				case "/bot123:fake/getMe":
					result = `{"id":42,"is_bot":true,"username":"test_bot"}`
				case "/bot123:fake/getChat":
					result = `{"id":-100123,"type":"channel"}`
				case "/bot123:fake/getChatMember":
					result = `{"status":"administrator","can_post_messages":true}`
				case "/bot123:fake/editMessageText":
					edits.Add(1)
					if in["chat_id"] != float64(-100123) || in["message_id"] != float64(8) || in["text"] != "updated test" {
						t.Error("wrong edit payload")
					}
					if mode == "uncertain" {
						w.Write([]byte("invalid"))
						return
					}
					result = `{"message_id":8,"chat":{"id":-100123,"type":"channel"}}`
				case "/bot123:fake/deleteMessage":
					deletes.Add(1)
					if in["chat_id"] != float64(-100123) || in["message_id"] != float64(8) {
						t.Error("wrong delete payload")
					}
					result = `true`
				default:
					t.Error("unexpected upstream call")
					http.NotFound(w, r)
					return
				}
				w.Write([]byte(`{"ok":true,"result":` + result + `}`))
			}))
			defer tg.Close()
			s := &service{&telegramClient{tg.URL, "123:fake", tg.Client()}, config{key: strings.Repeat("a", 64), state: t.TempDir(), target: -100123}}
			at := time.Now().UTC()
			if mode == "expired" {
				at = at.Add(-49 * time.Hour)
			}
			rec := postRecord{postResult: postResult{RequestID: "lab", Status: "sent", ChatID: s.cfg.target, MessageID: 8, CreatedAt: at}, Fingerprint: strings.Repeat("b", 64)}
			if err := writePost(s.postPath("lab"), rec, true); err != nil {
				t.Fatal(err)
			}
			request := func(method, path, body string, auth bool) *httptest.ResponseRecorder {
				r := httptest.NewRequest(method, path, strings.NewReader(body))
				if auth {
					r.Header.Set("Authorization", "Bearer "+s.cfg.key)
				}
				w := httptest.NewRecorder()
				s.routes().ServeHTTP(w, r)
				return w
			}
			const edit = `{"operation_id":"edit-1","expected_revision":0,"message_id":8,"confirm":"edit:lab","text":"updated test"}`
			const del = `{"operation_id":"delete-1","expected_revision":1,"message_id":8,"confirm":"delete:lab"}`
			if w := request("PATCH", "/posts/lab", edit, false); w.Code != 401 {
				t.Fatal(w.Code)
			}
			if w := request("PATCH", "/posts/lab", strings.Replace(edit, "edit:lab", "wrong", 1), true); w.Code != 400 {
				t.Fatal(w.Code)
			}
			if w := request("PATCH", "/posts/lab", strings.Replace(edit, `"message_id":8`, `"message_id":9`, 1), true); w.Code != 409 {
				t.Fatal(w.Code)
			}
			if mode == "expired" {
				if w := request("DELETE", "/posts/lab", strings.Replace(del, `"expected_revision":1`, `"expected_revision":0`, 1), true); w.Code != 409 || !strings.Contains(w.Body.String(), "delete_window_expired") || deletes.Load() != 0 {
					t.Fatal(w.Code, w.Body.String())
				}
				return
			}
			if mode == "success" {
				var wg sync.WaitGroup
				for i := 0; i < 8; i++ {
					wg.Add(1)
					go func() {
						defer wg.Done()
						w := request("PATCH", "/posts/lab", edit, true)
						if w.Code != 200 && w.Code != 409 {
							t.Error(w.Code, w.Body.String())
						}
					}()
				}
				wg.Wait()
			} else if w := request("PATCH", "/posts/lab", edit, true); w.Code != 502 {
				t.Fatal(w.Code, w.Body.String())
			}
			s = &service{s.client, s.cfg}
			w := request("PATCH", "/posts/lab", edit, true)
			if mode == "uncertain" {
				if w.Code != 409 || !strings.Contains(w.Body.String(), unknownStatus) || edits.Load() != 1 {
					t.Fatal(w.Code, w.Body.String(), edits.Load())
				}
				if w := request("DELETE", "/posts/lab", del, true); w.Code != 409 || deletes.Load() != 0 {
					t.Fatal(w.Code, deletes.Load())
				}
				return
			}
			if w.Code != 200 || edits.Load() != 1 || !strings.Contains(w.Body.String(), `"message_state":"edited"`) {
				t.Fatal(w.Code, w.Body.String(), edits.Load())
			}
			if w := request("PATCH", "/posts/lab", strings.Replace(edit, "updated test", "different", 1), true); w.Code != 409 {
				t.Fatal(w.Code)
			}
			if w := request("DELETE", "/posts/lab", del, true); w.Code != 200 || !strings.Contains(w.Body.String(), `"message_state":"deleted"`) {
				t.Fatal(w.Code, w.Body.String())
			}
			s = &service{s.client, s.cfg}
			if w := request("DELETE", "/posts/lab", del, true); w.Code != 200 || deletes.Load() != 1 {
				t.Fatal(w.Code, deletes.Load())
			}
			if w := request("PATCH", "/posts/lab", strings.ReplaceAll(strings.ReplaceAll(edit, "edit-1", "edit-2"), `"expected_revision":0`, `"expected_revision":2`), true); w.Code != 409 {
				t.Fatal(w.Code)
			}
			w = request("GET", "/posts/lab/operations", "", true)
			if w.Code != 200 || strings.Contains(w.Body.String(), "fingerprint") || !strings.Contains(w.Body.String(), `"operation_id":"delete-1"`) || !strings.Contains(w.Body.String(), `"operation_id":"edit-1"`) {
				t.Fatal(w.Code, w.Body.String())
			}
			if w := request("GET", "/posts/lab", "", true); w.Code != 200 || !strings.Contains(w.Body.String(), `"status":"sent"`) || !strings.Contains(w.Body.String(), `"message_state":"deleted"`) {
				t.Fatal(w.Code, w.Body.String())
			}
		})
	}
}
