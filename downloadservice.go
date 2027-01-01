package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/tunaio134/Q2MFetch/internal/config"
	"github.com/tunaio134/Q2MFetch/internal/tools"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Task 是下载队列中的一个任务。
type Task struct {
	ID      int     `json:"id"`
	URL     string  `json:"url"`
	Status  string  `json:"status"`  // queued / running / done / failed
	Percent float64 `json:"percent"` // 0-100；源站未提供总大小时保持 0
	Size    int64   `json:"size"`    // 已下载字节
	Speed   string  `json:"speed"`   // 例如 2.3 MiB/s
	File    string  `json:"file"`    // 完成后的文件路径
	Error   string  `json:"error"`   // 失败原因
}

// DownloadOptions 是下载页上的当前选项。
type DownloadOptions struct {
	Dir    string `json:"dir"`
	Mode   string `json:"mode"`   // audio | video
	Format string `json:"format"` // mp3 | flac | m4a | opus | wav
}

// DownloadService 管理下载队列并用 yt-dlp 依次下载。
type DownloadService struct {
	app *application.App
	cfg *config.Config

	mu      sync.Mutex
	tasks   []*Task
	nextID  int
	running bool
	cancel  context.CancelFunc
}

func NewDownloadService(cfg *config.Config) *DownloadService {
	return &DownloadService{cfg: cfg}
}

func (s *DownloadService) setApp(app *application.App) {
	s.app = app
}

// Options 返回当前下载选项。
func (s *DownloadService) Options() DownloadOptions {
	s.mu.Lock()
	defer s.mu.Unlock()
	return DownloadOptions{Dir: s.cfg.Download.Dir, Mode: s.cfg.Download.Mode, Format: s.cfg.Download.Format}
}

// SetOptions 校验并保存下载选项，同时确保保存目录存在。
func (s *DownloadService) SetOptions(opts DownloadOptions) (DownloadOptions, error) {
	dir := strings.TrimSpace(opts.Dir)
	if dir == "" {
		dir = config.DefaultDownloadDir()
	}
	dir = filepath.Clean(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return DownloadOptions{}, errors.New("无法创建保存目录：" + err.Error())
	}
	if opts.Mode != "audio" && opts.Mode != "video" {
		return DownloadOptions{}, errors.New("不支持的下载模式")
	}
	switch opts.Format {
	case "mp3", "flac", "m4a", "opus", "wav":
	default:
		return DownloadOptions{}, errors.New("不支持的音频格式")
	}

	s.mu.Lock()
	s.cfg.Download = config.Download{Dir: dir, Mode: opts.Mode, Format: opts.Format}
	s.mu.Unlock()
	if err := s.cfg.Save(); err != nil {
		return DownloadOptions{}, err
	}
	return s.Options(), nil
}

// PickDir 弹出系统目录选择框，选定后保存为下载目录。
// 用户取消时原样返回当前选项。
func (s *DownloadService) PickDir() (DownloadOptions, error) {
	if s.app == nil {
		return DownloadOptions{}, errors.New("应用尚未就绪")
	}
	current := s.Options()
	dir, err := s.app.Dialog.OpenFile().
		SetTitle("选择下载保存目录").
		CanChooseFiles(false).
		CanChooseDirectories(true).
		CanCreateDirectories(true).
		SetDirectory(current.Dir).
		PromptForSingleSelection()
	if err != nil {
		return DownloadOptions{}, err
	}
	if strings.TrimSpace(dir) == "" {
		return current, nil
	}
	current.Dir = dir
	return s.SetOptions(current)
}

// Add 把解析得到的链接加入队列，已在队列中或已完成的不重复添加；返回实际加入数量。
func (s *DownloadService) Add(urls []string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	added := 0
	for _, raw := range urls {
		u := strings.TrimSpace(raw)
		if u == "" {
			continue
		}
		dup := false
		for _, t := range s.tasks {
			if t.URL == u && t.Status != "failed" {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		s.nextID++
		s.tasks = append(s.tasks, &Task{ID: s.nextID, URL: u, Status: "queued"})
		added++
	}
	return added, nil
}

// List 返回队列快照。
func (s *DownloadService) List() []Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		out = append(out, *t)
	}
	return out
}

// Remove 移除一个任务；正在下载的任务不能移除。
func (s *DownloadService) Remove(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, t := range s.tasks {
		if t.ID != id {
			continue
		}
		if t.Status == "running" {
			return errors.New("正在下载的任务不能移除")
		}
		s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
		return nil
	}
	return nil
}

// ClearFinished 清掉已完成与失败的任务，返回清除数量。
func (s *DownloadService) ClearFinished() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := s.tasks[:0]
	removed := 0
	for _, t := range s.tasks {
		if t.Status == "done" || t.Status == "failed" {
			removed++
			continue
		}
		kept = append(kept, t)
	}
	s.tasks = kept
	return removed
}

// Start 校验外部工具后开始依次下载队列里待下载的任务。
func (s *DownloadService) Start() error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return errors.New("下载正在进行中")
	}
	hasQueued := false
	for _, t := range s.tasks {
		if t.Status == "queued" {
			hasQueued = true
			break
		}
	}
	if !hasQueued {
		s.mu.Unlock()
		return errors.New("队列里没有待下载的任务")
	}
	opts := DownloadOptions{Dir: s.cfg.Download.Dir, Mode: s.cfg.Download.Mode, Format: s.cfg.Download.Format}
	savedYtDlp := s.cfg.Tools[tools.YtDlp]
	savedFFmpeg := s.cfg.Tools[tools.FFmpeg]
	cookieArgs := s.cfg.Cookie.Args()
	s.mu.Unlock()

	ytDlp := tools.Detect(tools.YtDlp, savedYtDlp).Selected
	if ytDlp == "" {
		return errors.New("未找到 yt-dlp，请先到设置页检查")
	}
	ffmpeg := tools.Detect(tools.FFmpeg, savedFFmpeg).Selected
	if ffmpeg == "" {
		return errors.New("未找到 ffmpeg，音频转换与视频合并都需要它")
	}
	if err := os.MkdirAll(opts.Dir, 0o755); err != nil {
		return errors.New("无法创建保存目录：" + err.Error())
	}

	ctx, cancel := context.WithCancel(context.Background())
	s.mu.Lock()
	s.running = true
	s.cancel = cancel
	s.mu.Unlock()

	go s.loop(ctx, ytDlp, filepath.Dir(ffmpeg), opts, cookieArgs)
	return nil
}

// Stop 停止当前下载；正在下载的任务标记为已停止，其余排队任务保留。
func (s *DownloadService) Stop() {
	s.mu.Lock()
	cancel := s.cancel
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (s *DownloadService) loop(ctx context.Context, ytDlp, ffmpegDir string, opts DownloadOptions, cookieArgs []string) {
	defer func() {
		s.mu.Lock()
		s.running = false
		s.cancel = nil
		s.mu.Unlock()
	}()

	for {
		if ctx.Err() != nil {
			return
		}
		t := s.takeQueued()
		if t == nil {
			return
		}
		s.runOne(ctx, t, ytDlp, ffmpegDir, opts, cookieArgs)
	}
}

func (s *DownloadService) takeQueued() *Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.tasks {
		if t.Status == "queued" {
			t.Status = "running"
			t.Percent = 0
			t.Size = 0
			t.Speed = ""
			t.File = ""
			t.Error = ""
			return t
		}
	}
	return nil
}

func (s *DownloadService) runOne(ctx context.Context, t *Task, ytDlp, ffmpegDir string, opts DownloadOptions, cookieArgs []string) {
	args := []string{
		"--newline",
		"--progress",
		"--no-playlist",
		"--no-simulate",
		"--no-warnings",
		"--progress-template",
		"download:Q2MPROG|%(progress.downloaded_bytes)s|%(progress.total_bytes)s|%(progress.total_bytes_estimate)s|%(progress.speed)s",
		"--print",
		"after_move:Q2MFILE|%(filepath)s",
		"--ffmpeg-location", ffmpegDir,
		"-P", opts.Dir,
		"-o", "%(title)s.%(ext)s",
	}
	if opts.Mode == "video" {
		args = append(args, "-f", "bv*+ba/b", "--merge-output-format", "mp4")
	} else {
		args = append(args, "-x", "--audio-format", opts.Format, "--audio-quality", "0")
	}
	args = append(args, cookieArgs...)
	args = append(args, t.URL)

	cmd := exec.CommandContext(ctx, ytDlp, args...)
	tools.HideWindow(cmd)
	var stderr cappedBuffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		s.finishTask(t, "failed", "", err.Error())
		return
	}
	if err := cmd.Start(); err != nil {
		s.finishTask(t, "failed", "", err.Error())
		return
	}

	file := ""
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.HasPrefix(line, "Q2MPROG|"):
			s.applyProgress(t, line)
		case strings.HasPrefix(line, "Q2MFILE|"):
			file = strings.TrimSpace(strings.TrimPrefix(line, "Q2MFILE|"))
		}
	}
	waitErr := cmd.Wait()

	if ctx.Err() != nil {
		s.finishTask(t, "failed", file, "已停止")
		return
	}
	if waitErr != nil {
		s.finishTask(t, "failed", file, errText(stderr.String(), waitErr))
		return
	}
	s.finishTask(t, "done", file, "")
}

func (s *DownloadService) applyProgress(t *Task, line string) {
	parts := strings.Split(line, "|")
	if len(parts) < 5 {
		return
	}
	size := parseNum(parts[1])
	total := parseNum(parts[2])
	if total <= 0 {
		total = parseNum(parts[3])
	}
	speed := parseNum(parts[4])

	s.mu.Lock()
	defer s.mu.Unlock()
	if size > 0 {
		t.Size = int64(size)
	}
	if total > 0 && size > 0 {
		pct := math.Min(100, size/total*100)
		if pct > t.Percent {
			t.Percent = math.Round(pct)
		}
	}
	if speed > 0 {
		t.Speed = humanSpeed(speed)
	} else {
		t.Speed = ""
	}
}

func (s *DownloadService) finishTask(t *Task, status, file, errMsg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t.Status = status
	t.File = file
	t.Error = errMsg
	t.Speed = ""
	if status == "done" {
		t.Percent = 100
	}
}

func parseNum(s string) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}

func humanSpeed(bytesPerSec float64) string {
	switch {
	case bytesPerSec >= 1024*1024:
		return fmt.Sprintf("%.1f MiB/s", bytesPerSec/(1024*1024))
	case bytesPerSec >= 1024:
		return fmt.Sprintf("%.0f KiB/s", bytesPerSec/1024)
	default:
		return fmt.Sprintf("%.0f B/s", bytesPerSec)
	}
}

// errText 取 yt-dlp stderr 最后一条有意义的行作为失败原因。
func errText(stderr string, waitErr error) string {
	lines := strings.Split(strings.TrimSpace(stderr), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		line = strings.TrimPrefix(line, "ERROR: ")
		if len(line) > 180 {
			line = line[:180] + "…"
		}
		return line
	}
	if waitErr != nil {
		return waitErr.Error()
	}
	return "下载失败"
}

// cappedBuffer 只保留最后一段输出，避免长任务的 stderr 无限增长。
type cappedBuffer struct {
	buf []byte
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	const keep = 8 * 1024
	c.buf = append(c.buf, p...)
	if len(c.buf) > keep {
		c.buf = c.buf[len(c.buf)-keep:]
	}
	return len(p), nil
}

func (c *cappedBuffer) String() string {
	return string(c.buf)
}
