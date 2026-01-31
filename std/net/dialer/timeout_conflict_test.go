package dialer_test

import (
	"net"
	"os"
	"testing"
	"time"
)

// TestTimeoutVsDeadline は、Timeout と Deadline を同時に指定した場合、
// 「より早く来る方」が優先されることを検証します
func TestTimeoutVsDeadline(t *testing.T) {
	// 例示用IPアドレス
	exampleIP := "198.51.100.1:80"

	t.Run("Timeout wins (Timeout < Deadline)", func(t *testing.T) {
		d := &net.Dialer{
			Timeout:  200 * time.Millisecond,                  // 0.2秒後にタイムアウト
			Deadline: time.Now().Add(1000 * time.Millisecond), // 1.0秒後にデッドライン
		}

		start := time.Now()
		_, err := d.Dial("tcp", exampleIP)
		duration := time.Since(start)

		if err == nil {
			t.Fatal("接続できてしまいましたが、失敗すべきです")
		}

		// 検証: 0.2秒程度で終わっているべき
		if duration > 500*time.Millisecond {
			t.Errorf("Timeoutが優先されるべきですが、時間がかかりすぎています: %v", duration)
		} else {
			t.Logf("成功: Timeout設定により約200msで終了 (経過時間: %v)", duration)
		}

		if !os.IsTimeout(err) {
			t.Errorf("エラーの種類がタイムアウトではありません: %v", err)
		}
	})

	t.Run("Deadline wins (Deadline < Timeout)", func(t *testing.T) {
		d := &net.Dialer{
			Timeout:  1000 * time.Millisecond,                // 1.0秒後にタイムアウト
			Deadline: time.Now().Add(200 * time.Millisecond), // 0.2秒後にデッドライン
		}

		start := time.Now()
		_, err := d.Dial("tcp", exampleIP)
		duration := time.Since(start)

		if err == nil {
			t.Fatal("接続できてしまいましたが、失敗すべきです")
		}

		// 検証: 0.2秒程度で終わっているべき
		if duration > 500*time.Millisecond {
			t.Errorf("Deadlineが優先されるべきですが、時間がかかりすぎています: %v", duration)
		} else {
			t.Logf("成功: Deadline設定により約200msで終了 (経過時間: %v)", duration)
		}

		if !os.IsTimeout(err) {
			t.Errorf("エラーの種類がタイムアウトではありません: %v", err)
		}
	})
}
