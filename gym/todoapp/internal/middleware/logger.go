package middleware

import (
	"log/slog"
	"net/http"
	"time"
)

// responseWriterWrapper は、書き込まれたステータスコードをキャプチャするためのラッパーです
type responseWriterWrapper struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader は元のWriteHeaderを呼びつつ、コードを記録します
func (w *responseWriterWrapper) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

// Logger はリクエストのログを出力するミドルウェアです
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// ラッパーを作成 (デフォルトは 200 OK)
		ww := &responseWriterWrapper{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		// 次のハンドラー（またはミドルウェア）を実行
		next.ServeHTTP(ww, r)

		// 処理終了後にログ出力
		slog.Info("request completed",
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.statusCode,
			"duration", time.Since(start).String(),
			"remote_addr", r.RemoteAddr,
		)
	})
}
