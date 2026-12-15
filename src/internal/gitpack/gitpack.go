package gitpack

import (
	"bytes"
	"encoding/json"
	"fmt"
	lib "github.com/swxs/skill-manager/internal/library"
	"github.com/swxs/skill-manager/internal/symlink"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func Command(cwd string, args ...string) string {
	cmd := exec.Command("git", append([]string{"-C", cwd}, args...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return ""
	}
	text := strings.TrimSpace(stdout.String())
	if text == "" {
		text = strings.TrimSpace(stderr.String())
	}
	return text
}

func Combined(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if err != nil {
		if text == "" {
			text = err.Error()
		}
		return text, err
	}
	return text, nil
}

func Root(pack string) string {
	if lib.IsDir(filepath.Join(pack, ".git")) {
		return pack
	}
	info, err := lib.Inspect(pack)
	if err != nil {
		return ""
	}
	if info.Kind == "single" {
		nested := filepath.Join(pack, filepath.Base(pack))
		if lib.IsDir(filepath.Join(nested, ".git")) {
			return nested
		}
	}
	return ""
}

func Metadata(gitRoot, fallback string) map[string]string {
	meta := map[string]string{}
	if remote := Command(gitRoot, "remote", "get-url", "origin"); remote != "" {
		meta["source"] = remote
	} else if fallback != "" {
		meta["source"] = fallback
	}
	if revision := Command(gitRoot, "rev-parse", "HEAD"); revision != "" {
		meta["revision"] = revision
	}
	ref := Command(gitRoot, "symbolic-ref", "-q", "--short", "HEAD")
	if ref == "" {
		ref = Command(gitRoot, "describe", "--tags", "--always")
	}
	if ref != "" {
		meta["ref"] = ref
	}
	return meta
}

func IsURL(text string) bool {
	stripped := strings.TrimSpace(text)
	if stripped == "" {
		return false
	}
	if strings.HasPrefix(stripped, "git@") || strings.Contains(stripped, "://") || strings.HasSuffix(stripped, ".git") {
		return true
	}
	candidate := lib.ExpandUser(stripped)
	if lib.IsDir(candidate) && lib.Exists(filepath.Join(candidate, ".git")) {
		return true
	}
	return false
}

func ParseSpec(text string) (string, string) {
	stripped := strings.TrimSpace(text)
	ref := ""
	if i := strings.LastIndex(stripped, "#"); i >= 0 {
		ref = strings.TrimSpace(stripped[i+1:])
		stripped = strings.TrimSpace(stripped[:i])
	}
	return stripped, ref
}

func NameFromURL(url string) (string, error) {
	cleaned := strings.TrimRight(url, "/")
	if strings.HasSuffix(strings.ToLower(cleaned), ".git") {
		cleaned = cleaned[:len(cleaned)-4]
	}
	cleaned = strings.ReplaceAll(cleaned, ":", "/")
	cleaned = strings.ReplaceAll(cleaned, "\\", "/")
	name := cleaned
	if i := strings.LastIndex(cleaned, "/"); i >= 0 {
		name = cleaned[i+1:]
	}
	if !lib.ValidName(name) {
		return "", fmt.Errorf("无法从 URL 推导包名: %s", url)
	}
	return name, nil
}

func Clone(url, dest, ref string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	if text, err := Combined("clone", url, dest); err != nil {
		if text == "" {
			text = "git clone 失败"
		}
		return fmt.Errorf("%s", text)
	}
	if ref == "" {
		return nil
	}
	if text, err := Combined("-C", dest, "checkout", ref); err != nil {
		_ = lib.RemoveTree(dest)
		if text == "" {
			text = "无法检出 ref: " + ref
		}
		return fmt.Errorf("%s", text)
	}
	return nil
}

func CheckoutRef(pack, ref string) error {
	if strings.TrimSpace(ref) == "" {
		return fmt.Errorf("缺少 ref")
	}
	root := Root(pack)
	if root == "" {
		return fmt.Errorf("包不是 git 工作区，无法检出 %s", ref)
	}
	if text, err := Combined("-C", root, "fetch", "origin"); err != nil {
		if text == "" {
			text = "git fetch 失败"
		}
		return fmt.Errorf("%s", text)
	}
	text, err := Combined("-C", root, "status", "--porcelain")
	if err != nil {
		if text == "" {
			text = "无法读取工作区状态"
		}
		return fmt.Errorf("%s", text)
	}
	if text != "" {
		return fmt.Errorf("工作区不干净，未检出 %s", ref)
	}
	if text, err = Combined("-C", root, "checkout", ref); err != nil {
		if text == "" {
			text = "无法检出 ref: " + ref
		}
		return fmt.Errorf("%s", text)
	}
	return nil
}

const lockVersion = 2

type skillLock struct {
	URL  string `json:"url"`
	Hash string `json:"hash"`
}

func (s *skillLock) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		var url string
		if err := json.Unmarshal(data, &url); err != nil {
			return err
		}
		s.URL = url
		s.Hash = ""
		return nil
	}
	var raw struct {
		URL  string `json:"url"`
		Hash string `json:"hash"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	s.URL = raw.URL
	s.Hash = raw.Hash
	return nil
}

// CloneRef 是一次克隆：仓库地址加分支。不写入锁定。
type CloneRef struct {
	Clone  string
	Branch string
}

// SourceURL 是锁定里的一条安装地址。Kind 为 pack 或 pick。
type SourceURL struct {
	URL  string `json:"url"`
	Kind string `json:"kind"`
}

type lockEntry struct {
	Kind   string               `json:"kind"`
	URL    []SourceURL          `json:"url,omitempty"`
	Skills map[string]skillLock `json:"skills"`
}

func (e *lockEntry) UnmarshalJSON(data []byte) error {
	var raw struct {
		Kind   string          `json:"kind"`
		URL    []SourceURL     `json:"url"`
		Skills json.RawMessage `json:"skills"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	e.Kind = raw.Kind
	e.URL = nil
	for _, item := range raw.URL {
		if item.URL == "" || (item.Kind != "pack" && item.Kind != "pick") {
			continue
		}
		e.URL = append(e.URL, item)
	}
	e.Skills = map[string]skillLock{}
	if len(raw.Skills) == 0 || string(raw.Skills) == "null" {
		return nil
	}
	if raw.Skills[0] == '[' {
		return nil
	}
	return json.Unmarshal(raw.Skills, &e.Skills)
}

type lockFile struct {
	Version int                  `json:"version"`
	Packs   map[string]lockEntry `json:"packs"`
}

func LockPath(library string) string {
	return filepath.Join(library, lib.LockName)
}

func readLock(library string) lockFile {
	path := LockPath(library)
	raw, err := lib.ReadText(path)
	if err != nil {
		return lockFile{Version: lockVersion, Packs: map[string]lockEntry{}}
	}
	var data lockFile
	if err := json.Unmarshal([]byte(raw), &data); err != nil || data.Packs == nil {
		return lockFile{Version: lockVersion, Packs: map[string]lockEntry{}}
	}
	return data
}

func PackDirs(library string) ([]string, error) {
	if !lib.IsDir(library) {
		return nil, nil
	}
	entries, err := os.ReadDir(library)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		full := filepath.Join(library, entry.Name())
		if symlink.Target(full) != "" {
			continue
		}
		names = append(names, entry.Name())
	}
	lib.SortFold(names)
	return names, nil
}

// WriteLock 按磁盘重写锁定。overrides 是这次要写下的 包名 → 技能名 → 安装地址。
// sources 是这次要追加的安装地址，已有的同地址保留。没有地址的技能不写入。不读包里的 .git。
func WriteLock(library string, overrides map[string]map[string]string, hashes map[string]map[string]string, sources map[string]SourceURL, recompute bool) error {
	if err := os.MkdirAll(library, 0o755); err != nil {
		return err
	}
	previous := readLock(library)
	names, err := PackDirs(library)
	if err != nil {
		return err
	}
	packs := map[string]lockEntry{}
	for _, name := range names {
		pack := filepath.Join(library, name)
		info, err := lib.Inspect(pack)
		if err != nil {
			return err
		}
		old := map[string]skillLock{}
		if prev, ok := previous.Packs[name]; ok && prev.Skills != nil {
			old = prev.Skills
		}
		fresh := overrides[name]
		skills := map[string]skillLock{}
		for _, skill := range info.Skills {
			url := ""
			if fresh != nil {
				if u, ok := fresh[skill]; ok {
					url = u
				} else if prev, ok := old[skill]; ok {
					url = prev.URL
				}
			} else if prev, ok := old[skill]; ok {
				url = prev.URL
			}
			if url == "" {
				continue
			}
			hash := ""
			if !recompute {
				if packHashes := hashes[name]; packHashes != nil {
					hash = packHashes[skill]
				}
				if hash == "" {
					if prev, ok := old[skill]; ok {
						hash = prev.Hash
					}
				}
			}
			if hash == "" {
				dir := info.Members[skill]
				if dir == "" {
					dir = filepath.Join(pack, skill)
				}
				var err error
				hash, err = lib.TreeHash(dir)
				if err != nil {
					return err
				}
			}
			skills[skill] = skillLock{URL: url, Hash: hash}
		}
		var urls []SourceURL
		if prev, ok := previous.Packs[name]; ok {
			urls = append(urls, prev.URL...)
		}
		if sources != nil {
			if add, ok := sources[name]; ok && add.URL != "" && (add.Kind == "pack" || add.Kind == "pick") && !hasSource(urls, add.URL) {
				urls = append(urls, SourceURL{URL: add.URL, Kind: add.Kind})
			}
		}
		packs[name] = lockEntry{Kind: outerKind(skills, urls), URL: urls, Skills: skills}
	}
	payload, err := json.MarshalIndent(lockFile{Version: lockVersion, Packs: packs}, "", "  ")
	if err != nil {
		return err
	}
	return lib.WriteLF(LockPath(library), string(payload)+"\n")
}

// Selection 是技能声明对一个包的选择。All 为真时保留技能库锁定里该包的全部技能。
type Selection struct {
	All    bool
	Skills map[string]bool
}

type selectionSkill struct {
	URL string `json:"url"`
}

type selectionEntry struct {
	Kind   string                    `json:"kind"`
	URL    []SourceURL               `json:"url,omitempty"`
	Skills map[string]selectionSkill `json:"skills"`
}

type selectionFile struct {
	Version int                       `json:"version"`
	Packs   map[string]selectionEntry `json:"packs"`
}

// WriteSelectionLock 按技能声明重写 dir 里的 skill-lock.json，不改技能库锁定。
// 磁盘上没有的包不写。技能库锁定里没有、但磁盘上有的包记为 locale。
func WriteSelectionLock(dir, library string, picks map[string]Selection) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	data := readLock(library)
	packs := map[string]selectionEntry{}
	for name, pick := range picks {
		if !lib.IsDir(filepath.Join(library, name)) {
			continue
		}
		entry, ok := data.Packs[name]
		if !ok || recordedKind(entry) != "remote" {
			packs[name] = selectionEntry{Kind: "locale", Skills: map[string]selectionSkill{}}
			continue
		}
		skills := map[string]selectionSkill{}
		if entry.Skills != nil {
			if pick.All {
				for skill, rec := range entry.Skills {
					skills[skill] = selectionSkill{URL: rec.URL}
				}
			} else {
				for skill := range pick.Skills {
					rec, found := entry.Skills[skill]
					if !found {
						continue
					}
					skills[skill] = selectionSkill{URL: rec.URL}
				}
			}
		}
		var urls []SourceURL
		if len(entry.URL) > 0 {
			urls = append(urls, entry.URL...)
		}
		packs[name] = selectionEntry{Kind: "remote", URL: urls, Skills: skills}
	}
	payload, err := json.MarshalIndent(selectionFile{Version: lockVersion, Packs: packs}, "", "  ")
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, lib.DeclaredLockName)
	if err := lib.WriteLF(path, string(payload)+"\n"); err != nil {
		return "", err
	}
	return path, nil
}

// DeclaredSource 是工作区或全局工作区锁定里一个包的安装地址和技能名。
type DeclaredSource struct {
	URLs   []SourceURL
	Skills []string
}

// ReadDeclaredSources 读取 skill-lock.json。文件不存在时没有可安装项。
// locale 和没有安装地址的包不返回。
func ReadDeclaredSources(path string) (map[string]DeclaredSource, error) {
	if !lib.IsFile(path) {
		return nil, nil
	}
	raw, err := lib.ReadText(path)
	if err != nil {
		return nil, err
	}
	var data selectionFile
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return nil, fmt.Errorf("无法读取 %s", path)
	}
	if data.Packs == nil {
		return map[string]DeclaredSource{}, nil
	}
	out := map[string]DeclaredSource{}
	for name, entry := range data.Packs {
		if entry.Kind == "locale" {
			continue
		}
		var urls []SourceURL
		for _, item := range entry.URL {
			if item.URL == "" || (item.Kind != "pack" && item.Kind != "pick") {
				continue
			}
			urls = append(urls, item)
		}
		if len(urls) == 0 {
			continue
		}
		skills := make([]string, 0, len(entry.Skills))
		for skill := range entry.Skills {
			skills = append(skills, skill)
		}
		lib.SortFold(skills)
		out[name] = DeclaredSource{URLs: urls, Skills: skills}
	}
	return out, nil
}

func recordedKind(entry lockEntry) string {
	if entry.Kind == "remote" || entry.Kind == "locale" {
		return entry.Kind
	}
	return outerKind(entry.Skills, entry.URL)
}

func outerKind(skills map[string]skillLock, urls []SourceURL) string {
	if len(urls) > 0 {
		return "remote"
	}
	for _, skill := range skills {
		if skill.URL != "" {
			return "remote"
		}
	}
	return "locale"
}

func RefOf(raw string) (CloneRef, bool) {
	remote, err := ParseRemote(raw)
	if err != nil || remote.Clone == "" || remote.Branch == "" {
		return CloneRef{}, false
	}
	return CloneRef{Clone: remote.Clone, Branch: remote.Branch}, true
}

func hasSource(items []SourceURL, raw string) bool {
	for _, item := range items {
		if SameURL(item.URL, raw) {
			return true
		}
	}
	return false
}

// PackSources 返回这个包记下的安装地址。
func PackSources(library, packName string) []SourceURL {
	data := readLock(library)
	entry, ok := data.Packs[packName]
	if !ok {
		return nil
	}
	return append([]SourceURL(nil), entry.URL...)
}

// EffectiveKind 是列表里要显示的 remote 或 locale。
func EffectiveKind(library, packName string) string {
	data := readLock(library)
	entry, ok := data.Packs[packName]
	if ok && (entry.Kind == "remote" || entry.Kind == "locale") {
		return entry.Kind
	}
	skills := map[string]skillLock{}
	var urls []SourceURL
	if ok {
		skills = entry.Skills
		urls = entry.URL
	}
	return outerKind(skills, urls)
}

func SkillURL(library, pack, skill string) string {
	data := readLock(library)
	entry, ok := data.Packs[pack]
	if !ok || entry.Skills == nil {
		return ""
	}
	return entry.Skills[skill].URL
}

func SkillHash(library, pack, skill string) string {
	data := readLock(library)
	entry, ok := data.Packs[pack]
	if !ok || entry.Skills == nil {
		return ""
	}
	return entry.Skills[skill].Hash
}

func OriginDefaultBranch(gitRoot string) string {
	if ref := Command(gitRoot, "symbolic-ref", "refs/remotes/origin/HEAD"); ref != "" {
		if i := strings.LastIndex(ref, "/"); i >= 0 {
			return ref[i+1:]
		}
		return ref
	}
	for _, branch := range []string{"main", "master"} {
		if Command(gitRoot, "show-ref", "--verify", "refs/remotes/origin/"+branch) != "" {
			return branch
		}
	}
	if remote := Command(gitRoot, "branch", "-r"); remote != "" {
		for _, line := range strings.Split(remote, "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "origin/") && !strings.Contains(line, "HEAD") {
				return strings.SplitN(line, "/", 2)[1]
			}
		}
	}
	return "main"
}
