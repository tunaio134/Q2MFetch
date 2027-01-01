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
	// Libraries 是用户添加的媒体库目录，ActiveLibrary 是当前选中的媒体库 ID。
	Libraries     []Library `json:"libraries"`
	ActiveLibrary string    `json:"activeLibrary"`
}

// Library 是一个媒体库：名字与本地目录。
type Library struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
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

// Download 是下载页的选项：存到哪里（媒体库 / 临时文件夹）、模式（仅音频 / 视频）与音频格式。
type Download struct {
	Target    string `json:"target"`    // library | temp
	LibraryID string `json:"libraryId"` // Target 为 library 时选中的媒体库
	TempDir   string `json:"tempDir"`   // Target 为 temp 时的存放目录
	// Dir 是旧版本单独设置的保存目录，仅用于迁移到 TempDir。
	Dir    string `json:"dir,omitempty"`
	Mode   string `json:"mode"`   // audio | video
	Format string `json:"format"` // mp3 | flac | m4a | opus | wav
}

// DefaultTempDir 返回默认的临时下载目录：用户下载文件夹下的 Q2MFetch。
func DefaultTempDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", "Q2MFetch")
	}
	return filepath.Join(home, "Downloads", "Q2MFetch")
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
	// 媒体库：去掉路径为空的项；当前选中的不存在时回落到第一个。
	kept := c.Libraries[:0]
	for _, lib := range c.Libraries {
		if lib.ID != "" && lib.Path != "" {
			kept = append(kept, lib)
		}
	}
	c.Libraries = kept
	if c.ActiveLibrary != "" {
		found := false
		for _, lib := range c.Libraries {
			if lib.ID == c.ActiveLibrary {
				found = true
				break
			}
		}
		if !found {
			c.ActiveLibrary = ""
		}
	}
	if c.ActiveLibrary == "" && len(c.Libraries) > 0 {
		c.ActiveLibrary = c.Libraries[0].ID
	}

	// 下载位置：旧版本只存了 dir，迁移到临时文件夹。
	if c.Download.TempDir == "" && c.Download.Dir != "" {
		c.Download.TempDir = c.Download.Dir
	}
	c.Download.Dir = ""
	if c.Download.Mode != "video" {
		c.Download.Mode = "audio"
	}
	switch c.Download.Format {
	case "mp3", "flac", "m4a", "opus", "wav":
	default:
		c.Download.Format = "mp3"
	}
	if c.Download.TempDir == "" {
		c.Download.TempDir = DefaultTempDir()
	}
	switch c.Download.Target {
	case "library":
		valid := false
		for _, lib := range c.Libraries {
			if lib.ID == c.Download.LibraryID {
				valid = true
				break
			}
		}
		if !valid {
			c.Download.LibraryID = ""
			// 选中的媒体库没了：有别的库就用当前库，没有就改回临时文件夹。
			if len(c.Libraries) > 0 {
				c.Download.LibraryID = c.ActiveLibrary
			} else {
				c.Download.Target = "temp"
			}
		}
	case "temp":
	default:
		if len(c.Libraries) > 0 {
			c.Download.Target = "library"
			c.Download.LibraryID = c.ActiveLibrary
		} else {
			c.Download.Target = "temp"
		}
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
