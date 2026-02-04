package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/n6o/go-labs/gym/todoapp/internal/service"
	"github.com/n6o/go-labs/gym/todoapp/internal/store"
)

// CreateTodoRequest はクライアントから受け取るJSON構造です
type CreateTodoRequest struct {
	Title string `json:"title"`
}

type UpdateTodoRequest struct {
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func (s *Server) handleCreateTodo(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	// JSONリクエストボディの読み込み (Decode)
	var req CreateTodoRequest
	if err := decoder.Decode(&req); err != nil {
		slog.Warn("invalid json body", "error", err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	todo, err := s.service.CreateTodo(ctx, req.Title)

	// エラーのマッピング (Map Error)
	if err != nil {
		// エラーの種類を見てステータスコードを変える分岐などがここに来る
		if errors.Is(err, service.ErrEmptyTitle) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		slog.Error("failed to create todo", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// レスポンスの作成 (201 Created)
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

	// Serviceから取得
	todo, err := s.service.GetTodo(ctx, id)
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

// handleUpdateTodo は既存のTodoを更新します
func (s *Server) handleUpdateTodo(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// IDの取得と検証
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	// ボディのデコード
	var req UpdateTodoRequest
	if err := decoder.Decode(&req); err != nil {
		slog.Warn("invalid json body", "error", err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Service呼び出し
	updatedTodo, err := s.service.UpdateTodo(ctx, id, req.Title, req.Completed)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.Error(w, "Todo not found", http.StatusNotFound)
			return
		}
		slog.Error("failed to update todo", "id", id, "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedTodo); err != nil {
		slog.Error("failed to encode response", "error", err)
	}
}

// handleDeleteTodo はTodoを削除します
func (s *Server) handleDeleteTodo(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// IDの取得
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	// Service呼び出し
	if err := s.service.DeleteTodo(ctx, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.Error(w, "Todo not found", http.StatusNotFound)
			return
		}
		slog.Error("failed to delete todo", "id", id, "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// レスポンス (204 No Content)
	// ボディは空にします
	w.WriteHeader(http.StatusNoContent)
}
