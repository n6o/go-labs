package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthCheck(t *testing.T) {
	// 1. ルーターのセットアップ
	handler := NewHandler()
	server := httptest.NewServer(handler)
	defer server.Close()

	// 2. テスト用クライアントでリクエスト送信
	// httptest.NewServerを使うと実際のHTTP通信に近い形でテストできます
	resp, err := server.Client().Get(server.URL + "/health")
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer resp.Body.Close()

	// 3. ステータスコードの検証
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	// 4. ボディの検証
	var got HealthResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	expected := "ok"
	if got.Status != expected {
		t.Errorf("expected status %q, got %q", expected, got.Status)
	}
}
