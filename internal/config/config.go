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

// Load 读取配置；文件不存在或损坏时返回空配置而不是报错。
func Load() *Config {
	cfg := &Config{Tools: map[string]string{}}
	path, err := file()
	if err != nil {
		return cfg
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg
	}
	_ = json.Unmarshal(data, cfg)
	if cfg.Tools == nil {
		cfg.Tools = map[string]string{}
	}
	return cfg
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
