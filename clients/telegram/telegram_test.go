package telegram

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUpdatesLongPollsAndHidesTokenOnTransportError(t *testing.T) {
	const token = "123:test-token"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/bot"+token+"/getUpdates" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if r.FormValue("offset") != "11" || r.FormValue("limit") != "100" || r.FormValue("timeout") != "25" {
			t.Errorf("unexpected form %v", r.Form)
		}
		_, _ = w.Write([]byte(`{"ok":true,"result":[{"update_id":11}]}`))
	}))
	defer server.Close()

	client := New(strings.TrimPrefix(server.URL, "https://"), token)
	client.client.Transport = server.Client().Transport
	updates, err := client.Updates(context.Background(), 11, 100)
	if err != nil || len(updates) != 1 || updates[0].ID != 11 {
		t.Fatalf("got updates %+v and error %v", updates, err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = client.Updates(ctx, 12, 100)
	if !errors.Is(err, context.Canceled) || strings.Contains(err.Error(), token) {
		t.Fatalf("expected cancellation with token removed, got %v", err)
	}
}
