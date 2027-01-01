package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/tunaio134/Q2MFetch/internal/config"
	"github.com/tunaio134/Q2MFetch/internal/library"
	"github.com/tunaio134/Q2MFetch/internal/tools"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// LibraryState 是媒体库列表与当前选中项。
type LibraryState struct {
	Libraries []config.Library `json:"libraries"`
	ActiveID  string           `json:"activeId"`
}

// LibraryService 管理媒体库目录：添加 / 切换 / 扫描文件、批量改标签与重命名。
type LibraryService struct {
	app *application.App
	cfg *config.Config
	mu  sync.Mutex
}

func NewLibraryService(cfg *config.Config) *LibraryService {
	return &LibraryService{cfg: cfg}
}

func (s *LibraryService) setApp(app *application.App) {
	s.app = app
}

// State 返回媒体库列表与当前选中的媒体库。
func (s *LibraryService) State() LibraryState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stateLocked()
}

func (s *LibraryService) stateLocked() LibraryState {
	libs := make([]config.Library, len(s.cfg.Libraries))
	copy(libs, s.cfg.Libraries)
	return LibraryState{Libraries: libs, ActiveID: s.cfg.ActiveLibrary}
}

// PickLibrary 弹出系统目录选择框，把选中的目录添加为媒体库并设为当前。
// 用户取消时原样返回当前状态。
func (s *LibraryService) PickLibrary() (LibraryState, error) {
	if s.app == nil {
		return LibraryState{}, errors.New("应用尚未就绪")
	}
	dir, err := s.app.Dialog.OpenFile().
		SetTitle("选择媒体库目录").
		CanChooseFiles(false).
		CanChooseDirectories(true).
		CanCreateDirectories(true).
		PromptForSingleSelection()
	if err != nil {
		return LibraryState{}, err
	}
	if strings.TrimSpace(dir) == "" {
		return s.State(), nil
	}
	return s.AddLibrary("", dir)
}

// AddLibrary 把一个目录添加为媒体库；name 为空时用目录名。
func (s *LibraryService) AddLibrary(name, path string) (LibraryState, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return LibraryState{}, errors.New("请选择媒体库目录")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return LibraryState{}, errors.New("无效的目录：" + path)
	}
	abs = filepath.Clean(abs)
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		return LibraryState{}, errors.New("目录不存在：" + abs)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = filepath.Base(abs)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for _, lib := range s.cfg.Libraries {
		if sameLibraryPath(lib.Path, abs) {
			return LibraryState{}, errors.New("这个目录已经在媒体库列表里了")
		}
	}
	lib := config.Library{
		ID:   strconv.FormatInt(time.Now().UnixNano(), 36),
		Name: name,
		Path: abs,
	}
	s.cfg.Libraries = append(s.cfg.Libraries, lib)
	s.cfg.ActiveLibrary = lib.ID
	if err := s.cfg.Save(); err != nil {
		return LibraryState{}, err
	}
	return s.stateLocked(), nil
}

// RemoveLibrary 从列表移除一个媒体库（不会删除磁盘上的文件）。
func (s *LibraryService) RemoveLibrary(id string) (LibraryState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := -1
	for i, lib := range s.cfg.Libraries {
		if lib.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return LibraryState{}, errors.New("找不到这个媒体库")
	}
	s.cfg.Libraries = append(s.cfg.Libraries[:idx], s.cfg.Libraries[idx+1:]...)
	if s.cfg.ActiveLibrary == id {
		s.cfg.ActiveLibrary = ""
		if len(s.cfg.Libraries) > 0 {
			s.cfg.ActiveLibrary = s.cfg.Libraries[0].ID
		}
	}
	if err := s.cfg.Save(); err != nil {
		return LibraryState{}, err
	}
	return s.stateLocked(), nil
}

// SelectLibrary 切换当前媒体库。
func (s *LibraryService) SelectLibrary(id string) (LibraryState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	found := false
	for _, lib := range s.cfg.Libraries {
		if lib.ID == id {
			found = true
			break
		}
	}
	if !found {
		return LibraryState{}, errors.New("找不到这个媒体库")
	}
	s.cfg.ActiveLibrary = id
	if err := s.cfg.Save(); err != nil {
		return LibraryState{}, err
	}
	return s.stateLocked(), nil
}

// ListFiles 扫描当前媒体库，返回其中的音视频文件及其标签。
func (s *LibraryService) ListFiles() ([]library.MediaFile, error) {
	s.mu.Lock()
	dir := ""
	for _, lib := range s.cfg.Libraries {
		if lib.ID == s.cfg.ActiveLibrary {
			dir = lib.Path
			break
		}
	}
	s.mu.Unlock()
	if dir == "" {
		return []library.MediaFile{}, nil
	}
	return library.Scan(dir, s.ffprobePath())
}

// Preview 预览批量整理结果，不修改文件。
func (s *LibraryService) Preview(req library.BatchRequest) (library.BatchPlan, error) {
	if len(req.Paths) == 0 {
		return library.BatchPlan{Rows: []library.PlanRow{}}, nil
	}
	return library.Preview(req, s.ffprobePath())
}

// Apply 批量写入标签并按模板重命名。
func (s *LibraryService) Apply(req library.BatchRequest) (library.ApplyReport, error) {
	if len(req.Paths) == 0 {
		return library.ApplyReport{Rows: []library.PlanRow{}, Failed: []library.ApplyError{}}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	return library.Apply(ctx, req, s.ffmpegPath(), s.ffprobePath())
}

func (s *LibraryService) ffmpegPath() string {
	s.mu.Lock()
	saved := s.cfg.Tools[tools.FFmpeg]
	s.mu.Unlock()
	return tools.Detect(tools.FFmpeg, saved).Selected
}

// ffprobePath 优先用 ffmpeg 同目录的 ffprobe，其次是 PATH 里的。
func (s *LibraryService) ffprobePath() string {
	ffmpeg := s.ffmpegPath()
	exe := "ffprobe"
	if runtime.GOOS == "windows" {
		exe = "ffprobe.exe"
	}
	if ffmpeg != "" {
		p := filepath.Join(filepath.Dir(ffmpeg), exe)
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	if p, err := exec.LookPath("ffprobe"); err == nil {
		return p
	}
	return ""
}

func sameLibraryPath(a, b string) bool {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
	}
	return filepath.Clean(a) == filepath.Clean(b)
}
