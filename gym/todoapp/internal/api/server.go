package api

import (
	"net/http"

	"github.com/n6o/go-labs/gym/todoapp/internal/store"
)

// Server はAPIサーバーの依存関係を保持する構造体です
type Server struct {
	store store.Storage
}

// NewServer は新しいServerインスタンスを作成します
func NewServer(store store.Storage) *Server {
	return &Server{
		store: store,
	}
}

// Handler はルーティング設定を行い、http.Handlerを返します
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// ハンドラーが Server のメソッドになったため、s.Function の形で登録します
	mux.HandleFunc("GET /health", s.handleHealthCheck)

	mux.HandleFunc("POST /todos", s.handleCreateTodo)
	mux.HandleFunc("GET /todos/{id}", s.handleGetTodo)
	mux.HandleFunc("PUT /todos/{id}", s.handleUpdateTodo)
	mux.HandleFunc("DELETE /todos/{id}", s.handleDeleteTodo)

	return mux
}
