package main

import (
	"context"
	"strings"
	"time"

	"github.com/tunaio134/Q2MFetch/internal/config"
	"github.com/tunaio134/Q2MFetch/internal/link"
	"github.com/tunaio134/Q2MFetch/internal/tools"
)

// ParseService 处理解析页：从粘贴的文本中提取 B 站链接，合集 / 收藏夹用 yt-dlp 展开成单个视频。
type ParseService struct {
	cfg *config.Config
}

// Extract 返回文本中识别到的全部视频链接及无法处理的条目，保持出现顺序并去重。
func (s *ParseService) Extract(text string) []link.Item {
	items := link.Extract(text)

	needBatch := false
	for _, it := range items {
		if it.Kind == link.KindBatch && it.URL != "" {
			needBatch = true
			break
		}
	}
	if !needBatch {
		return items
	}

	ytDlp := tools.Detect(tools.YtDlp, s.cfg.Tools[tools.YtDlp]).Selected
	out := make([]link.Item, 0, len(items))
	seen := map[string]bool{}

	for _, it := range items {
		if it.Kind == link.KindBatch && it.URL != "" {
			for _, u := range s.expand(it, ytDlp) {
				if u.Kind == link.KindVideo {
					if seen[u.URL] {
						continue
					}
					seen[u.URL] = true
				}
				out = append(out, u)
			}
			continue
		}
		if it.Kind == link.KindVideo {
			if seen[it.URL] {
				continue
			}
			seen[it.URL] = true
		}
		out = append(out, it)
	}
	return out
}

// expand 把一个合集 / 收藏夹条目展开成视频条目；失败时返回带原因的原条目。
func (s *ParseService) expand(it link.Item, ytDlp string) []link.Item {
	if ytDlp == "" {
		it.Kind = link.KindFailed
		it.Note = "未找到 yt-dlp，请先到设置页检查"
		return []link.Item{it}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	urls, err := link.Expand(ctx, ytDlp, it.URL, s.cfg.Cookie.Args())
	if err != nil {
		it.Kind = link.KindFailed
		it.Note = "展开失败：" + err.Error()
		return []link.Item{it}
	}
	if len(urls) == 0 {
		it.Kind = link.KindFailed
		if needsLogin(it.URL) {
			it.Note = "没有取到视频：收藏夹 / 稍后再看需要登录 cookie，请到 设置 → B 站登录 配置"
		} else {
			it.Note = "列表里没有视频"
		}
		return []link.Item{it}
	}

	result := make([]link.Item, 0, len(urls))
	for _, u := range urls {
		result = append(result, link.Item{Input: u, URL: u, Kind: link.KindVideo})
	}
	return result
}

func needsLogin(rawURL string) bool {
	low := strings.ToLower(rawURL)
	return strings.Contains(low, "favlist") || strings.Contains(low, "watchlater") || strings.Contains(low, "medialist")
}
