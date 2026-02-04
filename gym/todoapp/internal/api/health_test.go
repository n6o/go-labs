package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/n6o/go-labs/gym/todoapp/internal/service"
	"github.com/n6o/go-labs/gym/todoapp/internal/store"
)

func TestHealthCheck(t *testing.T) {
	t.Parallel()

	st := store.NewInMemoryStorage()
	svc := service.NewTodoService(st)
	server := NewServer(svc)

	ts := httptest.NewServer(server.Handler())
	defer ts.Close()

	// テスト用クライアントでリクエスト送信
	// httptest.NewServerを使うと実際のHTTP通信に近い形でテストできます
	resp, err := ts.Client().Get(ts.URL + "/health")
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer resp.Body.Close()

	// ステータスコードの検証
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	// ボディの検証
	var got HealthResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	expected := "ok"
	if got.Status != expected {
		t.Errorf("expected status %q, got %q", expected, got.Status)
	}
}
