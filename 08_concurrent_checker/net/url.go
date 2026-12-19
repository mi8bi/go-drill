package net

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"
)

var (
	CreateReqErr  = errors.New("create request error")
	ConnectionErr = errors.New("connection error")
	HttpStatusErr = errors.New("http status is not 200")
)

type Result struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Err        error
}

func IsValidURL(rawURL string) bool {
	// ParseRequestURIは絶対URIを想定しており、url.Parseより厳格にチェックする
	u, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return false
	}

	// スキーム（http/httpsなど）とホスト名が存在するか確認
	if u.Scheme == "" || u.Host == "" {
		return false
	}

	// HTTP/HTTPSのみに限定したい場合は以下を追加
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}

	return true
}

func FetchAll(ctx context.Context, urls []string, numWorkers int) {
	if numWorkers <= 0 {
		numWorkers = 1
	}

	jobs := make(chan string, len(urls))
	results := make(chan Result, len(urls))
	client := &http.Client{Timeout: 1 * time.Second}

	var wg sync.WaitGroup

	// 1. 指定数のWorkerを起動
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for targetURL := range jobs {
				// キャンセル済みならリクエストを送らずスキップ
				if ctx.Err() != nil {
					results <- Result{URL: targetURL, Err: ctx.Err()}
					continue
				}

				code, duration, err := Request(ctx, client, targetURL)
				results <- Result{
					URL:        targetURL,
					StatusCode: code,
					Duration:   duration,
					Err:        err,
				}
			}
		}()
	}

	// 2. ジョブの投入（Producer）
	go func() {
		defer close(jobs)
		for _, u := range urls {
			select {
			case <-ctx.Done():
				return
			case jobs <- u:
			}
		}
	}()

	// 3. 全Workerの終了を待ってresultsチャネルを閉じる
	go func() {
		wg.Wait()
		close(results)
	}()

	// 4. 結果の受け取りと出力
	for res := range results {
		if res.Err != nil {
			fmt.Printf("[NG]  %s (Status: %d, Time: %dms) - %v\n",
				res.URL, res.StatusCode, res.Duration.Milliseconds(), res.Err)
			continue
		}
		fmt.Printf("[OK]  %s (Status: %d, Time: %dms)\n",
			res.URL, res.StatusCode, res.Duration.Milliseconds())
	}
}

func Request(ctx context.Context, client *http.Client, url string) (int, time.Duration, error) {
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, time.Since(start), errors.Join(CreateReqErr, err)
	}
	req.Header.Set("User-Agent", "go-study")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return 0, time.Since(start), errors.Join(ConnectionErr, err)
	}
	defer resp.Body.Close()
	duration := time.Since(start)

	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, duration, HttpStatusErr
	}

	return resp.StatusCode, duration, nil
}
