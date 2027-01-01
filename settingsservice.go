package main

import (
	"errors"
	"os"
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

// CookieOptions 返回当前的 B 站登录配置。
func (s *SettingsService) CookieOptions() config.Cookie {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg.Cookie
}

// SetCookie 校验并保存 B 站登录配置。
func (s *SettingsService) SetCookie(opts config.Cookie) (config.Cookie, error) {
	opts.Browser = strings.ToLower(strings.TrimSpace(opts.Browser))
	opts.File = strings.TrimSpace(opts.File)
	switch opts.Mode {
	case "none":
		opts = config.Cookie{Mode: "none"}
	case "browser":
		if !config.ValidBrowser(opts.Browser) {
			return config.Cookie{}, errors.New("不支持的浏览器")
		}
		opts.File = ""
	case "file":
		if opts.File == "" {
			return config.Cookie{}, errors.New("请先选择 cookies.txt 文件")
		}
		info, err := os.Stat(opts.File)
		if err != nil || info.IsDir() {
			return config.Cookie{}, errors.New("找不到 cookies.txt 文件")
		}
		opts.Browser = ""
	default:
		return config.Cookie{}, errors.New("未知的登录方式")
	}

	s.mu.Lock()
	s.cfg.Cookie = opts
	s.mu.Unlock()
	if err := s.cfg.Save(); err != nil {
		return config.Cookie{}, err
	}
	return opts, nil
}

// PickCookieFile 弹出文件选择框选择导出的 cookies.txt，选定后保存。
func (s *SettingsService) PickCookieFile() (config.Cookie, error) {
	if s.app == nil {
		return config.Cookie{}, errors.New("应用尚未就绪")
	}
	s.mu.Lock()
	current := s.cfg.Cookie
	s.mu.Unlock()

	path, err := s.app.Dialog.OpenFile().
		SetTitle("选择 cookies.txt").
		AddFilter("cookies.txt (*.txt)", "*.txt").
		PromptForSingleSelection()
	if err != nil {
		return config.Cookie{}, err
	}
	if strings.TrimSpace(path) == "" {
		return current, nil
	}
	return s.SetCookie(config.Cookie{Mode: "file", File: path})
}
