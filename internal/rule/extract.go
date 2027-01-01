package rule

import (
	"sort"
	"strings"
	"time"

	"github.com/dlclark/regexp2"
)

// DefaultSeparators 是标题预切分片时默认使用的分隔符集合（逐字符切分）。
const DefaultSeparators = "【】（）()[]《》-_|"

const regexTimeout = 200 * time.Millisecond

// SplitSegments 按分隔符字符集合把标题切成非空片段，片段两端去空白。
// separators 为空时使用 DefaultSeparators。
func SplitSegments(title, separators string) []string {
	if separators == "" {
		separators = DefaultSeparators
	}
	parts := strings.FieldsFunc(title, func(r rune) bool {
		return strings.ContainsRune(separators, r)
	})
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Extract 按优先级依次尝试所有启用的规则，返回第一条命中的结果。
func Extract(title string, rules []Rule) Result {
	if strings.TrimSpace(title) == "" {
		return Result{}
	}
	enabled := make([]Rule, 0, len(rules))
	for _, r := range rules {
		if r.Enabled {
			enabled = append(enabled, r)
		}
	}
	sort.SliceStable(enabled, func(i, j int) bool {
		return enabled[i].Priority < enabled[j].Priority
	})
	for _, r := range enabled {
		if fields, ok := MatchRule(title, r); ok {
			return Result{Matched: true, RuleID: r.ID, RuleName: r.Name, Fields: fields}
		}
	}
	return Result{}
}

// MatchRule 用单条规则尝试抽取标题；所有必填槽位都抽到值才算命中。
func MatchRule(title string, r Rule) (Fields, bool) {
	var fields Fields
	hit := false
	for _, slot := range r.Slots {
		if slot.Field == FieldDiscard {
			continue
		}
		val, ok := extractSlot(title, slot)
		val = strings.TrimSpace(val)
		if !ok || val == "" {
			if slot.Optional {
				continue
			}
			return Fields{}, false
		}
		fields.set(slot.Field, val)
		hit = true
	}
	if !hit {
		return Fields{}, false
	}
	return fields, true
}

func extractSlot(title string, s Slot) (string, bool) {
	switch s.Kind {
	case KindBetween:
		return extractBetween(title, s.Left, s.Right)
	case KindAfter:
		return extractAfter(title, s.Anchor, s.Stop)
	case KindSegment:
		return extractSegment(title, s.Separator, s.Index)
	case KindRegex:
		return extractRegex(title, s.Pattern, s.Group)
	}
	return "", false
}

func extractBetween(title, left, right string) (string, bool) {
	start := 0
	if left != "" {
		i := strings.Index(title, left)
		if i < 0 {
			return "", false
		}
		start = i + len(left)
	}
	rest := title[start:]
	if right == "" {
		return rest, true
	}
	j := strings.Index(rest, right)
	if j < 0 {
		return "", false
	}
	return rest[:j], true
}

func extractAfter(title, anchor, stop string) (string, bool) {
	i := strings.Index(title, anchor)
	if i < 0 {
		return "", false
	}
	rest := title[i+len(anchor):]
	if stop != "" {
		if j := strings.Index(rest, stop); j >= 0 {
			rest = rest[:j]
		}
	}
	return rest, true
}

func extractSegment(title, separators string, index int) (string, bool) {
	parts := SplitSegments(title, separators)
	n := len(parts)
	idx := index
	if idx > 0 {
		idx--
	} else if idx < 0 {
		idx = n + idx
	} else {
		return "", false
	}
	if idx < 0 || idx >= n {
		return "", false
	}
	return parts[idx], true
}

func extractRegex(title, pattern string, group int) (string, bool) {
	re, err := regexp2.Compile(pattern, regexp2.None)
	if err != nil {
		return "", false
	}
	re.MatchTimeout = regexTimeout
	m, err := re.FindStringMatch(title)
	if err != nil || m == nil {
		return "", false
	}
	g := group
	if g == 0 {
		// 没有写捕获组时取整段匹配；写了就默认取第 1 组。
		if m.GroupCount() > 1 {
			g = 1
		}
	}
	grp := m.GroupByNumber(g)
	if grp == nil || len(grp.Captures) == 0 {
		return "", false
	}
	return grp.String(), true
}
