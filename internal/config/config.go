// Package config 负责读写本地配置文件（%APPDATA%\Q2MFetch\config.json）。
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config 是持久化的用户设置。
type Config struct {
	// Tools 记录每个工具（yt-dlp / ffmpeg）用户选定的可执行文件路径。
	Tools map[string]string `json:"tools"`
	// Download 是下载页的选项。
	Download Download `json:"download"`
	// Cookie 是 B 站登录信息的来源。
	Cookie Cookie `json:"cookie"`
}

// Cookie 是 B 站登录信息的来源配置。
type Cookie struct {
	Mode    string `json:"mode"`    // none | browser | file
	Browser string `json:"browser"` // chrome | edge | firefox | brave | chromium
	File    string `json:"file"`    // cookies.txt 路径
}

// Args 返回 yt-dlp 需要的 cookie 参数；未配置时返回 nil。
func (c Cookie) Args() []string {
	switch c.Mode {
	case "file":
		if c.File != "" {
			return []string{"--cookies", c.File}
		}
	case "browser":
		if c.Browser != "" {
			return []string{"--cookies-from-browser", c.Browser}
		}
	}
	return nil
}

// ValidBrowser 判断浏览器名称是否受支持。
func ValidBrowser(name string) bool {
	switch name {
	case "chrome", "edge", "firefox", "brave", "chromium":
		return true
	}
	return false
}

// Download 是下载页的选项：保存目录、模式（仅音频 / 视频）与音频格式。
type Download struct {
	Dir    string `json:"dir"`
	Mode   string `json:"mode"`   // audio | video
	Format string `json:"format"` // mp3 | flac | m4a | opus | wav
}

// DefaultDownloadDir 返回默认保存目录：用户音乐文件夹下的 Q2MFetch。
func DefaultDownloadDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", "Q2MFetch")
	}
	return filepath.Join(home, "Music", "Q2MFetch")
}

// Dir 返回应用配置目录，不存在时创建。
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "Q2MFetch")
	return dir, os.MkdirAll(dir, 0o755)
}

func file() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// Load 读取配置；文件不存在或损坏时返回默认配置而不是报错。
func Load() *Config {
	cfg := &Config{}
	if path, err := file(); err == nil {
		if data, err := os.ReadFile(path); err == nil {
			_ = json.Unmarshal(data, cfg)
		}
	}
	cfg.applyDefaults()
	return cfg
}

func (c *Config) applyDefaults() {
	if c.Tools == nil {
		c.Tools = map[string]string{}
	}
	if c.Download.Dir == "" {
		c.Download.Dir = DefaultDownloadDir()
	}
	if c.Download.Mode != "video" {
		c.Download.Mode = "audio"
	}
	switch c.Download.Format {
	case "mp3", "flac", "m4a", "opus", "wav":
	default:
		c.Download.Format = "mp3"
	}
	switch c.Cookie.Mode {
	case "browser":
		if !ValidBrowser(c.Cookie.Browser) {
			c.Cookie = Cookie{Mode: "none"}
		}
	case "file":
		if c.Cookie.File == "" {
			c.Cookie = Cookie{Mode: "none"}
		}
	default:
		c.Cookie = Cookie{Mode: "none"}
	}
}

// Save 写回配置文件。
func (c *Config) Save() error {
	path, err := file()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
