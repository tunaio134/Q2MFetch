// Package rule 负责标题规则的模型、槽位提取与持久化（rules.json）。
package rule

import (
	"errors"
	"fmt"
	"strings"

	"github.com/dlclark/regexp2"
)

// Field 是规则能抽取的目标字段。
type Field string

const (
	FieldArtist  Field = "artist"
	FieldTitle   Field = "title"
	FieldAlbum   Field = "album"
	FieldYear    Field = "year"
	FieldTrack   Field = "track"
	FieldDiscard Field = "discard" // 丢弃，不写入任何字段
)

// SlotKind 是槽位的匹配方式。
type SlotKind string

const (
	KindBetween SlotKind = "between" // 取左右锚点之间的文本
	KindAfter   SlotKind = "after"   // 取锚点之后到结束词（或结尾）的文本
	KindSegment SlotKind = "segment" // 按分隔符切片后取第 N 片
	KindRegex   SlotKind = "regex"   // 手写正则（regexp2，支持环视等）
)

// Slot 是从标题里抽取一个字段的规则槽位。
type Slot struct {
	Field Field    `json:"field"`
	Kind  SlotKind `json:"kind"`

	// between
	Left  string `json:"left,omitempty"`
	Right string `json:"right,omitempty"`

	// after
	Anchor string `json:"anchor,omitempty"`
	Stop   string `json:"stop,omitempty"`

	// after / segment：分隔符；segment 留空时用 DefaultSeparators
	Separator string `json:"separator,omitempty"`
	// segment：第几片，从 1 开始，负数从末尾数
	Index int `json:"index,omitempty"`

	// regex：正则表达式与捕获组（0 表示有捕获组时取第 1 组，否则取整段匹配）
	Pattern string `json:"pattern,omitempty"`
	Group   int    `json:"group,omitempty"`

	// Optional 为 true 时抽不到也不影响整条规则命中
	Optional bool `json:"optional,omitempty"`
}

// Rule 是一套标题规则：按优先级（数值越小越优先）依次尝试。
type Rule struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Enabled  bool   `json:"enabled"`
	Priority int    `json:"priority"`
	Slots    []Slot `json:"slots"`
}

// Fields 是抽取出来的标签字段。
type Fields struct {
	Artist string `json:"artist"`
	Title  string `json:"title"`
	Album  string `json:"album"`
	Year   string `json:"year"`
	Track  string `json:"track"`
}

// Result 是对一个标题套用整套规则的结果。
type Result struct {
	Matched  bool   `json:"matched"`
	RuleID   string `json:"ruleId"`
	RuleName string `json:"ruleName"`
	Fields   Fields `json:"fields"`
}

// ValidField 判断字段名是否受支持。
func ValidField(f Field) bool {
	switch f {
	case FieldArtist, FieldTitle, FieldAlbum, FieldYear, FieldTrack, FieldDiscard:
		return true
	}
	return false
}

// Validate 检查一条规则的结构与正则是否合法。
func Validate(r Rule) error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("请填写规则名称")
	}
	if len(r.Slots) == 0 {
		return errors.New("规则至少需要一个槽位")
	}
	hasField := false
	for i, s := range r.Slots {
		n := i + 1
		if !ValidField(s.Field) {
			return fmt.Errorf("第 %d 个槽位：未知字段 %q", n, s.Field)
		}
		switch s.Kind {
		case KindBetween:
			if s.Left == "" && s.Right == "" {
				return fmt.Errorf("第 %d 个槽位：between 需要左锚点或右锚点", n)
			}
		case KindAfter:
			if s.Anchor == "" {
				return fmt.Errorf("第 %d 个槽位：after 需要锚点", n)
			}
		case KindSegment:
			if s.Index == 0 {
				return fmt.Errorf("第 %d 个槽位：分片序号不能为 0", n)
			}
		case KindRegex:
			if s.Pattern == "" {
				return fmt.Errorf("第 %d 个槽位：请填写正则表达式", n)
			}
			if s.Group < 0 {
				return fmt.Errorf("第 %d 个槽位：捕获组不能为负数", n)
			}
			if _, err := regexp2.Compile(s.Pattern, regexp2.None); err != nil {
				return fmt.Errorf("第 %d 个槽位：正则表达式无效：%v", n, err)
			}
		default:
			return fmt.Errorf("第 %d 个槽位：未知匹配方式 %q", n, s.Kind)
		}
		if s.Field != FieldDiscard {
			hasField = true
		}
	}
	if !hasField {
		return errors.New("规则至少需要映射一个字段")
	}
	return nil
}

func (f *Fields) set(field Field, value string) {
	switch field {
	case FieldArtist:
		f.Artist = value
	case FieldTitle:
		f.Title = value
	case FieldAlbum:
		f.Album = value
	case FieldYear:
		f.Year = value
	case FieldTrack:
		f.Track = value
	}
}
