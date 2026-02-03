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
	Update(ctx context.Context, todo *Todo) error
	Delete(ctx context.Context, id int) error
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

// Update は既存のTODOを更新します
func (s *InMemoryStorage) Update(ctx context.Context, todo *Todo) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	// 書き込むので Lock (RLockではない)
	s.mu.Lock()
	defer s.mu.Unlock()

	// 存在確認
	existing, ok := s.todos[todo.ID]
	if !ok {
		return ErrNotFound
	}

	// フィールドの更新
	// IDとCreatedAtは変更せず、タイトルと完了状態だけ更新するロジックにします
	existing.Title = todo.Title
	existing.Completed = todo.Completed

	return nil
}

// Delete は指定されたIDのTODOを削除します
func (s *InMemoryStorage) Delete(ctx context.Context, id int) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	// 書き込むので Lock (RLockではない)
	s.mu.Lock()
	defer s.mu.Unlock()

	// 存在確認（削除対象がなくても成功とする設計もありますが、今回は404を返すためにチェックします）
	if _, ok := s.todos[id]; !ok {
		return ErrNotFound
	}

	delete(s.todos, id)
	return nil
}
