package library

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

const (
	LockName         = ".skill-lock.json"
	DeclaredLockName = "skill-lock.json"
	ConfigName       = "skills.json"
	SkillsDirName    = "skills"
	ExcludeBegin     = "# begin skill-manager"
	ExcludeEnd       = "# end skill-manager"
	MissingPackHint  = "? 请先 install 本机目录或 Git 仓库 URL（可选 #ref），例如：install https://github.com/org/repo.git"
)

var installIgnore = map[string]bool{
	"__pycache__":  true,
	".venv":        true,
	"node_modules": true,
	".DS_Store":    true,
	LockName:       true,
}

func AgentHome() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".agents"), nil
}

func DefaultLibrary() (string, error) {
	home, err := AgentHome()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "skill-library"), nil
}

func GlobalConfigPath() (string, error) {
	home, err := AgentHome()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ConfigName), nil
}

func GlobalSkillsDir() (string, error) {
	home, err := AgentHome()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "skills"), nil
}

func ValidName(name string) bool {
	if name == "" || name == "." || name == ".." || strings.HasPrefix(name, ".") {
		return false
	}
	return !strings.ContainsAny(name, `/\`) && !strings.Contains(name, ":")
}

func CaseFold(s string) string {
	return strings.ToLower(s)
}

func SortFold(names []string) {
	sort.Slice(names, func(i, j int) bool {
		return CaseFold(names[i]) < CaseFold(names[j])
	})
}

func skillFiles(root string) ([]string, error) {
	var found []string
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return found, nil
	}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		for _, part := range strings.Split(rel, string(os.PathSeparator)) {
			if strings.HasPrefix(part, ".") && part != "." {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}
		if d.IsDir() || d.Name() != "SKILL.md" {
			return nil
		}
		found = append(found, path)
		return nil
	})
	return found, err
}

func ClassifySource(src string) (string, error) {
	files, err := skillFiles(src)
	if err != nil {
		return "", err
	}
	if len(files) == 0 {
		return "", fmt.Errorf("没有 SKILL.md: %s", src)
	}
	rootHas := IsFile(filepath.Join(src, "SKILL.md"))
	others := false
	for _, path := range files {
		if filepath.Dir(path) != src {
			others = true
			break
		}
	}
	if rootHas && !others {
		return "single", nil
	}
	if rootHas && others {
		return "mixed", nil
	}
	return "pack", nil
}

func DirectMembers(pack string) ([]string, map[string]string, error) {
	return listMembers(pack, false)
}

// RealMembers 只收真实技能文件夹，跳过符号链接和目录联接。
func RealMembers(pack string) ([]string, map[string]string, []string, error) {
	names, members, err := listMembers(pack, true)
	if err != nil {
		return nil, members, nil, err
	}
	skipped, err := linkedSkillNames(pack)
	return names, members, skipped, err
}

func listMembers(pack string, realOnly bool) ([]string, map[string]string, error) {
	members := map[string]string{}
	info, err := os.Stat(pack)
	if err != nil || !info.IsDir() {
		return nil, members, nil
	}
	entries, err := os.ReadDir(pack)
	if err != nil {
		return nil, nil, err
	}
	var names []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		child := filepath.Join(pack, entry.Name())
		if realOnly && isLink(child) {
			continue
		}
		if !IsDir(child) {
			continue
		}
		if IsFile(filepath.Join(child, "SKILL.md")) {
			members[entry.Name()] = child
			names = append(names, entry.Name())
		}
	}
	SortFold(names)
	return names, members, nil
}

func linkedSkillNames(pack string) ([]string, error) {
	entries, err := os.ReadDir(pack)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		child := filepath.Join(pack, entry.Name())
		if isLink(child) && IsFile(filepath.Join(child, "SKILL.md")) {
			names = append(names, entry.Name())
		}
	}
	SortFold(names)
	return names, nil
}

func isLink(path string) bool {
	_, err := os.Readlink(path)
	return err == nil
}

// ScanLocal 识别本机源。根上有 SKILL.md 为单个技能；否则收直接子目录里的真实技能文件夹。
func ScanLocal(src string) (kind string, members map[string]string, skipped []string, err error) {
	if isLink(src) {
		src = Resolve(src)
	}
	if !IsDir(src) {
		return "", nil, nil, fmt.Errorf("目录不存在: %s", src)
	}
	if IsFile(filepath.Join(src, "SKILL.md")) {
		return "pick", map[string]string{filepath.Base(src): src}, nil, nil
	}
	names, members, skipped, err := RealMembers(src)
	if err != nil {
		return "", nil, nil, err
	}
	if len(names) == 0 {
		return "", nil, skipped, fmt.Errorf("没有 SKILL.md: %s", src)
	}
	return "pack", members, skipped, nil
}

// LocalPackageName 从本机目录推导包名。
func LocalPackageName(src string) (string, error) {
	src = Resolve(ExpandUser(src))
	base := filepath.Base(src)
	parent := filepath.Base(filepath.Dir(src))
	grand := filepath.Base(filepath.Dir(filepath.Dir(src)))
	name := base
	if IsFile(filepath.Join(src, "SKILL.md")) {
		name = base
	} else if base == "skills" && parent == ".agents" {
		name = grand
	} else if base == "skills" {
		name = parent
	} else if base == ".agents" {
		name = parent
	}
	if !ValidName(name) {
		return "", fmt.Errorf("非法包名: %s", name)
	}
	return name, nil
}

// MoveTree 把目录移到目标。同一磁盘改名；跨盘则先复制，成功后再删源。
func MoveTree(src, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	if err := os.Rename(src, dest); err == nil {
		return nil
	}
	if err := CopyInstall(src, dest); err != nil {
		_ = RemoveTree(dest)
		return err
	}
	if err := RemoveTree(src); err != nil {
		_ = RemoveTree(dest)
		return err
	}
	return nil
}

type Pack struct {
	Kind    string
	Skills  []string
	Members map[string]string
}

func Inspect(pack string) (Pack, error) {
	rootHas := IsFile(filepath.Join(pack, "SKILL.md"))
	files, err := skillFiles(pack)
	if err != nil {
		return Pack{}, err
	}
	var descendants []string
	for _, path := range files {
		if filepath.Dir(path) != pack {
			descendants = append(descendants, path)
		}
	}
	if rootHas && len(descendants) > 0 {
		return Pack{
			Kind:    "mixed",
			Skills:  mixedSkillNames(pack, files),
			Members: map[string]string{filepath.Base(pack): pack},
		}, nil
	}
	if rootHas {
		name := filepath.Base(pack)
		return Pack{Kind: "single", Skills: []string{name}, Members: map[string]string{name: pack}}, nil
	}
	names, members, err := DirectMembers(pack)
	if err != nil {
		return Pack{}, err
	}
	return Pack{Kind: "pack", Skills: names, Members: members}, nil
}

func mixedSkillNames(pack string, files []string) []string {
	var names []string
	seen := map[string]bool{}
	base := filepath.Base(pack)
	for _, path := range files {
		name := base
		if filepath.Dir(path) != pack {
			name = filepath.Base(filepath.Dir(path))
		}
		if seen[CaseFold(name)] {
			rel, _ := filepath.Rel(pack, filepath.Dir(path))
			name = filepath.ToSlash(rel)
		}
		if seen[CaseFold(name)] {
			continue
		}
		seen[CaseFold(name)] = true
		names = append(names, name)
	}
	return names
}

func IsFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func IsDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func WriteLF(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

func ReadText(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	s := string(b)
	s = strings.TrimPrefix(s, "\uFEFF")
	return s, nil
}

func CopyInstall(src, dest string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		base := d.Name()
		if path != src && installIgnore[base] {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := dest
		if rel != "." {
			target = filepath.Join(dest, rel)
		}
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if d.Type()&os.ModeSymlink != 0 {
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		}
		return copyFile(path, target)
	})
}

func copyFile(src, dest string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func RemoveTree(path string) error {
	return os.RemoveAll(path)
}

// TreeHash 是技能文件夹的 Git 树哈希，与远端该路径的 tree SHA 相同。
func TreeHash(root string) (string, error) {
	sum, err := gitTree(root)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(sum), nil
}

type gitEntry struct {
	name string
	mode string
	sha  []byte
}

func gitTree(dir string) ([]byte, error) {
	items, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var entries []gitEntry
	for _, item := range items {
		if installIgnore[item.Name()] {
			continue
		}
		path := filepath.Join(dir, item.Name())
		mode := item.Type()
		if mode&os.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			if err != nil {
				return nil, err
			}
			entries = append(entries, gitEntry{name: item.Name(), mode: "120000", sha: gitBlob([]byte(target))})
			continue
		}
		if item.IsDir() {
			sha, err := gitTree(path)
			if err != nil {
				return nil, err
			}
			entries = append(entries, gitEntry{name: item.Name(), mode: "40000", sha: sha})
			continue
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		fileMode := "100644"
		info, err := item.Info()
		if err != nil {
			return nil, err
		}
		if info.Mode()&0o111 != 0 {
			fileMode = "100755"
		}
		entries = append(entries, gitEntry{name: item.Name(), mode: fileMode, sha: gitBlob(body)})
	}
	sort.Slice(entries, func(i, j int) bool {
		return gitName(entries[i]) < gitName(entries[j])
	})
	var body []byte
	for _, entry := range entries {
		body = append(body, entry.mode...)
		body = append(body, ' ')
		body = append(body, entry.name...)
		body = append(body, 0)
		body = append(body, entry.sha...)
	}
	return gitObject("tree", body), nil
}

func gitName(entry gitEntry) string {
	if entry.mode == "40000" {
		return entry.name + "/"
	}
	return entry.name
}

func gitBlob(body []byte) []byte {
	return gitObject("blob", body)
}

func gitObject(kind string, body []byte) []byte {
	sum := sha1.New()
	fmt.Fprintf(sum, "%s %d\x00", kind, len(body))
	sum.Write(body)
	return sum.Sum(nil)
}

func SamePath(left, right string) bool {
	lr := Resolve(left)
	rr := Resolve(right)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(lr, rr)
	}
	return lr == rr
}

func Resolve(p string) string {
	abs, err := filepath.Abs(p)
	if err != nil {
		abs = p
	}
	eval, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return filepath.Clean(abs)
	}
	return filepath.Clean(eval)
}

func ExpandUser(p string) string {
	if p == "~" || strings.HasPrefix(p, "~"+string(os.PathSeparator)) || strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return p
		}
		if p == "~" {
			return home
		}
		return filepath.Join(home, p[2:])
	}
	return p
}

func Exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}
