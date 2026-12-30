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
	Hash string `json:"hash,omitempty"`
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
// 库外 locale 包留在锁定里；源路径失效时保留旧名单并返回错误。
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
	seen := map[string]bool{}
	for _, name := range names {
		seen[name] = true
		entry, err := lockDiskPack(library, name, previous, overrides, hashes, sources, recompute)
		if err != nil {
			return err
		}
		packs[name] = entry
	}
	var missing error
	for name, prev := range previous.Packs {
		if seen[name] {
			continue
		}
		if recordedKind(prev) != "locale" {
			continue
		}
		entry, err := refreshLocaleSources(prev)
		if err != nil && missing == nil {
			missing = err
		}
		packs[name] = entry
	}
	payload, err := json.MarshalIndent(lockFile{Version: lockVersion, Packs: packs}, "", "  ")
	if err != nil {
		return err
	}
	if err := lib.WriteLF(LockPath(library), string(payload)+"\n"); err != nil {
		return err
	}
	return missing
}

func lockDiskPack(library, name string, previous lockFile, overrides map[string]map[string]string, hashes map[string]map[string]string, sources map[string]SourceURL, recompute bool) (lockEntry, error) {
	pack := filepath.Join(library, name)
	info, err := lib.Inspect(pack)
	if err != nil {
		return lockEntry{}, err
	}
	old := map[string]skillLock{}
	var urls []SourceURL
	prevKind := ""
	if prev, ok := previous.Packs[name]; ok {
		if prev.Skills != nil {
			old = prev.Skills
		}
		urls = append(urls, prev.URL...)
		prevKind = recordedKind(prev)
	}
	if sources != nil {
		if add, ok := sources[name]; ok && add.URL != "" && (add.Kind == "pack" || add.Kind == "pick") && !hasSource(urls, add.URL) {
			urls = append(urls, SourceURL{URL: add.URL, Kind: add.Kind})
		}
	}
	fresh := overrides[name]
	locale := !hasGitAddress(urls, old, fresh) && (prevKind == "locale" || prevKind == "")
	if locale {
		return lockLocaleDisk(library, name, info, urls), nil
	}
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
			hash, err = lib.TreeHash(dir)
			if err != nil {
				return lockEntry{}, err
			}
		}
		skills[skill] = skillLock{URL: url, Hash: hash}
	}
	return lockEntry{Kind: outerKind(skills, urls), URL: urls, Skills: skills}, nil
}

func lockLocaleDisk(library, name string, info lib.Pack, urls []SourceURL) lockEntry {
	pack := filepath.Join(library, name)
	skills := map[string]skillLock{}
	for _, skill := range info.Skills {
		dir := info.Members[skill]
		if dir == "" {
			dir = filepath.Join(pack, skill)
		}
		skills[skill] = skillLock{URL: dir}
	}
	rewritten := rewriteLocaleURLs(library, name, info, urls)
	return lockEntry{Kind: "locale", URL: rewritten, Skills: skills}
}

func rewriteLocaleURLs(library, name string, info lib.Pack, urls []SourceURL) []SourceURL {
	pack := filepath.Join(library, name)
	if len(urls) == 0 {
		kind := "pack"
		if info.Kind == "single" {
			kind = "pick"
		}
		return []SourceURL{{URL: pack, Kind: kind}}
	}
	out := make([]SourceURL, 0, len(urls))
	for _, item := range urls {
		next := item
		if item.Kind == "pick" {
			skill := filepath.Base(item.URL)
			if dir := info.Members[skill]; dir != "" {
				next.URL = dir
			} else if info.Kind == "single" && len(info.Members) == 1 {
				for _, dir := range info.Members {
					next.URL = dir
				}
			}
		} else {
			next.URL = pack
			next.Kind = "pack"
		}
		out = append(out, next)
	}
	return out
}

func refreshLocaleSources(prev lockEntry) (lockEntry, error) {
	skills := map[string]skillLock{}
	var first error
	if len(prev.URL) == 0 {
		if prev.Skills != nil {
			skills = prev.Skills
		}
		return lockEntry{Kind: "locale", URL: prev.URL, Skills: skills}, nil
	}
	for _, source := range prev.URL {
		if source.Kind == "pick" {
			if !lib.IsDir(source.URL) || !lib.IsFile(filepath.Join(source.URL, "SKILL.md")) {
				if first == nil {
					first = fmt.Errorf("源路径不在: %s", source.URL)
				}
				keepLockedSkills(skills, prev, source.URL)
				continue
			}
			skills[filepath.Base(source.URL)] = skillLock{URL: source.URL}
			continue
		}
		if !lib.IsDir(source.URL) {
			if first == nil {
				first = fmt.Errorf("源路径不在: %s", source.URL)
			}
			keepPackSkills(skills, prev, source.URL)
			continue
		}
		_, members, _, err := lib.RealMembers(source.URL)
		if err != nil {
			if first == nil {
				first = err
			}
			keepPackSkills(skills, prev, source.URL)
			continue
		}
		for name, dir := range members {
			skills[name] = skillLock{URL: dir}
		}
	}
	return lockEntry{Kind: "locale", URL: append([]SourceURL(nil), prev.URL...), Skills: skills}, first
}

func keepLockedSkills(skills map[string]skillLock, prev lockEntry, raw string) {
	for name, rec := range prev.Skills {
		if SameLocal(rec.URL, raw) {
			skills[name] = rec
		}
	}
}

func keepPackSkills(skills map[string]skillLock, prev lockEntry, pack string) {
	prefix := lib.Resolve(pack)
	for name, rec := range prev.Skills {
		resolved := lib.Resolve(rec.URL)
		rel, err := filepath.Rel(prefix, resolved)
		if err != nil || strings.HasPrefix(rel, "..") {
			continue
		}
		skills[name] = rec
	}
}

// RecordLocale 把一个 locale 包写入技能库锁定，不要求库中已有该包目录。
func RecordLocale(library, packName string, urls []SourceURL, skills map[string]string) error {
	if err := os.MkdirAll(library, 0o755); err != nil {
		return err
	}
	data := readLock(library)
	if data.Packs == nil {
		data.Packs = map[string]lockEntry{}
	}
	entry := data.Packs[packName]
	entry.Kind = "locale"
	for _, add := range urls {
		if add.URL == "" || (add.Kind != "pack" && add.Kind != "pick") || hasSource(entry.URL, add.URL) {
			continue
		}
		entry.URL = append(entry.URL, add)
	}
	if entry.Skills == nil {
		entry.Skills = map[string]skillLock{}
	}
	for name, url := range skills {
		entry.Skills[name] = skillLock{URL: url}
	}
	data.Packs[packName] = entry
	data.Version = lockVersion
	payload, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return lib.WriteLF(LockPath(library), string(payload)+"\n")
}

// ReplaceLocaleSkills 重写 locale 包的技能名单。
func ReplaceLocaleSkills(library, packName string, skills map[string]string) error {
	data := readLock(library)
	entry, ok := data.Packs[packName]
	if !ok {
		return fmt.Errorf("没有这个技能: %s", packName)
	}
	next := map[string]skillLock{}
	for name, url := range skills {
		next[name] = skillLock{URL: url}
	}
	entry.Kind = "locale"
	entry.Skills = next
	data.Packs[packName] = entry
	payload, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return lib.WriteLF(LockPath(library), string(payload)+"\n")
}

// RewriteLocaleLibrary 把已迁入包的地址改成技能库内路径。
func RewriteLocaleLibrary(library, packName string) error {
	pack := filepath.Join(library, packName)
	info, err := lib.Inspect(pack)
	if err != nil {
		return err
	}
	data := readLock(library)
	entry := data.Packs[packName]
	skills := map[string]string{}
	for _, skill := range info.Skills {
		dir := info.Members[skill]
		if dir == "" {
			dir = filepath.Join(pack, skill)
		}
		skills[skill] = dir
	}
	entry.Kind = "locale"
	entry.URL = rewriteLocaleURLs(library, packName, info, entry.URL)
	entry.Skills = map[string]skillLock{}
	for name, url := range skills {
		entry.Skills[name] = skillLock{URL: url}
	}
	if data.Packs == nil {
		data.Packs = map[string]lockEntry{}
	}
	data.Packs[packName] = entry
	data.Version = lockVersion
	payload, err := json.MarshalIndent(data, "", "  ")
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
// 锁定里有的 locale 包即使库中无目录也写入。技能库锁定里没有、但磁盘上有的包记为 locale。
func WriteSelectionLock(dir, library string, picks map[string]Selection) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	data := readLock(library)
	packs := map[string]selectionEntry{}
	for name, pick := range picks {
		inLibrary := lib.IsDir(filepath.Join(library, name))
		entry, ok := data.Packs[name]
		if !inLibrary && (!ok || recordedKind(entry) != "locale") {
			continue
		}
		if !ok || recordedKind(entry) != "remote" {
			skills := map[string]selectionSkill{}
			var urls []SourceURL
			if ok {
				urls = append(urls, entry.URL...)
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
			}
			packs[name] = selectionEntry{Kind: "locale", URL: urls, Skills: skills}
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
	for _, item := range urls {
		if IsGitAddress(item.URL) {
			return "remote"
		}
	}
	for _, skill := range skills {
		if IsGitAddress(skill.URL) {
			return "remote"
		}
	}
	return "locale"
}

// IsGitAddress 判断锁定地址是不是 Git 安装地址。
func IsGitAddress(raw string) bool {
	_, err := ParseRemote(raw)
	return err == nil
}

// SameLocal 比较本机路径。
func SameLocal(left, right string) bool {
	if left == "" || right == "" {
		return false
	}
	return lib.SamePath(left, right)
}

func hasGitAddress(urls []SourceURL, skills map[string]skillLock, fresh map[string]string) bool {
	for _, item := range urls {
		if IsGitAddress(item.URL) {
			return true
		}
	}
	for _, skill := range skills {
		if IsGitAddress(skill.URL) {
			return true
		}
	}
	for _, url := range fresh {
		if IsGitAddress(url) {
			return true
		}
	}
	return false
}

// PackKnown 是技能库目录或锁定里的包名。
func PackKnown(library string) ([]string, error) {
	names, err := PackDirs(library)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, name := range names {
		seen[name] = true
	}
	data := readLock(library)
	for name, entry := range data.Packs {
		if seen[name] {
			continue
		}
		if recordedKind(entry) == "locale" {
			names = append(names, name)
			seen[name] = true
		}
	}
	lib.SortFold(names)
	return names, nil
}

// PackRecord 是锁定里一个包的类型、地址和技能路径。
type PackRecord struct {
	Kind   string
	URL    []SourceURL
	Skills map[string]string
}

// LookupPack 读取锁定里的一个包。
func LookupPack(library, packName string) (PackRecord, bool) {
	data := readLock(library)
	entry, ok := data.Packs[packName]
	if !ok {
		return PackRecord{}, false
	}
	skills := map[string]string{}
	for name, rec := range entry.Skills {
		skills[name] = rec.URL
	}
	return PackRecord{Kind: recordedKind(entry), URL: append([]SourceURL(nil), entry.URL...), Skills: skills}, true
}

// PackMigrated 判断 locale 包是否已在技能库里有目录。
func PackMigrated(library, packName string) bool {
	pack := filepath.Join(library, packName)
	return lib.IsDir(pack) && symlink.Target(pack) == ""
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
		if SameURL(item.URL, raw) || SameLocal(item.URL, raw) {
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
