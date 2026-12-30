package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	lib "github.com/swxs/skill-manager/internal/library"
)

func finishUpgrade(library, packName string, code int) int {
	if code != 0 || packName != "skill-manager" {
		return code
	}
	return refreshSelfRuntime(library)
}

func refreshSelfRuntime(library string) int {
	dir := selfSkillDir(library)
	if dir == "" {
		fmt.Fprintln(os.Stderr, "没有启动脚本")
		return 1
	}
	script, args, err := selfLauncher(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		return 1
	}
	cmd := exec.Command(script, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Dir = dir
	if err := cmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "无法取得运行时")
		return 1
	}
	return 0
}

func selfSkillDir(library string) string {
	for _, dir := range []string{
		filepath.Join(library, "skill-manager", "skill-manager"),
		filepath.Join(library, "skill-manager"),
	} {
		if lib.IsFile(filepath.Join(dir, "SKILL.md")) && selfLauncherName(dir) != "" {
			return dir
		}
	}
	return ""
}

func selfLauncherName(dir string) string {
	if runtime.GOOS == "windows" {
		path := filepath.Join(dir, "scripts", "skill-manager.ps1")
		if lib.IsFile(path) {
			return path
		}
		return ""
	}
	path := filepath.Join(dir, "scripts", "skill-manager")
	if lib.IsFile(path) {
		return path
	}
	return ""
}

func selfLauncher(dir string) (string, []string, error) {
	script := selfLauncherName(dir)
	if script == "" {
		return "", nil, fmt.Errorf("没有启动脚本")
	}
	if runtime.GOOS == "windows" {
		return "powershell", []string{"-NoProfile", "-File", script, "--help"}, nil
	}
	if err := os.Chmod(script, 0o755); err != nil {
		return "", nil, err
	}
	return script, []string{"--help"}, nil
}
