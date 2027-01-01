// Package link 从任意文本里提取 B 站链接，并规范化为标准视频地址
// https://www.bilibili.com/video/BV.../
package link

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// 结果类型。
const (
	KindVideo  = "video"  // 已规范化为标准视频链接
	KindBatch  = "batch"  // 合集 / 收藏夹等整批来源
	KindFailed = "failed" // 识别到了但无法处理
)

// Item 是对文本中一个链接（或 BV / av 号）的处理结果。
type Item struct {
	Input string `json:"input"`           // 文本里的原始片段
	URL   string `json:"url"`             // 规范化后的地址；失败时为空
	Kind  string `json:"kind"`            // video / batch / failed
	Note  string `json:"note,omitempty"`  // 提示或失败原因
}

// tokenRe 依次匹配：带协议的链接、不带协议的 B 站链接、裸 BV 号、裸 av 号。
var tokenRe = regexp.MustCompile(`(?i)(?:https?://[^\s<>"'，。；、）】》]+)|(?:(?:[a-z0-9-]+\.)*(?:bilibili\.com|b23\.tv)/[^\s<>"'，。；、）】》]*)|(?:\bBV[0-9A-Za-z]{10}\b)|(?:\bav\d{1,12}\b)`)

var (
	videoPathRe = regexp.MustCompile(`(?i)^/video/(BV[0-9A-Za-z]{10}|av\d+)`)
	bvRe        = regexp.MustCompile(`(?i)^BV[0-9A-Za-z]{10}$`)
)

func newClient() *http.Client {
	return &http.Client{Timeout: 8 * time.Second}
}

// Extract 从文本中提取 B 站链接，保持出现顺序；成功项按规范化地址去重。
func Extract(text string) []Item {
	var items []Item
	seenVideo := map[string]bool{}
	seenOther := map[string]bool{}

	appendItem := func(it Item) {
		switch it.Kind {
		case KindVideo:
			if seenVideo[it.URL] {
				return
			}
			seenVideo[it.URL] = true
		default:
			key := it.Kind + "|" + it.Input
			if seenOther[key] {
				return
			}
			seenOther[key] = true
		}
		items = append(items, it)
	}

	for _, m := range tokenRe.FindAllString(text, -1) {
		token := strings.TrimRight(m, ".,;:!?)]}>\"'")
		if token == "" {
			continue
		}
		if it, ok := classify(token); ok {
			appendItem(it)
		}
	}
	if items == nil {
		items = []Item{}
	}
	return items
}

// NormalizeVideo 尝试把任意片段（视频链接、BV 号）规范化为标准视频地址。
func NormalizeVideo(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", false
	}
	it, ok := classify(raw)
	if !ok || it.Kind != KindVideo || it.URL == "" {
		return "", false
	}
	return it.URL, true
}

// classify 判断一个片段是什么，返回处理结果；不是需要关注的内容时 ok 为 false。
func classify(token string) (Item, bool) {
	raw := token
	lower := strings.ToLower(token)

	// 裸 BV 号
	if bvRe.MatchString(token) {
		return normalizeBV(token[:2], token[2:], 0), true
	}
	// 裸 av 号
	if strings.HasPrefix(lower, "av") {
		if n, err := strconv.Atoi(token[2:]); err == nil {
			return resolveAV(n, 0), true
		}
	}

	// 没有协议的 B 站链接补上 https://
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		token = "https://" + token
	}
	u, err := url.Parse(token)
	if err != nil {
		return Item{}, false
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	host = strings.TrimPrefix(host, "m.")

	if host == "b23.tv" {
		resolved, ok := resolveShort(u.String())
		if !ok {
			return Item{Input: token, Kind: KindFailed, Note: "短链打不开或已失效"}, true
		}
		it, ok := classify(resolved)
		if !ok {
			return Item{Input: token, Kind: KindFailed, Note: "短链指向的不是 B 站视频"}, true
		}
		if it.Kind == KindVideo {
			it.Input = raw
			return it, true
		}
		it.Input = raw
		it.Note = "短链指向：" + it.Note
		return it, true
	}
	if host != "bilibili.com" && !strings.HasSuffix(host, ".bilibili.com") {
		// 其它网站的地址直接忽略
		return Item{}, false
	}

	return classifySite(u)
}

func classifySite(u *url.URL) (Item, bool) {
	path := u.Path
	lowerPath := strings.ToLower(path)
	p := pageParam(u)

	if m := videoPathRe.FindStringSubmatch(path); m != nil {
		id := m[1]
		if strings.HasPrefix(strings.ToLower(id), "bv") {
			return normalizeBV(id[:2], id[2:], p), true
		}
		if n, err := strconv.Atoi(id[2:]); err == nil {
			return resolveAV(n, p), true
		}
	}

	// 稍后再看 / 收藏夹里点开的视频：/list/watchlater?bvid=BV... 或 /list/ml123?bvid=BV...
	if bv := u.Query().Get("bvid"); bvRe.MatchString(bv) {
		return normalizeBV(bv[:2], bv[2:], p), true
	}

	switch {
	case strings.Contains(lowerPath, "/lists/"), strings.Contains(lowerPath, "/favlist"),
		strings.Contains(lowerPath, "/collectiondetail"), strings.Contains(lowerPath, "/list/"):
		return Item{Input: u.String(), URL: u.String(), Kind: KindBatch}, true
	case strings.HasPrefix(lowerPath, "/bangumi/"):
		return Item{Input: u.String(), Kind: KindFailed, Note: "暂不支持番剧 / 影视链接"}, true
	case strings.HasPrefix(lowerPath, "/video/"):
		return Item{Input: u.String(), Kind: KindFailed, Note: "链接里没有识别到 BV 号或 av 号"}, true
	default:
		return Item{Input: u.String(), Kind: KindFailed, Note: "不支持的页面"}, true
	}
}

// pageParam 读取 ?p=N；只有多 P 的第 2 P 起才保留。
func pageParam(u *url.URL) int {
	p, err := strconv.Atoi(u.Query().Get("p"))
	if err != nil || p <= 1 {
		return 0
	}
	return p
}

func normalizeBV(prefix, rest string, p int) Item {
	bv := "BV" + rest
	out := "https://www.bilibili.com/video/" + bv + "/"
	if p > 1 {
		out += "?p=" + strconv.Itoa(p)
	}
	return Item{Input: bv, URL: out, Kind: KindVideo}
}

// resolveShort 解析 b23.tv 短链，拿到 302 的 Location。
func resolveShort(shortURL string) (string, bool) {
	client := &http.Client{
		Timeout: 8 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequest(http.MethodGet, shortURL, nil)
	if err != nil {
		return "", false
	}
	req.Header.Set("User-Agent", browserUA)
	resp, err := client.Do(req)
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 1024))

	loc := resp.Header.Get("Location")
	if loc == "" {
		return "", false
	}
	base, err := url.Parse(shortURL)
	if err != nil {
		return "", false
	}
	target, err := base.Parse(loc)
	if err != nil {
		return "", false
	}
	return target.String(), true
}

// resolveAV 通过 B 站接口把 av 号换成 BV 号。
func resolveAV(aid, p int) Item {
	client := newClient()
	endpoint := "https://api.bilibili.com/x/web-interface/view?aid=" + strconv.Itoa(aid)
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return avFailed(aid, p)
	}
	req.Header.Set("User-Agent", browserUA)
	resp, err := client.Do(req)
	if err != nil {
		return avFailed(aid, p)
	}
	defer resp.Body.Close()

	var body struct {
		Code int `json:"code"`
		Data struct {
			Bvid string `json:"bvid"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64*1024)).Decode(&body); err != nil || body.Code != 0 || body.Data.Bvid == "" {
		return avFailed(aid, p)
	}
	it := normalizeBV("BV", body.Data.Bvid[2:], p)
	it.Input = "av" + strconv.Itoa(aid)
	return it
}

func avFailed(aid, p int) Item {
	return Item{Input: "av" + strconv.Itoa(aid), Kind: KindFailed, Note: "av 号转换失败，请检查网络或改用 BV 链接"}
}

const browserUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0 Safari/537.36"
