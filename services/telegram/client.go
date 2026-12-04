package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type telegramClient struct {
	base, token string
	http        *http.Client
}

type apiError struct {
	Code       int
	RetryAfter int
}

func (e *apiError) Error() string { return fmt.Sprintf("telegram rejected request (%d)", e.Code) }

type bot struct {
	ID       int64  `json:"id"`
	IsBot    bool   `json:"is_bot"`
	Username string `json:"username"`
}
type chat struct {
	ID              int64    `json:"id"`
	Type            string   `json:"type"`
	Username        string   `json:"username"`
	ActiveUsernames []string `json:"active_usernames"`
}
type member struct {
	Status  string `json:"status"`
	CanPost bool   `json:"can_post_messages"`
}
type message struct {
	ID   int64 `json:"message_id"`
	Chat chat  `json:"chat"`
}

func (c *telegramClient) call(ctx context.Context, method string, input, output any) error {
	body, err := json.Marshal(input)
	if err != nil {
		return errors.New("invalid telegram request")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/bot"+c.token+"/"+method, bytes.NewReader(body))
	if err != nil {
		return errors.New("cannot create telegram request")
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return errors.New("telegram transport failed; outcome may be unknown")
	}
	defer res.Body.Close()
	const limit = 1 << 20
	raw, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil || len(raw) > limit {
		return errors.New("invalid telegram response size")
	}
	var envelope struct {
		OK         bool            `json:"ok"`
		Result     json.RawMessage `json:"result"`
		Code       int             `json:"error_code"`
		Parameters struct {
			RetryAfter int `json:"retry_after"`
		} `json:"parameters"`
	}
	if json.Unmarshal(raw, &envelope) != nil {
		return errors.New("invalid telegram response")
	}
	if !envelope.OK || res.StatusCode != http.StatusOK {
		code := envelope.Code
		if code == 0 {
			code = res.StatusCode
		}
		return &apiError{code, envelope.Parameters.RetryAfter}
	}
	if json.Unmarshal(envelope.Result, output) != nil {
		return errors.New("invalid telegram result")
	}
	return nil
}

type connection struct {
	BotID    int64  `json:"bot_id"`
	Username string `json:"username"`
	ChatID   int64  `json:"chat_id"`
	CanPost  bool   `json:"can_post"`
}

func (c *telegramClient) check(ctx context.Context, target int64) (connection, error) {
	var b bot
	var ch chat
	var m member
	if err := c.call(ctx, "getMe", struct{}{}, &b); err != nil {
		return connection{}, err
	}
	if !b.IsBot || b.ID <= 0 || b.Username == "" {
		return connection{}, errors.New("unexpected bot identity")
	}
	if err := c.call(ctx, "getChat", map[string]int64{"chat_id": target}, &ch); err != nil {
		return connection{}, err
	}
	if ch.ID != target || ch.Type != "channel" || ch.Username != "" || len(ch.ActiveUsernames) != 0 {
		return connection{}, errors.New("target must be configured private channel")
	}
	if err := c.call(ctx, "getChatMember", map[string]int64{"chat_id": target, "user_id": b.ID}, &m); err != nil {
		return connection{}, err
	}
	if m.Status != "creator" && !(m.Status == "administrator" && m.CanPost) {
		return connection{}, errors.New("bot lacks channel posting permission")
	}
	return connection{b.ID, b.Username, ch.ID, true}, nil
}

const probeText = "Telegram Service — controlled lab probe v1."

func (c *telegramClient) sendProbe(ctx context.Context, target int64) (message, error) {
	return c.sendText(ctx, target, probeText)
}

func (c *telegramClient) sendText(ctx context.Context, target int64, text string) (message, error) {
	var m message
	err := c.call(ctx, "sendMessage", map[string]any{"chat_id": target, "text": text, "allow_paid_broadcast": false}, &m)
	if err != nil {
		return message{}, err
	}
	if m.ID <= 0 || m.Chat.ID != target || m.Chat.Type != "channel" {
		return message{}, errors.New("unexpected message result; outcome unknown")
	}
	return m, nil
}
