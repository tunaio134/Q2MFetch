package main

import (
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/tunaio134/Q2MFetch/internal/rule"
)

// RulesService 管理标题规则：读取、保存与按规则抽取标题。
type RulesService struct {
	mu    sync.Mutex
	rules []rule.Rule
}

func NewRulesService() *RulesService {
	rules, err := rule.Load()
	if err != nil {
		rules = []rule.Rule{}
	}
	return &RulesService{rules: rules}
}

// ListRules 返回已保存的全部规则（按当前顺序）。
func (s *RulesService) ListRules() []rule.Rule {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]rule.Rule, len(s.rules))
	copy(out, s.rules)
	return out
}

// SaveRules 校验并保存整套规则，返回补全 ID / 名称后的结果。
func (s *RulesService) SaveRules(rules []rule.Rule) ([]rule.Rule, error) {
	out := make([]rule.Rule, len(rules))
	seen := make(map[string]bool, len(rules))
	for i, r := range rules {
		r.Name = strings.TrimSpace(r.Name)
		if r.ID == "" || seen[r.ID] {
			r.ID = newRuleID()
		}
		seen[r.ID] = true
		if err := rule.Validate(r); err != nil {
			return nil, err
		}
		out[i] = r
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := rule.Save(out); err != nil {
		return nil, err
	}
	s.rules = out
	return s.copyLocked(), nil
}

// ExtractTitle 用启用的规则抽取一个标题，返回命中的规则与字段。
func (s *RulesService) ExtractTitle(title string) rule.Result {
	s.mu.Lock()
	rules := make([]rule.Rule, len(s.rules))
	copy(rules, s.rules)
	s.mu.Unlock()
	return rule.Extract(title, rules)
}

func (s *RulesService) copyLocked() []rule.Rule {
	out := make([]rule.Rule, len(s.rules))
	copy(out, s.rules)
	return out
}

func newRuleID() string {
	return "r" + strconv.FormatInt(time.Now().UnixNano(), 36)
}
