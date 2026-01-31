package dialer_test

import (
	"net"
	"testing"
	"time"
)

// TestDialer_Basic は、基本的なTCP接続の確立を検証します
func TestDialer_Basic(t *testing.T) {
	// リスナーを準備
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	// サーバー: 接続を受け入れるだけのゴルーチン
	go func() {
		conn, err := l.Accept()
		if err != nil {
			return
		}
		conn.Close() // 接続できたら満足して閉じる
	}()

	// Dialer の設定
	d := &net.Dialer{
		Timeout: 1 * time.Second,
	}

	// 接続
	conn, err := d.DialContext(t.Context(), "tcp", l.Addr().String())
	if err != nil {
		t.Fatalf("接続に失敗しました: %v", err)
	}
	defer conn.Close()

	t.Logf("接続成功: Local=%s, Remote=%s", conn.LocalAddr(), conn.RemoteAddr())
}
