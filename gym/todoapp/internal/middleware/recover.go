package middleware

import (
	"log/slog"
	"net/http"
)

// Recoverer はパニックから復帰し、500エラーを返すミドルウェアです
func Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// defer func() ... は関数終了時に必ず実行されます
		defer func() {
			if err := recover(); err != nil {
				// パニックが発生した場合
				slog.Error("panic recovered", "error", err, "path", r.URL.Path)

				// クライアントには 500 を返す
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(w, r)
	})
}
