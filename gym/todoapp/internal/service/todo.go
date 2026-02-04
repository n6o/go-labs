package service

import (
	"context"
	"errors"
	"strings"

	"github.com/n6o/go-labs/gym/todoapp/internal/store"
)

// Service はビジネスロジックを定義するインターフェース
// (テスト時にモックしやすくするためインターフェースにします)
type Service interface {
	CreateTodo(ctx context.Context, title string) (*store.Todo, error)
	GetTodo(ctx context.Context, id int) (*store.Todo, error)
	UpdateTodo(ctx context.Context, id int, title string, completed bool) (*store.Todo, error)
	DeleteTodo(ctx context.Context, id int) error
}

type TodoService struct {
	store store.Storage
}

func NewTodoService(s store.Storage) *TodoService {
	return &TodoService{store: s}
}

// CreateTodo は「タイトルのバリデーション」と「保存」を行います
func (s *TodoService) CreateTodo(ctx context.Context, title string) (*store.Todo, error) {
	// 【ビジネスロジック】タイトル前後の空白を除去
	title = strings.TrimSpace(title)

	// 【ビジネスロジック】空文字は許可しない
	if title == "" {
		return nil, errors.New("title cannot be empty")
	}

	// 【ビジネスロジック】例えば「sleep」というタスクは禁止する、などのルールもここに書く
	if title == "sleep" {
		return nil, errors.New("sleeping is not allowed")
	}

	todo := &store.Todo{
		Title: title,
	}

	// ストア（DB操作）の呼び出し
	if err := s.store.Create(ctx, todo); err != nil {
		return nil, err
	}

	return todo, nil
}

func (s *TodoService) GetTodo(ctx context.Context, id int) (*store.Todo, error) {
	todo, err := s.store.Get(ctx, id)
	if err != nil {
		// Storeのエラーをラップしたり、そのまま返したりします
		// ここではシンプルにStoreのエラーをそのまま返します
		return nil, err
	}
	return todo, nil
}

func (s *TodoService) UpdateTodo(ctx context.Context, id int, title string, completed bool) (*store.Todo, error) {
	// 1. バリデーション (Createと共通のルールを適用)
	if err := s.validateTitle(title); err != nil {
		return nil, err
	}

	// 2. 更新用データの作成
	// IDは引数のものを信頼して使います
	todo := &store.Todo{
		ID:        id,
		Title:     strings.TrimSpace(title),
		Completed: completed,
	}

	// 3. Store呼び出し
	if err := s.store.Update(ctx, todo); err != nil {
		return nil, err
	}

	// 4. 最新の状態を返却
	// Update後に最新の更新日時などを取得し直すため Get を呼ぶのが丁寧です
	return s.store.Get(ctx, id)
}

func (s *TodoService) DeleteTodo(ctx context.Context, id int) error {
	return s.store.Delete(ctx, id)
}

func (s *TodoService) validateTitle(title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return errors.New("title cannot be empty")
	}
	if len(title) > 100 {
		return errors.New("title is too long")
	}
	return nil
}
