package main

import "github.com/tunaio134/Q2MFetch/internal/link"

// ParseService 处理解析页：从粘贴的文本中提取 B 站链接。
type ParseService struct{}

// Extract 返回文本中识别到的链接及处理结果，保持出现顺序。
func (s *ParseService) Extract(text string) []link.Item {
	return link.Extract(text)
}
