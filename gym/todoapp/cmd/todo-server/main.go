package main

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	_ "modernc.org/sqlite"

	"github.com/n6o/go-labs/gym/todoapp/internal/api"
	"github.com/n6o/go-labs/gym/todoapp/internal/service"
	"github.com/n6o/go-labs/gym/todoapp/internal/store"
)

func main() {
	// JSONハンドラーを使ったロガーを作成
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	// 作成したロガーをデフォルトとして設定
	slog.SetDefault(logger)

	// 依存関係(Store)の初期化
	// storage := store.NewInMemoryStorage()
	db, err := sql.Open("sqlite", "todo.db")
	if err != nil {
		logger.Error("failed to open db", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	storage, err := store.NewSQLiteStorage(db)
	if err != nil {
		logger.Error("failed to initialize storage", "error", err)
		os.Exit(1)
	}
	svc := service.NewTodoService(storage)

	// ルーター（ハンドラー）の取得
	server := api.NewServer(svc)

	// サーバー設定 (Timeoutsの設定は必須)
	srv := &http.Server{
		// サーバーがリッスンするTCPアドレスとポート番号
		// ":8080" は「すべてのネットワークインターフェースのポート8080」を意味します
		Addr: ":8080",
		// リクエストを振り分けるHandlerを指定
		Handler: server.Handler(), // Server構造体からHandlerを取得
		// [セキュリティ対策]
		// リクエストの読み込み(ヘッダー + ボディ)にかける最大時間
		// データの送信を故意に遅くしてサーバーのリソースを占有する攻撃(Slowloris等)を防ぎます
		ReadTimeout: 5 * time.Second,
		// [リソース保護]
		// レスポンスの書き込み完了までにかける最大時間
		// 処理が無限ループしたり、クライアントへの送信が詰まった場合に接続を強制切断します
		WriteTimeout: 10 * time.Second,
		// [パフォーマンス]
		// Keep-Alive(接続維持)状態で次のリクエストを待機する最大時間
		// アイドル状態のコネクションが溜まりすぎてメモリを圧迫するのを防ぎます
		IdleTimeout: 15 * time.Second,
		// http.Serverの内部エラーログをslogに流す設定
		ErrorLog: slog.NewLogLogger(slog.NewJSONHandler(os.Stderr, nil), slog.LevelError),
	}

	logger.Info("Server starting", "addr", srv.Addr)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()

	logger.Info("Server shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("Server forced to shutdown", "error", err)
		os.Exit(1)
	}

	logger.Info("Server exited properly")
}
