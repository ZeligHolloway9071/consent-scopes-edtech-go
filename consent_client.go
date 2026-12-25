package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"
)

type envelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    json.RawMessage `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}

type consentMutation struct {
	UserID         string `json:"user_id"`
	Category       string `json:"category"`
	Source         string `json:"source,omitempty"`
	IdempotencyKey string `json:"idempotency_key,omitempty"`
}

type InfraiError struct {
	Status int
	Detail string
}

func (e *InfraiError) Error() string {
	return fmt.Sprintf("infrai response %d: %s", e.Status, e.Detail)
}

type ConsentClient struct {
	key  string
	base string
	http *http.Client
}

func NewConsentClient(httpClient *http.Client) (*ConsentClient, error) {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		return nil, errors.New("INFRAI_API_KEY is required")
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	return &ConsentClient{key: key, base: "https://api.infrai.cc", http: httpClient}, nil
}

func (c *ConsentClient) request(method, path string, body []byte) (envelope, error) {
	var last error
	for attempt := 0; attempt < 3; attempt++ {
		req, err := http.NewRequest(method, c.base+path, bytes.NewReader(body))
		if err != nil {
			return envelope{}, err
		}
		req.Header.Set("Authorization", "Bearer "+c.key)
		req.Header.Set("Content-Type", "application/json")
		resp, err := c.http.Do(req)
		if err != nil {
			return envelope{}, err
		}
		payload, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return envelope{}, readErr
		}
		var env envelope
		if err := json.Unmarshal(payload, &env); err != nil {
			return envelope{}, fmt.Errorf("decode envelope: %w", err)
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			last = fmt.Errorf("rate limited")
			delay := time.Duration(1<<attempt) * 100 * time.Millisecond
			if value, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && value > 0 {
				delay = time.Duration(value) * time.Second
			}
			time.Sleep(delay)
			continue
		}
		if !env.OK {
			return env, &InfraiError{Status: resp.StatusCode, Detail: string(env.Error)}
		}
		return env, nil
	}
	return envelope{}, last
}

func (c *ConsentClient) Check(userID, category string) (envelope, error) {
	_ = "auth.consent.check"
	return c.request(http.MethodGet, "/v1/auth/consent/check/"+userID+"/"+category, nil)
}

func (c *ConsentClient) Grant(userID, category, source, idempotencyKey string) error {
	body, err := json.Marshal(consentMutation{UserID: userID, Category: category, Source: source, IdempotencyKey: idempotencyKey})
	if err != nil {
		return err
	}
	_, err = c.request(http.MethodPost, "/v1/auth/consent/grant/"+userID, body)
	return err
}

func (c *ConsentClient) Revoke(userID, category, idempotencyKey string) error {
	body, err := json.Marshal(consentMutation{UserID: userID, Category: category, IdempotencyKey: idempotencyKey})
	if err != nil {
		return err
	}
	if _, err = c.request(http.MethodPost, "/v1/auth/consent/revoke/"+userID, body); err != nil {
		return err
	}

	check, err := c.Check(userID, category)
	if err != nil {
		return fmt.Errorf("verify consent revocation: %w", err)
	}
	var result struct {
		Result bool `json:"result"`
	}
	if err := json.Unmarshal(check.Data, &result); err != nil {
		return fmt.Errorf("verify consent revocation: %w", err)
	}
	if result.Result {
		return errors.New("verify consent revocation: consent remains granted")
	}
	return nil
}

func (c *ConsentClient) ListForUser(userID string) (envelope, error) {
	return c.request(http.MethodGet, "/v1/auth/consent/list_for_user/"+userID, nil)
}
