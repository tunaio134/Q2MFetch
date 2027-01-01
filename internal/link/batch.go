package link

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/tunaio134/Q2MFetch/internal/tools"
)

// flatNode 是 yt-dlp -J --flat-playlist 输出的最小结构，条目可能嵌套在 entries 里。
type flatNode struct {
	URL     string     `json:"url"`
	ID      string     `json:"id"`
	Entries []flatNode `json:"entries"`
}

// Expand 用 yt-dlp 的 flat-playlist 模式展开合集 / 收藏夹 / 分 P 列表等，返回其中的标准视频地址（按原顺序去重）。
// extraArgs 用于追加 yt-dlp 参数（例如 cookie）。
func Expand(ctx context.Context, ytDlp, rawURL string, extraArgs []string) ([]string, error) {
	args := []string{"--flat-playlist", "--no-warnings"}
	args = append(args, extraArgs...)
	args = append(args, "-J", rawURL)
	cmd := exec.CommandContext(ctx, ytDlp, args...)
	tools.HideWindow(cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, errors.New("yt-dlp 超时")
		}
		if msg := lastLine(stderr.String()); msg != "" {
			return nil, errors.New(msg)
		}
		return nil, err
	}

	var root flatNode
	if err := json.Unmarshal(stdout.Bytes(), &root); err != nil {
		return nil, fmt.Errorf("yt-dlp 输出无法解析")
	}

	seen := map[string]bool{}
	var out []string
	add := func(raw string) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return
		}
		if norm, ok := NormalizeVideo(raw); ok && !seen[norm] {
			seen[norm] = true
			out = append(out, norm)
		}
	}
	var walk func(n *flatNode)
	walk = func(n *flatNode) {
		add(n.URL)
		add(n.ID)
		for i := range n.Entries {
			walk(&n.Entries[i])
		}
	}
	walk(&root)
	return out, nil
}

// lastLine 取 stderr 最后一条非空行，去掉 yt-dlp 的 ERROR: 前缀，用作简短错误信息。
func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		line = strings.TrimPrefix(line, "ERROR: ")
		if len(line) > 160 {
			line = line[:160] + "…"
		}
		return line
	}
	return ""
}
