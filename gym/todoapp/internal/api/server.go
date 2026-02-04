package api

import (
	"net/http"

	"github.com/n6o/go-labs/gym/todoapp/internal/middleware"
	"github.com/n6o/go-labs/gym/todoapp/internal/service"
)

// Server はAPIサーバーの依存関係を保持する構造体です
type Server struct {
	service service.Service
}

// NewServer は新しいServerインスタンスを作成します
func NewServer(svc service.Service) *Server {
	return &Server{
		service: svc,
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

	// ミドルウェアを適用する
	var handler http.Handler = mux
	// ロガーを適用
	handler = middleware.Logger(handler)
	// リカバリを適用
	_ = middleware.Recoverer(handler)

	return mux
}
