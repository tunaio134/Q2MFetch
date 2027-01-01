package main

import (
	"errors"
	"path/filepath"
	"strings"
	"sync"

	"github.com/tunaio134/Q2MFetch/internal/config"
	"github.com/tunaio134/Q2MFetch/internal/tools"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// SettingsService 处理设置页：外部工具的探测、选择与保存。
type SettingsService struct {
	app *application.App
	mu  sync.Mutex
	cfg *config.Config
}

func NewSettingsService() *SettingsService {
	return &SettingsService{cfg: config.Load()}
}

func (s *SettingsService) setApp(app *application.App) {
	s.app = app
}

// DetectTools 重新扫描 yt-dlp 与 ffmpeg，返回各自的候选列表和当前选中项。
func (s *SettingsService) DetectTools() []tools.Tool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.detectLocked()
}

func (s *SettingsService) detectLocked() []tools.Tool {
	result := make([]tools.Tool, 0, len(tools.Names))
	for _, name := range tools.Names {
		result = append(result, tools.Detect(name, s.cfg.Tools[name]))
	}
	return result
}

// SelectTool 记录用户在下拉菜单里选中的工具路径。
func (s *SettingsService) SelectTool(name, path string) ([]tools.Tool, error) {
	if !tools.ValidName(name) {
		return nil, errors.New("未知工具：" + name)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cfg.Tools[name] = path
	if err := s.cfg.Save(); err != nil {
		return nil, err
	}
	return s.detectLocked(), nil
}

// PickTool 弹出系统文件选择框，校验通过后采用用户手动指定的可执行文件。
// 用户取消选择时原样返回当前工具列表。
func (s *SettingsService) PickTool(name string) ([]tools.Tool, error) {
	if !tools.ValidName(name) {
		return nil, errors.New("未知工具：" + name)
	}
	if s.app == nil {
		return nil, errors.New("应用尚未就绪")
	}

	s.mu.Lock()
	current := s.detectLocked()
	s.mu.Unlock()

	path, err := s.app.Dialog.OpenFile().
		SetTitle("选择 " + name + " 可执行文件").
		PromptForSingleSelection()
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(path) == "" {
		return current, nil
	}

	if _, ok := tools.Version(path, name); !ok {
		return nil, errors.New("这个文件不能作为 " + name + " 运行")
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.cfg.Tools[name] = filepath.Clean(path)
	if err := s.cfg.Save(); err != nil {
		return nil, err
	}
	return s.detectLocked(), nil
}
