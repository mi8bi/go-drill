package main

import (
	"context"
	"io"
	"net/http"
	"testing"
	"time"
)

func TestRunServerGracefulShutdown(t *testing.T) {
	// 1. テスト用のキャンセル可能な Context とポートを用意
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	addr := "127.0.0.1:8081" // 本番とバッティングしないポート

	// 2. サーバーを別ゴルーチンで非同期起動
	serverErrCh := make(chan error, 1)
	go func() {
		serverErrCh <- runServer(ctx, addr)
	}()

	// サーバーがListen状態になるまでわずかに待機
	time.Sleep(100 * time.Millisecond)

	// 3. /slow へ非同期リクエストを送信
	resCh := make(chan *http.Response, 1)
	reqErrCh := make(chan error, 1)

	go func() {
		resp, err := http.Get("http://" + addr + "/slow")
		if err != nil {
			reqErrCh <- err
			return
		}
		resCh <- resp
	}()

	// リクエストがハンドラに入った頃（0.5秒後）にシャットダウンシグナルを発行
	time.Sleep(500 * time.Millisecond)
	cancel()

	// 4. レスポンスが切断されずに最後まで受信できるかチェック
	select {
	case err := <-reqErrCh:
		t.Fatalf("リクエストが途中で失敗しました: %v", err)
	case resp := <-resCh:
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("status code = %d, want %d", resp.StatusCode, http.StatusOK)
		}
		body, _ := io.ReadAll(resp.Body)
		t.Logf("受信レスポンス: %s", string(body))
	case <-time.After(10 * time.Second):
		t.Fatal("テストがタイムアウトしました")
	}

	// 5. runServer が正常終了したことを確認
	if err := <-serverErrCh; err != nil {
		t.Errorf("runServer がエラーを返しました: %v", err)
	}
}
