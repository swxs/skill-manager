package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	lib "github.com/swxs/skill-manager/internal/library"
	"github.com/swxs/skill-manager/internal/link"
)

type targetRequest struct {
	names []string
	urls  []string
}

func (t targetRequest) any() bool {
	return len(t.names) > 0 || len(t.urls) > 0
}

type hostSpec struct {
	name       string
	compatible bool
	homeDir    string
	projectDir string
}

var hostSpecs = []hostSpec{
	{name: "workbuddy", homeDir: ".workbuddy", projectDir: ".workbuddy"},
	{name: "codebuddy", homeDir: ".codebuddy", projectDir: ".codebuddy"},
	{name: "cursor", compatible: true},
	{name: "copilot", compatible: true},
	{name: "grok", compatible: true},
	{name: "grok-build", compatible: true},
	{name: "grok-bot", compatible: true},
	{name: "dsh", compatible: true},
	{name: "claude", homeDir: ".claude", projectDir: ".claude"},
	{name: "codex", compatible: true},
	{name: "gemini", compatible: true},
}

func lookupHost(name string) (hostSpec, bool) {
	for _, spec := range hostSpecs {
		if spec.name == name {
			return spec, true
		}
	}
	return hostSpec{}, false
}

func parseSyncStatus(args []string, allowGlobal bool) ([]string, bool, targetRequest, int) {
	var roots []string
	global := false
	var flags targetRequest
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--root":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "缺少 --root 的值")
				return nil, false, targetRequest{}, 2
			}
			roots = append(roots, args[i+1])
			i++
		case "--global":
			if !allowGlobal {
				fmt.Fprintln(os.Stderr, "该命令不接受 --global")
				return nil, false, targetRequest{}, 2
			}
			global = true
		case "--target":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				fmt.Fprintln(os.Stderr, "缺少 --target 的值")
				return nil, false, targetRequest{}, 2
			}
			flags.names = append(flags.names, args[i+1])
			i++
		case "--target-url":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				fmt.Fprintln(os.Stderr, "缺少 --target-url 的值")
				return nil, false, targetRequest{}, 2
			}
			flags.urls = append(flags.urls, args[i+1])
			i++
		default:
			fmt.Fprintf(os.Stderr, "无法识别的参数: %s\n", args[i])
			return nil, false, targetRequest{}, 2
		}
	}
	return roots, global, flags, 0
}

func warnUnknownTargets(names []string) {
	seen := map[string]bool{}
	for _, name := range names {
		if seen[name] {
			continue
		}
		seen[name] = true
		if _, ok := lookupHost(name); !ok {
			fmt.Printf("未知宿主软件: %s\n", name)
		}
	}
}

func defaultSkillsFolder(workspaceRoot string, global bool) (string, error) {
	if global {
		return lib.GlobalSkillsDir()
	}
	return filepath.Join(workspaceRoot, ".agents", lib.SkillsDirName), nil
}

func resolveTargetFolders(flags targetRequest, workspaceRoot string, global bool, skipDefault bool) ([]string, error) {
	defaultFolder, err := defaultSkillsFolder(workspaceRoot, global)
	if err != nil {
		return nil, err
	}
	userHome, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	var folders []string
	add := func(folder string) {
		folder = lib.Resolve(lib.ExpandUser(folder))
		if skipDefault && lib.SamePath(folder, defaultFolder) {
			return
		}
		for _, existing := range folders {
			if lib.SamePath(existing, folder) {
				return
			}
		}
		folders = append(folders, folder)
	}
	for _, name := range flags.names {
		spec, ok := lookupHost(name)
		if !ok {
			continue
		}
		if spec.compatible {
			add(defaultFolder)
			continue
		}
		if global {
			add(filepath.Join(userHome, spec.homeDir, lib.SkillsDirName))
			continue
		}
		add(filepath.Join(workspaceRoot, spec.projectDir, lib.SkillsDirName))
	}
	for _, raw := range flags.urls {
		add(raw)
	}
	return folders, nil
}

func applyTargetFolders(library string, entries []string, folders []string, workspaceRoot string, write, manageExclude bool) int {
	if len(folders) == 0 {
		return 0
	}
	desired, problems := link.Resolve(library, entries)
	code := 0
	for _, folder := range folders {
		if write {
			if err := os.MkdirAll(folder, 0o755); err != nil {
				fmt.Println(err.Error())
				if code < 1 {
					code = 1
				}
				continue
			}
		}
		fmt.Printf("目标: %s\n", folder)
		root := workspaceRoot
		if root == "" {
			root = folder
		}
		if next := link.Apply(root, desired, problems, write, nil, folder, manageExclude, library); next > code {
			code = next
		}
	}
	return code
}
