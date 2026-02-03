package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type HealthResponse struct {
	Status string `json:"status"`
}

func (s *Server) handleHealthCheck(w http.ResponseWriter, r *http.Request) {
	// r: 依頼書を読んで
	// w: 回答用紙に書き込む
	slog.Info("health check requested",
		"method", r.Method,
		"remote_addr", r.RemoteAddr,
	)

	// ロジックの実行
	resp := HealthResponse{Status: "ok"}

	// 1. ヘッダー(メタデータ)を設定する
	w.Header().Set("Content-Type", "application/json")
	// 2. ステータスコードを決める
	w.WriteHeader(http.StatusOK)
	// 3. レスポンスボディを書き込む
	// エンコーダーが内部で w.Write() を読んで JSON を書き込む
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		// 書き込み中にエラーが起きた場合のログ
		// すでに書き込みを開始しているのでレスポンス変更はできない
		slog.Error("encode response", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
