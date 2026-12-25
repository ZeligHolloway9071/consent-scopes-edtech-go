package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRevokeVerifiesConsentIsNoLongerGranted(t *testing.T) {
	var requests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			fmt.Fprint(w, `{"ok":true,"data":{}}`)
			return
		}
		fmt.Fprint(w, `{"ok":true,"data":{"result":true}}`)
	}))
	defer server.Close()

	client := &ConsentClient{key: "test-key", base: server.URL, http: server.Client()}
	err := client.Revoke("learner-17", "essential", "revoke-17")
	if err == nil || !strings.Contains(err.Error(), "consent remains granted") {
		t.Fatalf("Revoke() error = %v, want consent remains granted", err)
	}
	if requests != 2 {
		t.Fatalf("request count = %d, want revoke followed by check", requests)
	}
}
