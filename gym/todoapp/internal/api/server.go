package api

import (
	"net/http"
)

// NewHandler はアプリケーションの全ルートを設定した http.Handler を返します
func NewHandler() http.Handler {
	// Go 1.22 の NewServeMux を使用
	mux := http.NewServeMux()

	// ここにルートを定義していきます
	mux.HandleFunc("GET /health", handleHealthCheck)

	return mux
}
