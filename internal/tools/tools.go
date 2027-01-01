// Package tools 负责探测本机的 yt-dlp 与 ffmpeg：找候选、跑版本。
package tools

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// 支持的外部工具名。
const (
	YtDlp  = "yt-dlp"
	FFmpeg = "ffmpeg"
)

// Names 是设置页里需要探测的工具，顺序即展示顺序。
var Names = []string{YtDlp, FFmpeg}

// Candidate 是一个找到的、可运行的工具文件。
type Candidate struct {
	Path    string `json:"path"`
	Version string `json:"version"`
	Source  string `json:"source"` // 已保存 / PATH / 常见目录 / 手动添加
}

// Tool 是某个工具的探测结果。
type Tool struct {
	Name       string      `json:"name"`
	Selected   string      `json:"selected"`
	Candidates []Candidate `json:"candidates"`
}

// ValidName 判断工具名是否受支持。
func ValidName(name string) bool {
	return name == YtDlp || name == FFmpeg
}

// HideWindow 让外部工具的子进程不弹出控制台窗口（Windows 下有效）。
func HideWindow(cmd *exec.Cmd) {
	hideWindow(cmd)
}

func exeName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func commonDirs() []string {
	var dirs []string
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		if la := os.Getenv("LOCALAPPDATA"); la != "" {
			dirs = append(dirs,
				filepath.Join(la, "Microsoft", "WinGet", "Links"),
				filepath.Join(la, "Q2MFetch", "bin"),
			)
		}
		if up := os.Getenv("USERPROFILE"); up != "" {
			dirs = append(dirs, filepath.Join(up, "scoop", "shims"))
		}
		if pd := os.Getenv("ProgramData"); pd != "" {
			dirs = append(dirs, filepath.Join(pd, "chocolatey", "bin"))
		}
		dirs = append(dirs, `C:\ffmpeg\bin`, `C:\Program Files\ffmpeg\bin`)
	case "darwin":
		dirs = append(dirs, "/opt/homebrew/bin", "/usr/local/bin")
	default:
		dirs = append(dirs, "/usr/local/bin", "/usr/bin", "/snap/bin")
	}
	if home != "" {
		dirs = append(dirs, filepath.Join(home, "bin"))
	}
	return dirs
}

func samePath(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

// Detect 探测一个工具：依次看已保存路径、PATH、常见目录，去重后逐个跑版本校验。
func Detect(name, saved string) Tool {
	t := Tool{Name: name}
	seen := map[string]bool{}
	add := func(p, source string) {
		if p == "" {
			return
		}
		abs, err := filepath.Abs(p)
		if err != nil {
			abs = p
		}
		key := strings.ToLower(filepath.Clean(abs))
		if seen[key] {
			return
		}
		info, err := os.Stat(abs)
		if err != nil || info.IsDir() {
			return
		}
		version, ok := Version(abs, name)
		if !ok {
			return
		}
		seen[key] = true
		t.Candidates = append(t.Candidates, Candidate{Path: abs, Version: version, Source: source})
	}

	add(saved, "已保存")
	if p, err := exec.LookPath(exeName(name)); err == nil {
		add(p, "PATH")
	}
	for _, dir := range commonDirs() {
		add(filepath.Join(dir, exeName(name)), "常见目录")
	}

	for _, c := range t.Candidates {
		if saved != "" && samePath(c.Path, saved) {
			t.Selected = c.Path
			break
		}
	}
	if t.Selected == "" && len(t.Candidates) > 0 {
		t.Selected = t.Candidates[0].Path
	}
	return t
}

var ffmpegVersionRe = regexp.MustCompile(`ffmpeg version (\S+)`)

// Version 运行工具拿版本号；文件不可执行或不是该工具时返回 false。
func Version(path, name string) (string, bool) {
	// pip 安装的 yt-dlp 启动器冷启动可能接近 5 秒，超时放宽一些
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	args := []string{"--version"}
	if name == FFmpeg {
		args = []string{"-version"}
	}
	cmd := exec.CommandContext(ctx, path, args...)
	hideWindow(cmd)

	out, err := cmd.Output()
	if err != nil {
		return "", false
	}
	text := string(out)
	if name == FFmpeg {
		if m := ffmpegVersionRe.FindStringSubmatch(text); m != nil {
			return m[1], true
		}
		return "", false
	}
	line := strings.TrimSpace(strings.SplitN(text, "\n", 2)[0])
	if line == "" {
		return "", false
	}
	return line, true
}
