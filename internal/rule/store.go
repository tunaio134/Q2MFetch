package rule

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/tunaio134/Q2MFetch/internal/config"
)

const storeVersion = 1

type storeFile struct {
	Version int    `json:"version"`
	Rules   []Rule `json:"rules"`
}

// Path 返回规则文件路径（配置目录下的 rules.json）。
func Path() (string, error) {
	dir, err := config.Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "rules.json"), nil
}

// Load 从 rules.json 读取规则；文件不存在时返回空列表。
func Load() ([]Rule, error) {
	p, err := Path()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return []Rule{}, nil
	}
	if err != nil {
		return nil, err
	}
	var f storeFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	if f.Rules == nil {
		f.Rules = []Rule{}
	}
	return f.Rules, nil
}

// Save 把规则写入 rules.json（先写临时文件再替换，避免写一半损坏）。
func Save(rules []Rule) error {
	p, err := Path()
	if err != nil {
		return err
	}
	if rules == nil {
		rules = []Rule{}
	}
	data, err := json.MarshalIndent(storeFile{Version: storeVersion, Rules: rules}, "", "  ")
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, p); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
