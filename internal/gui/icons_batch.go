package gui

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"sync"
)

// 一次取回一整屏图标。
//
// 为什么需要：主界面 53 行各发一个 /api/icon 请求，浏览器对同一 host 只开 6 条
// 连接，而冷缓存时每个请求要花约 2 秒（缓存未命中要查图标库）——53 个串下来
// 就是十几二十秒。批量接口一次拿到全部结果，服务端再并发解析，墙钟时间降到
// 一个请求那么长。
const (
	iconsBatchMax    = 200 // 一次最多解析多少个，避免被当成通用抓图接口
	iconsBatchWorker = 12  // 并发上限：每个解析都可能触发外部网络调用
)

// handleIcons 批量返回图标（POST {"items":[{"id","name"}]}）。
//
//	POST /api/icons
//	→ {"icons":{"<id>":{"data":"data:image/png;base64,…","source":"cache"}}}
//
// 找不到的包不出现在结果里：调用方回退到逐个请求 /api/icon（那里会返回占位图）。
func (s *server) handleIcons(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "只支持 POST"})
		return
	}
	var body struct {
		Items []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"items"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效 JSON"})
		return
	}
	if len(body.Items) > iconsBatchMax {
		body.Items = body.Items[:iconsBatchMax]
	}

	type iconPayload struct {
		Data   string `json:"data"`
		Source string `json:"source"`
	}
	out := make(map[string]iconPayload, len(body.Items))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, iconsBatchWorker)

	for _, it := range body.Items {
		it := it
		if it.ID == "" {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			data, mime, source, ok := s.resolveIcon(it.ID, it.Name)
			if !ok || len(data) == 0 {
				return
			}
			payload := iconPayload{
				Data:   "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data),
				Source: source,
			}
			mu.Lock()
			out[it.ID] = payload
			mu.Unlock()
		}()
	}
	wg.Wait()

	writeJSON(w, http.StatusOK, map[string]any{"icons": out})
}
