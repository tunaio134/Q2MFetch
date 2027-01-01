// Package library 负责媒体库目录的扫描、标签读取、批量写入与重命名。
package library

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/tunaio134/Q2MFetch/internal/tools"
)

var audioExts = map[string]bool{
	"mp3": true, "flac": true, "m4a": true, "aac": true, "ogg": true,
	"opus": true, "wav": true, "ape": true, "wma": true,
}

var videoExts = map[string]bool{
	"mp4": true, "mkv": true, "webm": true, "flv": true, "mov": true, "avi": true, "m4v": true,
}

// MediaFile 是媒体库里的一个文件及其标签信息。
type MediaFile struct {
	Path        string  `json:"path"`
	Name        string  `json:"name"` // 文件名（含扩展名）
	Ext         string  `json:"ext"`  // 小写扩展名，不带点
	Kind        string  `json:"kind"` // audio | video
	Size        int64   `json:"size"`
	ModTime     int64   `json:"modTime"`
	Title       string  `json:"title"`
	Artist      string  `json:"artist"`
	Album       string  `json:"album"`
	AlbumArtist string  `json:"albumArtist"`
	Year        string  `json:"year"`
	Genre       string  `json:"genre"`
	Track       string  `json:"track"`
	Duration    float64 `json:"duration"` // 秒
}

// Scan 递归列出目录里的音频 / 视频文件并读取标签。
// ffprobe 为空时只返回文件名等信息（标题用去掉扩展名的文件名）。
func Scan(dir, ffprobe string) ([]MediaFile, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, errors.New("媒体库目录不存在：" + abs)
	}
	if !info.IsDir() {
		return nil, errors.New("不是目录：" + abs)
	}

	var paths []string
	_ = filepath.WalkDir(abs, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p != abs && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(p), "."))
		if audioExts[ext] || videoExts[ext] {
			paths = append(paths, p)
		}
		return nil
	})
	sort.Strings(paths)

	files := make([]MediaFile, len(paths))
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i, p := range paths {
		wg.Add(1)
		go func(i int, p string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			files[i] = Probe(p, ffprobe)
		}(i, p)
	}
	wg.Wait()
	return files, nil
}

// Probe 读取单个文件的标签信息。
func Probe(path, ffprobe string) MediaFile {
	name := filepath.Base(path)
	m := MediaFile{Path: path, Name: name}
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	m.Ext = ext
	switch {
	case audioExts[ext]:
		m.Kind = "audio"
	case videoExts[ext]:
		m.Kind = "video"
	}
	if info, err := os.Stat(path); err == nil {
		m.Size = info.Size()
		m.ModTime = info.ModTime().Unix()
	}
	m.Title = strings.TrimSuffix(name, filepath.Ext(name))
	if ffprobe == "" {
		return m
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, ffprobe, "-v", "error", "-print_format", "json", "-show_format", path)
	tools.HideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return m
	}
	var parsed struct {
		Format struct {
			Duration string            `json:"duration"`
			Tags     map[string]string `json:"tags"`
		} `json:"format"`
	}
	if json.Unmarshal(out, &parsed) != nil {
		return m
	}
	tags := make(map[string]string, len(parsed.Format.Tags))
	for k, v := range parsed.Format.Tags {
		tags[strings.ToLower(k)] = strings.TrimSpace(v)
	}
	pick := func(keys ...string) string {
		for _, k := range keys {
			if v := tags[k]; v != "" {
				return v
			}
		}
		return ""
	}
	if v := pick("title"); v != "" {
		m.Title = v
	}
	m.Artist = pick("artist")
	m.Album = pick("album")
	m.AlbumArtist = pick("album_artist", "albumartist")
	m.Year = normalizeYear(pick("date", "year"))
	m.Genre = pick("genre")
	m.Track = normalizeTrack(pick("track", "tracknumber"))
	if d, err := strconv.ParseFloat(parsed.Format.Duration, 64); err == nil && d > 0 {
		m.Duration = d
	}
	return m
}

// normalizeYear 从日期（2024 / 2024-05-01）里取出四位年份。
func normalizeYear(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 4 {
		for i := 0; i+4 <= len(v); i++ {
			if isDigits(v[i : i+4]) {
				return v[i : i+4]
			}
		}
	}
	return v
}

// normalizeTrack 把 "3/12" 这类写法归一成 "3"。
func normalizeTrack(v string) string {
	v = strings.TrimSpace(v)
	if i := strings.IndexByte(v, '/'); i > 0 {
		v = v[:i]
	}
	return strings.TrimSpace(v)
}

func isDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return len(s) > 0
}

// Patch 是批量修改标签时填写的字段；空字符串表示保持原值，TrackStart>0 时按顺序编号。
type Patch struct {
	Title       string `json:"title"`
	Artist      string `json:"artist"`
	Album       string `json:"album"`
	AlbumArtist string `json:"albumArtist"`
	Year        string `json:"year"`
	Genre       string `json:"genre"`
	TrackStart  int    `json:"trackStart"`
}

// BatchRequest 是一次批量整理请求。
type BatchRequest struct {
	Paths          []string `json:"paths"`
	Patch          Patch    `json:"patch"`
	RenameTemplate string   `json:"renameTemplate"` // 空表示不改文件名
}

// PlanRow 是预览表的一行：原文件名、新文件名与整理后的标签。
type PlanRow struct {
	Path        string `json:"path"`
	OldName     string `json:"oldName"`
	NewName     string `json:"newName"`
	Title       string `json:"title"`
	Artist      string `json:"artist"`
	Album       string `json:"album"`
	AlbumArtist string `json:"albumArtist"`
	Year        string `json:"year"`
	Genre       string `json:"genre"`
	Track       string `json:"track"`
	Changed     bool   `json:"changed"`  // 标签有变化
	Renamed     bool   `json:"renamed"`  // 文件名有变化
	Conflict    bool   `json:"conflict"` // 目标名被占用，已自动加序号
}

// BatchPlan 是批量整理的预览。
type BatchPlan struct {
	Rows []PlanRow `json:"rows"`
}

// ApplyError 记录某个文件应用失败的原因。
type ApplyError struct {
	Path  string `json:"path"`
	Error string `json:"error"`
}

// ApplyReport 是批量整理的执行结果。
type ApplyReport struct {
	Total   int          `json:"total"`
	Updated int          `json:"updated"` // 写入了标签的文件数
	Renamed int          `json:"renamed"` // 改了文件名的文件数
	Failed  []ApplyError `json:"failed"`
	Rows    []PlanRow    `json:"rows"`
}

type planItem struct {
	row     PlanRow
	orig    MediaFile
	merged  MediaFile
	newPath string
}

func tagChanged(a, b MediaFile) bool {
	return a.Title != b.Title || a.Artist != b.Artist || a.Album != b.Album ||
		a.AlbumArtist != b.AlbumArtist || a.Year != b.Year || a.Genre != b.Genre || a.Track != b.Track
}

func mergeTags(orig MediaFile, p Patch, index int) MediaFile {
	m := orig
	if v := strings.TrimSpace(p.Title); v != "" {
		m.Title = v
	}
	if v := strings.TrimSpace(p.Artist); v != "" {
		m.Artist = v
	}
	if v := strings.TrimSpace(p.Album); v != "" {
		m.Album = v
	}
	if v := strings.TrimSpace(p.AlbumArtist); v != "" {
		m.AlbumArtist = v
	}
	if v := strings.TrimSpace(p.Year); v != "" {
		m.Year = v
	}
	if v := strings.TrimSpace(p.Genre); v != "" {
		m.Genre = v
	}
	if p.TrackStart > 0 {
		m.Track = strconv.Itoa(p.TrackStart + index)
	}
	return m
}

// buildPlan 计算每个文件的最终标签与文件名；不做任何写入。
func buildPlan(req BatchRequest, ffprobe string) ([]planItem, error) {
	seen := make(map[string]bool, len(req.Paths))
	var items []planItem
	used := map[string]bool{} // 目录 + 小写文件名 → 已被预览占用的目标名

	for _, raw := range req.Paths {
		p := strings.TrimSpace(raw)
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		abs, err := filepath.Abs(p)
		if err != nil {
			continue
		}
		if _, err := os.Stat(abs); err != nil {
			continue
		}
		orig := Probe(abs, ffprobe)
		merged := mergeTags(orig, req.Patch, len(items))
		row := PlanRow{
			Path:        abs,
			OldName:     orig.Name,
			NewName:     orig.Name,
			Title:       merged.Title,
			Artist:      merged.Artist,
			Album:       merged.Album,
			AlbumArtist: merged.AlbumArtist,
			Year:        merged.Year,
			Genre:       merged.Genre,
			Track:       merged.Track,
			Changed:     tagChanged(orig, merged),
		}

		newName := orig.Name
		if strings.TrimSpace(req.RenameTemplate) != "" {
			base := SanitizeFilename(RenderTemplate(req.RenameTemplate, merged, len(items)))
			if base == "" {
				base = strings.TrimSuffix(orig.Name, filepath.Ext(orig.Name))
			}
			newName = base + "." + orig.Ext
		}

		dir := filepath.Dir(abs)
		// 目标与自身同一路径时不算改名；否则需要避开目录里已有的文件或本批次已占用的名字。
		if newName != orig.Name && !samePath(filepath.Join(dir, newName), abs) {
			finalName := newName
			if fileNameTaken(dir, finalName, used, abs) {
				row.Conflict = true
				stem := strings.TrimSuffix(finalName, "."+orig.Ext)
				for n := 1; ; n++ {
					candidate := fmt.Sprintf("%s (%d).%s", stem, n, orig.Ext)
					if !fileNameTaken(dir, candidate, used, abs) {
						finalName = candidate
						break
					}
				}
			}
			row.NewName = finalName
			row.Renamed = true
			used[filepath.Join(dir, strings.ToLower(finalName))] = true
		}
		items = append(items, planItem{row: row, orig: orig, merged: merged, newPath: filepath.Join(dir, row.NewName)})
	}
	return items, nil
}

func samePath(a, b string) bool {
	if strings.EqualFold(filepath.Clean(a), filepath.Clean(b)) {
		return true
	}
	ai, errA := os.Stat(a)
	bi, errB := os.Stat(b)
	if errA != nil || errB != nil {
		return false
	}
	return os.SameFile(ai, bi)
}

func fileNameTaken(dir, name string, used map[string]bool, self string) bool {
	if filepath.Clean(dir) == "" {
		return false
	}
	if used[filepath.Join(dir, strings.ToLower(name))] {
		return true
	}
	target := filepath.Join(dir, name)
	if _, err := os.Stat(target); err == nil && !samePath(target, self) {
		return true
	}
	return false
}

// Preview 生成批量整理的预览，不修改任何文件。
func Preview(req BatchRequest, ffprobe string) (BatchPlan, error) {
	items, err := buildPlan(req, ffprobe)
	if err != nil {
		return BatchPlan{}, err
	}
	rows := make([]PlanRow, len(items))
	for i, it := range items {
		rows[i] = it.row
	}
	return BatchPlan{Rows: rows}, nil
}

// Apply 按请求批量写入标签并重命名文件。
func Apply(ctx context.Context, req BatchRequest, ffmpeg, ffprobe string) (ApplyReport, error) {
	items, err := buildPlan(req, ffprobe)
	if err != nil {
		return ApplyReport{}, err
	}
	report := ApplyReport{Total: len(items), Failed: []ApplyError{}, Rows: make([]PlanRow, len(items))}
	for i, it := range items {
		report.Rows[i] = it.row
	}

	needFFmpeg := false
	for _, it := range items {
		if it.row.Changed {
			needFFmpeg = true
			break
		}
	}
	if needFFmpeg && ffmpeg == "" {
		return ApplyReport{}, errors.New("未找到 ffmpeg，写入标签需要它，请先到设置页检查")
	}

	for _, it := range items {
		if !it.row.Changed && !it.row.Renamed {
			continue
		}
		if err := applyOne(ctx, it, ffmpeg); err != nil {
			report.Failed = append(report.Failed, ApplyError{Path: it.row.Path, Error: err.Error()})
			continue
		}
		if it.row.Changed {
			report.Updated++
		}
		if it.row.Renamed {
			report.Renamed++
		}
	}
	return report, nil
}

func applyOne(ctx context.Context, it planItem, ffmpeg string) error {
	oldPath := it.orig.Path
	target := it.newPath
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	if it.row.Changed {
		tmp := filepath.Join(dir, fmt.Sprintf(".q2m-%d.tmp.%s", time.Now().UnixNano(), it.merged.Ext))
		if err := writeTags(ctx, ffmpeg, oldPath, tmp, it.merged); err != nil {
			_ = os.Remove(tmp)
			return err
		}
		if err := os.Rename(tmp, target); err != nil {
			_ = os.Remove(tmp)
			return err
		}
		if !samePath(oldPath, target) {
			if err := os.Remove(oldPath); err != nil {
				return fmt.Errorf("已生成新文件，但旧文件删除失败：%v", err)
			}
		}
		return nil
	}

	// 只有改名：直接重命名。
	if samePath(oldPath, target) {
		return nil
	}
	return os.Rename(oldPath, target)
}

func writeTags(ctx context.Context, ffmpeg, src, dst string, m MediaFile) error {
	args := []string{
		"-y", "-hide_banner", "-loglevel", "error",
		"-i", src,
		"-map", "0", "-c", "copy", "-map_metadata", "0",
		"-metadata", "title=" + m.Title,
		"-metadata", "artist=" + m.Artist,
		"-metadata", "album=" + m.Album,
		"-metadata", "album_artist=" + m.AlbumArtist,
		"-metadata", "genre=" + m.Genre,
	}
	if m.Year != "" {
		args = append(args, "-metadata", "date="+m.Year)
	} else {
		args = append(args, "-metadata", "date=")
	}
	if m.Track != "" {
		args = append(args, "-metadata", "track="+m.Track)
	}
	args = append(args, dst)

	c, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(c, ffmpeg, args...)
	tools.HideWindow(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := lastLine(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return errors.New("ffmpeg 写入标签失败：" + msg)
	}
	return nil
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if line := strings.TrimSpace(lines[i]); line != "" {
			if len(line) > 150 {
				line = line[:150] + "…"
			}
			return line
		}
	}
	return ""
}

// RenderTemplate 渲染文件名模板。
//
// 支持的占位符：{title} {artist} {album} {album_artist} {year} {genre} {track}
// 格式：{track:02d}；可选后缀：{artist? - } 表示 artist 非空时输出「artist 的值 + " - "」，为空则什么都不输出。
func RenderTemplate(tpl string, m MediaFile, index int) string {
	values := map[string]string{
		"title":        m.Title,
		"artist":       m.Artist,
		"album":        m.Album,
		"album_artist": m.AlbumArtist,
		"year":         m.Year,
		"genre":        m.Genre,
		"track":        m.Track,
		"index":        strconv.Itoa(index + 1),
	}
	var b strings.Builder
	i := 0
	for i < len(tpl) {
		c := tpl[i]
		if c != '{' {
			b.WriteByte(c)
			i++
			continue
		}
		end := strings.IndexByte(tpl[i:], '}')
		if end < 0 {
			b.WriteString(tpl[i:])
			break
		}
		expr := tpl[i+1 : i+end]
		i += end + 1
		b.WriteString(expand(expr, values))
	}
	out := b.String()
	// 清理空字段留下的多余空白与首尾分隔符。
	spaceRe := regexp.MustCompile(`[ \t]{2,}`)
	out = spaceRe.ReplaceAllString(out, " ")
	out = strings.TrimSpace(out)
	out = strings.Trim(out, "-_ ")
	out = strings.TrimSpace(out)
	return out
}

func expand(expr string, values map[string]string) string {
	suffix := ""
	optional := false
	if k := strings.IndexByte(expr, '?'); k >= 0 {
		optional = true
		suffix = expr[k+1:]
		expr = expr[:k]
	}
	name := expr
	format := ""
	if k := strings.IndexByte(expr, ':'); k >= 0 {
		name = expr[:k]
		format = expr[k+1:]
	}
	name = strings.TrimSpace(name)
	val, ok := values[name]
	if !ok {
		return ""
	}
	if format != "" && val != "" {
		if n, err := strconv.Atoi(val); err == nil {
			layout := format
			// 支持 02d 这类数字补零写法。
			if layout == "02d" {
				val = fmt.Sprintf("%02d", n)
			} else if layout == "03d" {
				val = fmt.Sprintf("%03d", n)
			}
		}
	}
	if optional {
		if strings.TrimSpace(val) == "" {
			return ""
		}
		return val + suffix
	}
	return val
}

var invalidNameChars = regexp.MustCompile(`[\\/:*?"<>|\x00-\x1f]`)

// SanitizeFilename 清理 Windows / macOS / Linux 文件名里的非法字符与结尾空白、句点。
func SanitizeFilename(name string) string {
	s := invalidNameChars.ReplaceAllString(name, "_")
	spaceRe := regexp.MustCompile(`[ \t]{2,}`)
	s = spaceRe.ReplaceAllString(s, " ")
	s = strings.TrimSpace(s)
	s = strings.TrimRight(s, ". ")
	if len(s) > 150 {
		s = strings.TrimSpace(s[:150])
	}
	return s
}
