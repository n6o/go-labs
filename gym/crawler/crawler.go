package crawler

import (
	"context"
	"net/http"
	"strconv"
	"sync"
)

type Result struct {
	URL        string
	StatusCode int
	Error      error
}

func checkStatus(ctx context.Context, url string) Result {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Result{URL: url, Error: err}
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return Result{URL: url, Error: err}
	}
	defer res.Body.Close()

	return Result{URL: url, StatusCode: res.StatusCode}
}

var (
	workerLimit = 3
)

func CheckStatus(ctx context.Context, urls []string) map[string]string {
	jobQueue := make(chan string, workerLimit)
	resultQueue := make(chan Result, workerLimit)

	var wg sync.WaitGroup

	// Worker pool
	for i := 0; i < workerLimit; i++ {
		wg.Add(1)
		go func() {
			// 終了時には Done する
			defer wg.Done()

			for {
				select {
				case <-ctx.Done():
					// タイムアウト/キャンセルのため終了
					return
				case url, ok := <-jobQueue:
					if !ok {
						// チャネルが空&クローズされているため終了
						return
					}
					resultQueue <- checkStatus(ctx, url)
				}
			}
		}()
	}

	// jobs
	for _, url := range urls {
		jobQueue <- url
	}
	close(jobQueue)

	// ワーカー管理
	go func() {
		wg.Wait()
		close(resultQueue)
	}()

	// 結果の集約
	results := make(map[string]string, len(urls))
	for item := range resultQueue {
		var result string
		if item.Error != nil {
			result = item.Error.Error()
		} else {
			result = strconv.Itoa(item.StatusCode)
		}

		results[item.URL] = result
	}

	return results
}
