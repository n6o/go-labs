package store

import (
	"context"
	"testing"
	"time"
)

func TestInMemoryStorage_Create(t *testing.T) {
	// 並列テストの許可（テストの実行速度を上げるため）
	t.Parallel()

	// タイムアウト時間が処理時間（500ms）より長い場合
	t.Run("success case within timeout", func(t *testing.T) {
		t.Parallel()

		s := NewInMemoryStorage()
		todo := &Todo{Title: "Test Task"}

		ctx := t.Context()

		err := s.Create(ctx, todo)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		// IDが採番されているか確認
		if todo.ID == 0 {
			t.Errorf("expected non-zero ID")
		}
	})

	t.Run("failure case timeout exceeded", func(t *testing.T) {
		t.Parallel()

		s := NewInMemoryStorage()
		todo := &Todo{Title: "Slow Task"}

		// 処理時間(500ms)より極端に短いタイムアウト(50ms)を設定
		ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		defer cancel()

		err := s.Create(ctx, todo)

		// エラーが発生しているか
		if err == nil {
			t.Fatal("expected timeout error, got nil")
		}

		// 期待されるエラーは context.DeadlineExceeded
		if err != context.DeadlineExceeded {
			t.Errorf("expected context.DeadlineExceeded, got %v", err)
		}
	})
}
