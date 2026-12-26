package tests

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/swxs/skill-manager/internal/symlink"
)

func setupDeclaredRepo(t *testing.T) (root, home, library, repo string) {
	t.Helper()
	root, home, library = withHome(t)
	source := filepath.Join(root, "sources", "demo")
	writeSkill(t, filepath.Join(source, "one"))
	writeSkill(t, filepath.Join(source, "two"))
	if code, output := runCLI(t, library, "install", source); code != 0 {
		t.Fatal(output)
	}
	repo = filepath.Join(root, "repo")
	if err := os.Mkdir(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, repo, "init", "-q")
	if code, output := runCLI(t, library, "add", "--root", repo, "demo"); code != 0 {
		t.Fatal(output)
	}
	return root, home, library, repo
}

func TestSyncWithoutTargetKeepsAgentsOnly(t *testing.T) {
	_, _, library, repo := setupDeclaredRepo(t)
	if code, output := runCLI(t, library, "sync", "--root", repo); code != 0 {
		t.Fatal(output)
	}
	if symlink.Target(filepath.Join(repo, ".agents", "skills", "one")) == "" {
		t.Fatal("default link missing")
	}
	if _, err := os.Stat(filepath.Join(repo, ".workbuddy", "skills")); !os.IsNotExist(err) {
		t.Fatal("workbuddy path should stay absent", err)
	}
}

func TestSyncTargetWorkbuddyLinksWorkspaceAndExclude(t *testing.T) {
	_, _, library, repo := setupDeclaredRepo(t)
	if code, output := runCLI(t, library, "sync", "--root", repo, "--target", "workbuddy"); code != 0 {
		t.Fatal(output)
	}
	dest := filepath.Join(repo, ".workbuddy", "skills", "one")
	if symlink.Target(dest) == "" {
		t.Fatal("workbuddy link missing")
	}
	exclude, err := os.ReadFile(filepath.Join(repo, ".git", "info", "exclude"))
	if err != nil || !bytes.Contains(exclude, []byte(".workbuddy/skills/one")) || !bytes.Contains(exclude, []byte(".agents/skills/one")) {
		t.Fatal(err, string(exclude))
	}
}

func TestSyncGlobalTargetClaudeLinksHome(t *testing.T) {
	root, home, library, repo := setupDeclaredRepo(t)
	if code, output := runCLI(t, library, "add", "--global", "demo"); code != 0 {
		t.Fatal(output)
	}
	if code, output := runCLI(t, library, "sync", "--global", "--target", "claude"); code != 0 {
		t.Fatal(output)
	}
	user := filepath.Dir(home)
	if symlink.Target(filepath.Join(user, ".claude", "skills", "one")) == "" {
		t.Fatal("claude global link missing")
	}
	if _, err := os.Stat(filepath.Join(repo, ".git", "info", "exclude")); err == nil {
		exclude, _ := os.ReadFile(filepath.Join(repo, ".git", "info", "exclude"))
		if bytes.Contains(exclude, []byte(".claude/skills/")) {
			t.Fatal("global sync should not write repo exclude", string(exclude))
		}
	}
	_ = root
}

func TestSyncTargetCursorDoesNotCreateCursorSkills(t *testing.T) {
	_, _, library, repo := setupDeclaredRepo(t)
	if code, output := runCLI(t, library, "sync", "--root", repo, "--target", "cursor"); code != 0 {
		t.Fatal(output)
	}
	if symlink.Target(filepath.Join(repo, ".agents", "skills", "one")) == "" {
		t.Fatal("default link missing")
	}
	if _, err := os.Stat(filepath.Join(repo, ".cursor", "skills")); !os.IsNotExist(err) {
		t.Fatal("cursor special path should not be created", err)
	}
}

func TestSyncTargetURLLinksCustomDir(t *testing.T) {
	root, _, library, repo := setupDeclaredRepo(t)
	custom := filepath.Join(root, "custom-skills")
	if code, output := runCLI(t, library, "sync", "--root", repo, "--target-url", custom); code != 0 {
		t.Fatal(output)
	}
	if symlink.Target(filepath.Join(custom, "one")) == "" {
		t.Fatal("custom link missing")
	}
}

func TestSyncUnknownTargetContinues(t *testing.T) {
	_, _, library, repo := setupDeclaredRepo(t)
	code, output := runCLI(t, library, "sync", "--root", repo, "--target", "no-such-host", "--target", "workbuddy")
	if code != 0 || !bytes.Contains([]byte(output), []byte("未知宿主软件: no-such-host")) {
		t.Fatal(code, output)
	}
	if symlink.Target(filepath.Join(repo, ".agents", "skills", "one")) == "" {
		t.Fatal("default link missing")
	}
	if symlink.Target(filepath.Join(repo, ".workbuddy", "skills", "one")) == "" {
		t.Fatal("workbuddy link missing")
	}
}

func TestSyncWithoutTargetKeepsHostLinksAndExclude(t *testing.T) {
	_, _, library, repo := setupDeclaredRepo(t)
	if code, output := runCLI(t, library, "sync", "--root", repo, "--target", "workbuddy"); code != 0 {
		t.Fatal(output)
	}
	if code, output := runCLI(t, library, "sync", "--root", repo); code != 0 {
		t.Fatal(output)
	}
	if symlink.Target(filepath.Join(repo, ".workbuddy", "skills", "one")) == "" {
		t.Fatal("host link should remain")
	}
	exclude, err := os.ReadFile(filepath.Join(repo, ".git", "info", "exclude"))
	if err != nil || !bytes.Contains(exclude, []byte(".workbuddy/skills/one")) {
		t.Fatal(err, string(exclude))
	}
}

func TestSyncTargetRemovesDroppedSkill(t *testing.T) {
	_, _, library, repo := setupDeclaredRepo(t)
	if code, output := runCLI(t, library, "sync", "--root", repo, "--target", "workbuddy"); code != 0 {
		t.Fatal(output)
	}
	if code, output := runCLI(t, library, "remove", "--root", repo, "demo"); code != 0 {
		t.Fatal(output)
	}
	if code, output := runCLI(t, library, "add", "--root", repo, "demo:one"); code != 0 {
		t.Fatal(output)
	}
	if code, output := runCLI(t, library, "sync", "--root", repo, "--target", "workbuddy"); code != 0 {
		t.Fatal(output)
	}
	if symlink.Target(filepath.Join(repo, ".workbuddy", "skills", "one")) == "" {
		t.Fatal("kept skill missing")
	}
	if symlink.Target(filepath.Join(repo, ".workbuddy", "skills", "two")) != "" {
		t.Fatal("dropped skill should be removed")
	}
}

func TestSyncTargetSkipsRealDirectory(t *testing.T) {
	_, _, library, repo := setupDeclaredRepo(t)
	realDir := filepath.Join(repo, ".workbuddy", "skills", "one")
	writeSkill(t, realDir)
	code, output := runCLI(t, library, "sync", "--root", repo, "--target", "workbuddy")
	if code == 0 || !bytes.Contains([]byte(output), []byte("真实目录")) {
		t.Fatal(code, output)
	}
	if symlink.Target(realDir) != "" {
		t.Fatal("real directory should stay")
	}
}

func TestStatusTargetWorkbuddyReportsMissingThenAligned(t *testing.T) {
	_, _, library, repo := setupDeclaredRepo(t)
	if code, output := runCLI(t, library, "sync", "--root", repo); code != 0 {
		t.Fatal(output)
	}
	code, output := runCLI(t, library, "status", "--root", repo, "--target", "workbuddy")
	if !bytes.Contains([]byte(output), []byte("缺少")) {
		t.Fatal(code, output)
	}
	if code, output := runCLI(t, library, "sync", "--root", repo, "--target", "workbuddy"); code != 0 {
		t.Fatal(output)
	}
	code, output = runCLI(t, library, "status", "--root", repo, "--target", "workbuddy")
	if code != 0 || !bytes.Contains([]byte(output), []byte("已与配置一致")) {
		t.Fatal(code, output)
	}
}

func TestSyncTargetCreatesMissingDir(t *testing.T) {
	_, _, library, repo := setupDeclaredRepo(t)
	dir := filepath.Join(repo, ".claude", "skills")
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if code, output := runCLI(t, library, "sync", "--root", repo, "--target", "claude"); code != 0 {
		t.Fatal(output)
	}
	if symlink.Target(filepath.Join(dir, "one")) == "" {
		t.Fatal("claude link missing")
	}
}
