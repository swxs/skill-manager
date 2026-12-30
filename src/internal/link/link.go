package link

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/swxs/skill-manager/internal/gitpack"
	lib "github.com/swxs/skill-manager/internal/library"
	"github.com/swxs/skill-manager/internal/symlink"
)

func gitExcludeFile(root string) string {
	text := gitpack.Command(root, "rev-parse", "--git-path", "info/exclude")
	if text == "" {
		return ""
	}
	path := text
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	return path
}

func slashRel(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}

func folderShow(root, folder, name string) string {
	return slashRel(root, filepath.Join(folder, name))
}

func managedExcludeLines(root string) []string {
	exclude := gitExcludeFile(root)
	if exclude == "" || !lib.IsFile(exclude) {
		return nil
	}
	existing, err := lib.ReadText(exclude)
	if err != nil {
		return nil
	}
	begin := strings.Index(existing, lib.ExcludeBegin)
	end := strings.Index(existing, lib.ExcludeEnd)
	if begin == -1 || end == -1 || end <= begin {
		return nil
	}
	block := existing[begin+len(lib.ExcludeBegin) : end]
	var lines []string
	for _, line := range strings.Split(block, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func belongsToFolder(root, folder, line string) bool {
	folderRel := slashRel(root, folder)
	return line == folderRel || strings.HasPrefix(line, folderRel+"/")
}

func updateExclude(root string, relPaths []string) error {
	exclude := gitExcludeFile(root)
	if exclude == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(exclude), 0o755); err != nil {
		return err
	}
	existing := ""
	if lib.IsFile(exclude) {
		var err error
		existing, err = lib.ReadText(exclude)
		if err != nil {
			return err
		}
	}
	begin := strings.Index(existing, lib.ExcludeBegin)
	end := strings.Index(existing, lib.ExcludeEnd)
	if begin != -1 && end != -1 && end > begin {
		existing = existing[:begin] + existing[end+len(lib.ExcludeEnd):]
	}
	existing = strings.TrimSpace(existing)
	block := ""
	if len(relPaths) > 0 {
		lines := append([]string{lib.ExcludeBegin}, relPaths...)
		lines = append(lines, lib.ExcludeEnd)
		block = strings.Join(lines, "\n")
	}
	var parts []string
	if existing != "" {
		parts = append(parts, existing)
	}
	if block != "" {
		parts = append(parts, block)
	}
	text := strings.Join(parts, "\n\n")
	if text != "" {
		text += "\n"
	}
	return lib.WriteLF(exclude, text)
}

func skillsDir(root string) string {
	return filepath.Join(root, ".agents", lib.SkillsDirName)
}

func Resolve(library string, entries []string) (map[string]string, []string) {
	desired := map[string]string{}
	var problems []string
	order := []string{}
	for _, entry := range entries {
		packName, skillName := entry, ""
		single := false
		if i := strings.Index(entry, ":"); i >= 0 {
			packName = strings.TrimSpace(entry[:i])
			skillName = strings.TrimSpace(entry[i+1:])
		} else {
			packName = strings.TrimSpace(entry)
		}
		if !lib.ValidName(packName) || (skillName != "" && !lib.ValidName(skillName)) {
			problems = append(problems, "! 非法配置 "+entry)
			continue
		}
		pack := filepath.Join(library, packName)
		links := map[string]string{}
		mixed := false
		if lib.IsDir(pack) && symlink.Target(pack) == "" {
			info, err := lib.Inspect(pack)
			if err != nil {
				problems = append(problems, "! "+err.Error())
				continue
			}
			mixed = info.Kind == "mixed"
			if info.Kind == "mixed" {
				if skillName != "" {
					problems = append(problems, "! 混合包不能单拆 "+entry)
					continue
				}
				links[packName] = pack
			} else if skillName != "" {
				target := info.Members[skillName]
				if target == "" {
					problems = append(problems, fmt.Sprintf("! 包 %s 里没有技能 %s", packName, skillName))
					continue
				}
				links[skillName] = target
				single = true
			} else {
				for k, v := range info.Members {
					links[k] = v
				}
				if len(links) == 0 {
					problems = append(problems, fmt.Sprintf("! 包 %s 里没有可链接的技能", packName))
					continue
				}
			}
		} else if rec, ok := gitpack.LookupPack(library, packName); ok && rec.Kind == "locale" {
			if skillName != "" {
				target := rec.Skills[skillName]
				if target == "" || !lib.IsDir(target) || !lib.IsFile(filepath.Join(target, "SKILL.md")) {
					problems = append(problems, fmt.Sprintf("! 包 %s 里没有技能 %s", packName, skillName))
					continue
				}
				links[skillName] = target
				single = true
			} else {
				for name, target := range rec.Skills {
					if target == "" || !lib.IsDir(target) || !lib.IsFile(filepath.Join(target, "SKILL.md")) {
						problems = append(problems, fmt.Sprintf("! 源路径不在: %s", target))
						continue
					}
					links[name] = target
				}
				if len(links) == 0 {
					problems = append(problems, fmt.Sprintf("! 包 %s 里没有可链接的技能", packName))
					continue
				}
			}
		} else {
			problems = append(problems, "! 库中没有包 "+packName)
			continue
		}
		names := make([]string, 0, len(links))
		for name := range links {
			names = append(names, name)
		}
		lib.SortFold(names)
		for _, linkName := range names {
			target := links[linkName]
			if current, ok := desired[linkName]; ok && !lib.SamePath(current, target) {
				label := entry
				if !single && skillName == "" && !mixed {
					label = packName + ":" + linkName
				}
				problems = append(problems, fmt.Sprintf("! 同名跳过 %s（已占用 %s）", label, linkName))
				continue
			}
			if _, ok := desired[linkName]; !ok {
				order = append(order, linkName)
			}
			desired[linkName] = target
		}
	}
	_ = order
	return desired, problems
}

func LinkLabel(library, target, name string) string {
	if library == "" || target == "" {
		return name
	}
	rel, err := filepath.Rel(filepath.Clean(library), filepath.Clean(target))
	if err != nil {
		return name
	}
	rel = filepath.Clean(rel)
	if rel == "." || strings.HasPrefix(rel, "..") {
		if pack := localePackOf(library, target, name); pack != "" {
			return pack + ":" + name
		}
		return name
	}
	parts := strings.Split(rel, string(filepath.Separator))
	if len(parts) >= 2 {
		return parts[0] + ":" + parts[len(parts)-1]
	}
	if len(parts) == 1 && parts[0] != "" {
		return parts[0]
	}
	return name
}

func Apply(root string, desired map[string]string, problems []string, write bool, covered map[string]string, folder string, manageExclude bool, library string) int {
	root = lib.Resolve(root)
	if folder == "" {
		folder = skillsDir(root)
	}
	if covered == nil {
		covered = map[string]string{}
	}
	show := func(target, name string) string {
		return LinkLabel(library, target, name)
	}
	place := func(name string) string {
		return folderShow(root, folder, name)
	}
	var created, updated, removed, unchanged, owned, skipped []string
	seenCovered := map[string]bool{}
	linked := map[string]string{}

	if lib.IsDir(folder) {
		entries, _ := os.ReadDir(folder)
		names := make([]string, 0, len(entries))
		for _, entry := range entries {
			names = append(names, entry.Name())
		}
		lib.SortFold(names)
		for _, name := range names {
			if strings.HasPrefix(name, ".") {
				continue
			}
			entryPath := filepath.Join(folder, name)
			current := symlink.Target(entryPath)
			if _, ok := covered[name]; ok {
				seenCovered[name] = true
				if current == "" {
					problems = append(problems, fmt.Sprintf("! 冲突 %s: global 已覆盖，但 %s 是真实目录，未改动", name, place(name)))
				} else {
					if write {
						_ = symlink.Remove(entryPath)
					}
					removed = append(removed, show(current, name)+"（global 已覆盖）")
				}
				continue
			}
			wanted, hasWanted := desired[name]
			if current == "" {
				if hasWanted && lib.SamePath(entryPath, wanted) {
					unchanged = append(unchanged, show(wanted, name))
					linked[name] = wanted
					continue
				}
				if hasWanted {
					problems = append(problems, fmt.Sprintf("! 冲突 %s: %s 已是真实目录，未改动", name, place(name)))
				} else if lib.Exists(entryPath) {
					owned = append(owned, name)
				}
				continue
			}
			if !hasWanted {
				if write {
					_ = symlink.Remove(entryPath)
				}
				removed = append(removed, show(current, name))
				continue
			}
			if lib.SamePath(entryPath, wanted) {
				unchanged = append(unchanged, show(wanted, name))
				linked[name] = wanted
				continue
			}
			if write {
				_ = symlink.Remove(entryPath)
				kind, err := symlink.Create(entryPath, wanted)
				if err != nil {
					problems = append(problems, "! "+err.Error())
					continue
				}
				updated = append(updated, fmt.Sprintf("%s (%s)", show(wanted, name), kind))
			} else {
				updated = append(updated, show(wanted, name))
			}
			linked[name] = wanted
		}
	}

	names := make([]string, 0, len(desired))
	for name := range desired {
		names = append(names, name)
	}
	lib.SortFold(names)
	for _, name := range names {
		target := desired[name]
		if _, ok := linked[name]; ok {
			continue
		}
		conflict := false
		for _, item := range problems {
			if strings.HasPrefix(item, "! 冲突 "+name+":") {
				conflict = true
				break
			}
		}
		if conflict {
			continue
		}
		dest := filepath.Join(folder, name)
		if lib.Exists(dest) && symlink.Target(dest) == "" {
			if lib.SamePath(dest, target) {
				unchanged = append(unchanged, show(target, name))
				linked[name] = target
				continue
			}
			problems = append(problems, fmt.Sprintf("! 冲突 %s: %s 已是真实目录，未改动", name, place(name)))
			continue
		}
		if write {
			kind, err := symlink.Create(dest, target)
			if err != nil {
				problems = append(problems, "! "+err.Error())
				continue
			}
			created = append(created, fmt.Sprintf("%s (%s)", show(target, name), kind))
		} else {
			created = append(created, show(target, name))
		}
		linked[name] = target
	}

	coveredNames := make([]string, 0, len(covered))
	for name := range covered {
		coveredNames = append(coveredNames, name)
	}
	lib.SortFold(coveredNames)
	for _, name := range coveredNames {
		if !seenCovered[name] {
			skipped = append(skipped, show(covered[name], name))
		}
	}

	if write && manageExclude {
		var rel []string
		for _, line := range managedExcludeLines(root) {
			if belongsToFolder(root, folder, line) {
				continue
			}
			rel = append(rel, line)
		}
		for name, target := range linked {
			dest := filepath.Join(folder, name)
			if symlink.Target(dest) == "" && lib.Exists(dest) && lib.SamePath(dest, target) && localeAtPath(library, target) {
				agents := filepath.Join(root, ".agents", lib.SkillsDirName, name)
				if lib.SamePath(agents, dest) || (lib.Exists(agents) && symlink.Target(agents) == "" && lib.SamePath(agents, target)) {
					continue
				}
			}
			rel = append(rel, slashRel(root, dest))
		}
		lib.SortFold(rel)
		_ = updateExclude(root, rel)
	}

	if write {
		if len(created)+len(updated)+len(removed) > 0 {
			fmt.Println("已按配置同步")
		} else if len(problems) > 0 {
			fmt.Println("未完全对齐")
		} else {
			fmt.Println("已与配置一致")
		}
	} else {
		if len(created)+len(updated)+len(removed)+len(problems) > 0 {
			fmt.Println("未对齐")
		} else {
			fmt.Println("已与配置一致")
		}
	}
	for _, line := range created {
		if write {
			fmt.Printf("  + %s\n", line)
		} else {
			fmt.Printf("  + 缺少 %s\n", line)
		}
	}
	for _, line := range updated {
		if write {
			fmt.Printf("  ~ 更新 %s\n", line)
		} else {
			fmt.Printf("  ~ 指向不同 %s\n", line)
		}
	}
	for _, line := range removed {
		if write {
			fmt.Printf("  - 移除 %s\n", line)
		} else {
			fmt.Printf("  - 多余 %s\n", line)
		}
	}
	for _, line := range unchanged {
		fmt.Printf("  = 未变化 %s\n", line)
	}
	for _, line := range problems {
		if strings.HasPrefix(line, "!") {
			fmt.Printf("  %s\n", line)
		} else {
			fmt.Printf("  ! %s\n", line)
		}
	}
	if Contains(problems, "! 库中没有包") {
		fmt.Printf("  %s\n", lib.MissingPackHint)
	}
	for _, line := range owned {
		fmt.Printf("  · 跳过 %s（真实目录）\n", line)
	}
	for _, line := range skipped {
		fmt.Printf("  · 跳过 %s（global 已覆盖）\n", line)
	}
	if len(created)+len(updated)+len(removed)+len(unchanged)+len(problems)+len(owned)+len(skipped) == 0 {
		fmt.Println("  （配置的列表为空，未链入任何技能）")
	}
	if len(problems) > 0 {
		return 1
	}
	return 0
}

func localePackOf(library, target, name string) string {
	names, err := gitpack.PackKnown(library)
	if err != nil {
		return ""
	}
	for _, pack := range names {
		rec, ok := gitpack.LookupPack(library, pack)
		if !ok || rec.Kind != "locale" {
			continue
		}
		if url := rec.Skills[name]; url != "" && lib.SamePath(url, target) {
			return pack
		}
	}
	return ""
}

func localeAtPath(library, target string) bool {
	names, err := gitpack.PackKnown(library)
	if err != nil {
		return false
	}
	for _, name := range names {
		rec, ok := gitpack.LookupPack(library, name)
		if !ok || rec.Kind != "locale" {
			continue
		}
		for _, url := range rec.Skills {
			if lib.SamePath(url, target) {
				return true
			}
		}
	}
	return false
}

func Contains(items []string, sub string) bool {
	for _, item := range items {
		if strings.Contains(item, sub) {
			return true
		}
	}
	return false
}
