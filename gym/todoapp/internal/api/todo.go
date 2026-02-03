package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/n6o/go-labs/gym/todoapp/internal/store"
)

// CreateTodoRequest はクライアントから受け取るJSON構造です
type CreateTodoRequest struct {
	Title string `json:"title"`
}

func (s *Server) handleCreateTodo(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// 1. JSONリクエストボディの読み込み (Decode)
	var req CreateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Warn("invalid json body", "error", err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// 2. 入力値バリデーション (簡易版)
	if req.Title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	// 3. データモデルへの変換
	todo := &store.Todo{
		Title: req.Title,
	}

	// 4. ストアへの保存 (Create)
	// r.Context() を渡すことで、クライアント切断時にDB処理もキャンセル可能にします
	if err := s.store.Create(ctx, todo); err != nil {
		slog.Error("failed to create todo", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// 5. レスポンスの作成 (201 Created)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated) // 200ではなく201を返すのが作法

	if err := json.NewEncoder(w).Encode(todo); err != nil {
		slog.Error("failed to encode response", "error", err)
		// ここでは既に StatusCreated を送っているので http.Error は呼べない
	}
}

func (s *Server) handleGetTodo(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// パスパラメータの取得
	idStr := r.PathValue("id")

	// 数値への変換
	id, err := strconv.Atoi(idStr)
	if err != nil {
		// IDが数字でない場合は 400 Bad Request
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	// Storeから取得
	todo, err := s.store.Get(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			// データが無い場合は 404 Not Found
			http.Error(w, "Todo not found", http.StatusNotFound)
			return
		}
		// その他のエラー（DB接続切れなど）は 500 Internal Server Error
		slog.Error("failed to get todo", "id", id, "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// レスポンス送信
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(todo); err != nil {
		slog.Error("failed to encode response", "error", err)
	}
}
