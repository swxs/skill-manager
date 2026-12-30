package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const workspaceComment = "// 前往 https://github.com/swxs/skill-manager/releases 安装技能\n// 工作区技能包。使用 `/skill-manager sync` 同步。\n"
const globalComment = "// 全局技能包。使用 `/skill-manager sync --global` 同步。\n"

func TestAddWritesWorkspaceComment(t *testing.T) {
	root, _, library := withHome(t)
	writeSkill(t, filepath.Join(library, "demo", "one"))
	repo := filepath.Join(root, "repo")
	if err := os.MkdirAll(filepath.Join(repo, ".agents"), 0o755); err != nil {
		t.Fatal(err)
	}
	if code, output := runCLI(t, library, "add", "--root", repo, "demo"); code != 0 {
		t.Fatal(output)
	}
	raw, err := os.ReadFile(filepath.Join(repo, ".agents", "skills.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(raw), workspaceComment) {
		t.Fatalf("%q", raw)
	}
}

func TestAddWritesGlobalComment(t *testing.T) {
	_, home, library := withHome(t)
	writeSkill(t, filepath.Join(library, "demo", "one"))
	if code, output := runCLI(t, library, "add", "--global", "demo"); code != 0 {
		t.Fatal(output)
	}
	raw, err := os.ReadFile(filepath.Join(home, "skills.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(raw), globalComment) {
		t.Fatalf("%q", raw)
	}
}

func TestInitWritesGlobalComment(t *testing.T) {
	_, home, library := withHome(t)
	skillsHome := filepath.Join(home, "skills")
	writeSkill(t, filepath.Join(skillsHome, "demo"))
	if code, output := runCLI(t, library, "init"); code != 0 {
		t.Fatal(output)
	}
	raw, err := os.ReadFile(filepath.Join(home, "skills.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(raw), globalComment) {
		t.Fatalf("%q", raw)
	}
}

func TestAddKeepsExistingComment(t *testing.T) {
	root, _, library := withHome(t)
	writeSkill(t, filepath.Join(library, "demo", "one"))
	writeSkill(t, filepath.Join(library, "demo", "two"))
	repo := filepath.Join(root, "repo")
	agents := filepath.Join(repo, ".agents")
	if err := os.MkdirAll(agents, 0o755); err != nil {
		t.Fatal(err)
	}
	old := "// 旧注释\n[\"demo:one\"]\n"
	if err := os.WriteFile(filepath.Join(agents, "skills.json"), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, output := runCLI(t, library, "add", "--root", repo, "demo:two"); code != 0 {
		t.Fatal(output)
	}
	raw, err := os.ReadFile(filepath.Join(agents, "skills.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(raw), "// 旧注释\n") {
		t.Fatalf("%q", raw)
	}
	if strings.Contains(string(raw), "工作区技能包") {
		t.Fatalf("%q", raw)
	}
}
