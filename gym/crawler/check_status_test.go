package crawler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/n6o/go-labs/gym/crawler"
)

func TestCheckStatus(t *testing.T) {
	// テスト用のモックサーバーを作成
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.WriteHeader(http.StatusOK)
		case "/notfound":
			w.WriteHeader(http.StatusNotFound)
		case "/slow":
			time.Sleep(100 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer ts.Close()

	// テストケースの定義
	urls := []string{
		ts.URL + "/ok",
		ts.URL + "/notfound",
		ts.URL + "/error",
		"http://invalid-url-example-123.com", // エラーになるURL
	}

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()

	// テスト対象の実行
	results := crawler.CheckStatus(ctx, urls)

	// 結果の検証
	if len(results) != len(urls) {
		t.Errorf("expected %d results, got %d", len(urls), len(results))
	}

	expected := map[string]string{
		ts.URL + "/ok":       "200",
		ts.URL + "/notfound": "404",
		ts.URL + "/error":    "500",
	}

	for url, status := range expected {
		if results[url] != status {
			t.Errorf("for %s: expected %s, got %s", url, status, results[url])
		}
	}

	// エラーケース（無効なURL）のチェック
	invalidURL := "http://invalid-url-example-123.com"
	if results[invalidURL] == "200" || results[invalidURL] == "" {
		t.Errorf("expected error message for %s, but got %s", invalidURL, results[invalidURL])
	}
}

func TestCheckStatus_Timeout(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond) // タイムアウトを誘発させる遅延
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	// 短いタイムアウトを設定
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()

	urls := []string{ts.URL + "/slow"}
	results := crawler.CheckStatus(ctx, urls)

	// コンテキストキャンセルによるエラーが含まれているか確認
	// (CheckStatusのロジック上、タイムアウト時はworkerがreturnするため、結果が空かエラーメッセージが入る)
	res, ok := results[ts.URL+"/slow"]
	if ok && res == "200" {
		t.Errorf("expected timeout error, but got 200 OK")
	}
	t.Logf("res=%v", res)
}
