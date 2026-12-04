package main

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
)

const maxHistoryEntries = 10000

var errHistoryLimit = errors.New("history scan limit exceeded")

type historyQuery struct {
	limit, offset int
	status        string
}

type historySummary struct {
	Total   int `json:"total"`
	Sent    int `json:"sent"`
	Unknown int `json:"attempted_outcome_unknown"`
}

type historyPage struct {
	Items      []postResult   `json:"items"`
	Summary    historySummary `json:"summary"`
	Total      int            `json:"total"`
	Limit      int            `json:"limit"`
	Offset     int            `json:"offset"`
	NextOffset *int           `json:"next_offset"`
}

func parseHistoryQuery(raw string) (historyQuery, error) {
	q := historyQuery{limit: 20}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return q, err
	}
	for k, v := range values {
		if len(v) != 1 || v[0] == "" {
			return q, errors.New("invalid query")
		}
		switch k {
		case "limit", "offset":
			n, err := strconv.Atoi(v[0])
			if err != nil || n < 0 || n > maxHistoryEntries || (k == "limit" && (n < 1 || n > 100)) {
				return q, errors.New("invalid pagination")
			}
			if k == "limit" {
				q.limit = n
			} else {
				q.offset = n
			}
		case "status":
			if v[0] != "sent" && v[0] != unknownStatus {
				return q, errors.New("invalid status")
			}
			q.status = v[0]
		default:
			return q, errors.New("unknown query parameter")
		}
	}
	return q, nil
}

func (s *service) history(q historyQuery) (historyPage, error) {
	page := historyPage{Items: []postResult{}, Limit: q.limit, Offset: q.offset}
	dir, err := os.Open(s.cfg.state)
	if err != nil {
		return page, err
	}
	defer dir.Close()
	var matches []postResult
	seen := 0
	for {
		entries, err := dir.ReadDir(256)
		if err != nil && !errors.Is(err, io.EOF) {
			return page, err
		}
		seen += len(entries)
		if seen > maxHistoryEntries {
			return page, errHistoryLimit
		}
		for _, e := range entries {
			name := e.Name()
			if !strings.HasPrefix(name, "post-") || !strings.HasSuffix(name, ".json") {
				continue
			}
			id := strings.TrimSuffix(strings.TrimPrefix(name, "post-"), ".json")
			if !validRequestID(id) || !e.Type().IsRegular() {
				return page, errors.New("invalid history entry")
			}
			rec, err := readPost(s.postPath(id), id)
			if err != nil || rec.ChatID != s.cfg.target {
				return page, errors.New("invalid history record")
			}
			page.Summary.Total++
			if rec.Status == "sent" {
				page.Summary.Sent++
			} else {
				page.Summary.Unknown++
			}
			if q.status == "" || rec.Status == q.status {
				matches = append(matches, rec.postResult)
			}
		}
		if errors.Is(err, io.EOF) {
			break
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].CreatedAt.Equal(matches[j].CreatedAt) {
			return matches[i].RequestID < matches[j].RequestID
		}
		return matches[i].CreatedAt.After(matches[j].CreatedAt)
	})
	page.Total = len(matches)
	if q.offset < page.Total {
		end := min(q.offset+q.limit, page.Total)
		page.Items = matches[q.offset:end]
		if end < page.Total {
			page.NextOffset = &end
		}
	}
	return page, nil
}

func (s *service) listPosts(w http.ResponseWriter, r *http.Request) {
	q, err := parseHistoryQuery(r.URL.RawQuery)
	if err != nil {
		problem(w, 400, "invalid_history_query")
		return
	}
	page, err := s.history(q)
	if errors.Is(err, errHistoryLimit) {
		problem(w, 503, "history_scan_limit")
		return
	}
	if err != nil {
		problem(w, 503, "state_unreadable")
		return
	}
	respond(w, 200, page)
}
