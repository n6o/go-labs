package store

import (
	"context"
	"errors"
	"sync"
	"time"
)

var (
	ErrNotFound = errors.New("todo not found")
)

// Storage はTodoデータの操作を抽象化したインターフェースです
// 将来的にここを MySQLStorage などに差し替えることができます
type Storage interface {
	Create(ctx context.Context, todo *Todo) error
	Get(ctx context.Context, id int) (*Todo, error)
}

// InMemoryStorage はメモリ上でデータを管理する実装です
type InMemoryStorage struct {
	// TODOアプリではReadの方がWriteより多いと予想されるため
	// sync.Mutex ではなく sync.RWMutex を選択する
	mu     sync.RWMutex // 読み書きを安全に行うためのロック
	todos  map[int]*Todo
	nextID int
}

// NewInMemoryStorage は初期化されたストレージを返します
func NewInMemoryStorage() *InMemoryStorage {
	return &InMemoryStorage{
		todos:  make(map[int]*Todo),
		nextID: 1, // IDは1からスタート
	}
}

// Create は新しいTODOを保存します
// contextを受け取るのは、DB操作などでタイムアウト制御を行うため
func (s *InMemoryStorage) Create(ctx context.Context, todo *Todo) error {
	// DBアクセスのシミュレーション(500msかかる通信という設定)
	select {
	case <-ctx.Done():
		// 待っている間にキャンセル/タイムアウトしたら即終了
		return ctx.Err()
	case <-time.After(500 * time.Millisecond):
		// 500ms経過したら処理続行
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()         // 書き込みロック（他の人は読み書きできない）
	defer s.mu.Unlock() // 関数終了時に必ずロック解除

	todo.ID = s.nextID
	todo.CreatedAt = time.Now()

	s.todos[todo.ID] = todo

	s.nextID++
	return nil
}

// Get はIDに対応するTodoを返します
func (s *InMemoryStorage) Get(ctx context.Context, id int) (*Todo, error) {
	// タイムアウト等のチェック（Createと同じ）
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	// 【重要】読み込みだけなので RLock を使用します
	// これにより、複数のリクエストが同時に Get を呼んでもブロックしません
	s.mu.RLock()
	defer s.mu.RUnlock()

	todo, ok := s.todos[id]
	if !ok {
		return nil, ErrNotFound
	}

	return todo, nil
}
