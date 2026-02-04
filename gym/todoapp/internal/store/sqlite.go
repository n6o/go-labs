package store

import (
	"context"
	"database/sql"
	_ "embed"

	"github.com/n6o/go-labs/gym/todoapp/internal/store/db"
)

// SQLiteStorage は SQLite3 を使用した Storage インターフェースの実装です。
type SQLiteStorage struct {
	db      *sql.DB
	queries *db.Queries
}

// NewSQLiteStorage は新しい SQLiteStorage を作成します。
// テーブルが存在しない場合は、ここで初期化（作成）を行います。
func NewSQLiteStorage(d *sql.DB) (*SQLiteStorage, error) {
	// 簡易的なマイグレーション: テーブルがない場合は作成する
	// 本番運用では schema.sql を読み込んだり、マイグレーションツールを使うべきですが、
	// ここではシンプルにするため SQL を直接記述しています。
	const createTableSQL = `
    CREATE TABLE IF NOT EXISTS todos (
      id INTEGER PRIMARY KEY AUTOINCREMENT,
      title TEXT NOT NULL,
      completed BOOLEAN NOT NULL DEFAULT 0,
      created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
    );`

	if _, err := d.Exec(createTableSQL); err != nil {
		return nil, err
	}

	return &SQLiteStorage{
		db:      d,
		queries: db.New(d),
	}, nil
}

// Create は新しいTODOをデータベースに保存します。
func (s *SQLiteStorage) Create(ctx context.Context, todo *Todo) error {
	// sqlc で生成されたメソッドを使用して INSERT を実行します
	result, err := s.queries.CreateTodo(ctx, db.CreateTodoParams{
		Title:     todo.Title,
		Completed: todo.Completed,
		CreatedAt: todo.CreatedAt,
	})
	if err != nil {
		return err
	}

	// 採番されたIDと生成時刻を元の構造体に反映させます
	todo.ID = int(result.ID)
	todo.CreatedAt = result.CreatedAt
	return nil
}

// Get は指定されたIDのTODOを取得します。
func (s *SQLiteStorage) Get(ctx context.Context, id int) (*Todo, error) {
	result, err := s.queries.GetTodo(ctx, int64(id))
	if err != nil {
		// sql.ErrNoRows は、アプリケーション共通の ErrNotFound に変換して返します
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}

	// DBのモデルからアプリケーションのモデルへ変換
	return &Todo{
		ID:        int(result.ID),
		Title:     result.Title,
		Completed: result.Completed,
		CreatedAt: result.CreatedAt,
	}, nil
}

// Update は既存のTODOを更新します。
func (s *SQLiteStorage) Update(ctx context.Context, todo *Todo) error {
	// Storageインターフェースの仕様として、存在しないIDの場合は ErrNotFound を返す必要があります。
	// UPDATE文自体は対象行が0でもエラーにならないため、先に Get で存在確認を行います。
	// (パフォーマンスを厳密に追求する場合は RETURNING 句を使うなどの最適化が可能ですが、ここでは分かりやすさを優先します)
	if _, err := s.Get(ctx, todo.ID); err != nil {
		return err
	}

	return s.queries.UpdateTodo(ctx, db.UpdateTodoParams{
		Title:     todo.Title,
		Completed: todo.Completed,
		ID:        int64(todo.ID),
	})
}

// Delete は指定されたIDのTODOを削除します。
func (s *SQLiteStorage) Delete(ctx context.Context, id int) error {
	// Updateと同様に、削除対象が存在しない場合は ErrNotFound を返すために存在確認を行います。
	if _, err := s.Get(ctx, id); err != nil {
		return err
	}

	return s.queries.DeleteTodo(ctx, int64(id))
}
