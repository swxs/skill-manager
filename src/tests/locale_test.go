package tests

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/swxs/skill-manager/internal/symlink"
)

func TestLocalInstallRecordsLockWithoutCopy(t *testing.T) {
	root, _, library := withHome(t)
	source := filepath.Join(root, "obsidian", ".agents", "skills")
	writeSkill(t, filepath.Join(source, "query-vault"))
	if code, output := runCLI(t, library, "install", source); code != 0 {
		t.Fatal(output)
	}
	if _, err := os.Stat(filepath.Join(library, "obsidian")); !os.IsNotExist(err) {
		t.Fatal("copied", err)
	}
	if _, err := os.Stat(filepath.Join(source, "query-vault", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	pack := declaredPack(t, readLockMap(t, library), "obsidian")
	if pack["kind"] != "locale" {
		t.Fatal(pack)
	}
	urls, _ := pack["url"].([]any)
	if len(urls) != 1 || urls[0].(map[string]any)["kind"] != "pack" {
		t.Fatal(pack)
	}
	skills, _ := pack["skills"].(map[string]any)
	if lockSkillURL(t, skills, "query-vault") == "" {
		t.Fatal(pack)
	}
}

func TestLocalPackageNameFromAgentsSkills(t *testing.T) {
	root, _, library := withHome(t)
	source := filepath.Join(root, "obsidian", ".agents", "skills")
	writeSkill(t, filepath.Join(source, "query-vault"))
	code, output := runCLI(t, library, "package-name", source)
	if code != 0 || output != "obsidian\n" {
		t.Fatalf("code %d out %q", code, output)
	}
}

func TestInstallMigrateMovesSkillsAndRewritesLock(t *testing.T) {
	root, _, library := withHome(t)
	source := filepath.Join(root, "sources", "demo")
	writeSkill(t, filepath.Join(source, "one"))
	if code, output := runCLI(t, library, "install", "--migrate", source); code != 0 {
		t.Fatal(output)
	}
	if _, err := os.Stat(filepath.Join(library, "demo", "one", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(source, "one")); !os.IsNotExist(err) {
		t.Fatal("source skill still there", err)
	}
	pack := declaredPack(t, readLockMap(t, library), "demo")
	skills, _ := pack["skills"].(map[string]any)
	url := lockSkillURL(t, skills, "one")
	if !bytes.Contains([]byte(url), []byte("library")) {
		t.Fatal(url)
	}
}

func TestMigrateAgentsSkillsKeepsLinksAndFolder(t *testing.T) {
	root, home, library := withHome(t)
	_ = home
	repo := filepath.Join(root, "obsidian")
	skills := filepath.Join(repo, ".agents", "skills")
	writeSkill(t, filepath.Join(skills, "query-vault"))
	writeSkill(t, filepath.Join(library, "mattpocock", "tdd"))
	if err := os.MkdirAll(skills, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := symlink.Create(filepath.Join(skills, "tdd"), filepath.Join(library, "mattpocock", "tdd")); err != nil {
		t.Fatal(err)
	}
	if code, output := runCLI(t, library, "install", "--migrate", "--package", "obsidian", skills); code != 0 {
		t.Fatal(output)
	}
	if _, err := os.Stat(skills); err != nil {
		t.Fatal(err)
	}
	if symlink.Target(filepath.Join(skills, "tdd")) == "" {
		t.Fatal("junction removed")
	}
	if _, err := os.Stat(filepath.Join(skills, "query-vault")); !os.IsNotExist(err) {
		t.Fatal("real skill still at source")
	}
	if _, err := os.Stat(filepath.Join(library, "obsidian", "query-vault", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateFailureLeavesSource(t *testing.T) {
	root, _, library := withHome(t)
	source := filepath.Join(root, "sources", "demo")
	writeSkill(t, filepath.Join(source, "one"))
	writeSkill(t, filepath.Join(source, "two"))
	if err := os.MkdirAll(filepath.Join(library, "demo", "two"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(library, "demo", "two", "SKILL.md"), []byte("kept\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, output := runCLI(t, library, "install", "--migrate", source)
	if code == 0 {
		t.Fatal(output)
	}
	if _, err := os.Stat(filepath.Join(source, "one", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(source, "two", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
}

func TestInstallSkipsLinksInPack(t *testing.T) {
	root, _, library := withHome(t)
	source := filepath.Join(root, "obsidian", ".agents", "skills")
	writeSkill(t, filepath.Join(source, "query-vault"))
	writeSkill(t, filepath.Join(library, "other", "linked"))
	if _, err := symlink.Create(filepath.Join(source, "linked"), filepath.Join(library, "other", "linked")); err != nil {
		t.Fatal(err)
	}
	code, output := runCLI(t, library, "install", "--package", "obsidian", source)
	if code != 0 || !bytes.Contains([]byte(output), []byte("跳过联接 linked")) {
		t.Fatal(code, output)
	}
	pack := declaredPack(t, readLockMap(t, library), "obsidian")
	skills, _ := pack["skills"].(map[string]any)
	if _, ok := skills["linked"]; ok {
		t.Fatal(skills)
	}
	if _, ok := skills["query-vault"]; !ok {
		t.Fatal(skills)
	}
}

func TestLocaleSyncLinksSourceAndSkipsExclude(t *testing.T) {
	root, _, library := withHome(t)
	repo := filepath.Join(root, "obsidian")
	source := filepath.Join(repo, ".agents", "skills")
	writeSkill(t, filepath.Join(source, "query-vault"))
	writeSkill(t, filepath.Join(library, "remote", "alpha"))
	if err := os.MkdirAll(filepath.Join(repo, ".agents"), 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, repo, "init", "-q")
	if code, output := runCLI(t, library, "install", source); code != 0 {
		t.Fatal(output)
	}
	if code, output := runCLI(t, library, "add", "--root", repo, "obsidian", "remote"); code != 0 {
		t.Fatal(output)
	}
	if code, output := runCLI(t, library, "sync", "--root", repo); code != 0 {
		t.Fatal(output)
	}
	if symlink.Target(filepath.Join(source, "query-vault")) != "" {
		t.Fatal("local skill should stay a real directory")
	}
	if symlink.Target(filepath.Join(source, "alpha")) == "" {
		t.Fatal("remote link missing")
	}
	exclude, err := os.ReadFile(filepath.Join(repo, ".git", "info", "exclude"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(exclude, []byte(".agents/skills/query-vault")) {
		t.Fatal(string(exclude))
	}
	if !bytes.Contains(exclude, []byte(".agents/skills/alpha")) {
		t.Fatal(string(exclude))
	}
	if code, output := runCLI(t, library, "list"); code != 0 || !bytes.Contains([]byte(output), []byte("obsidian")) {
		t.Fatal(code, output)
	}
}

func TestSyncTargetKeepsLocaleOutOfExclude(t *testing.T) {
	root, _, library := withHome(t)
	repo := filepath.Join(root, "obsidian")
	source := filepath.Join(repo, ".agents", "skills")
	writeSkill(t, filepath.Join(source, "query-vault"))
	git(t, repo, "init", "-q")
	if code, output := runCLI(t, library, "install", source); code != 0 {
		t.Fatal(output)
	}
	if code, output := runCLI(t, library, "add", "--root", repo, "obsidian"); code != 0 {
		t.Fatal(output)
	}
	if code, output := runCLI(t, library, "sync", "--root", repo, "--target", "workbuddy"); code != 0 {
		t.Fatal(output)
	}
	if symlink.Target(filepath.Join(repo, ".workbuddy", "skills", "query-vault")) == "" {
		t.Fatal("workbuddy link missing")
	}
	exclude, err := os.ReadFile(filepath.Join(repo, ".git", "info", "exclude"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(exclude, []byte(".agents/skills/query-vault")) {
		t.Fatal(string(exclude))
	}
}

func TestMigrateThenSyncLinksLibrary(t *testing.T) {
	root, _, library := withHome(t)
	repo := filepath.Join(root, "repo")
	source := filepath.Join(root, "sources", "demo")
	writeSkill(t, filepath.Join(source, "one"))
	if err := os.MkdirAll(filepath.Join(repo, ".agents"), 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, repo, "init", "-q")
	if code, output := runCLI(t, library, "install", "--migrate", source); code != 0 {
		t.Fatal(output)
	}
	if code, output := runCLI(t, library, "add", "--root", repo, "demo"); code != 0 {
		t.Fatal(output)
	}
	if code, output := runCLI(t, library, "sync", "--root", repo); code != 0 {
		t.Fatal(output)
	}
	target := symlink.Target(filepath.Join(repo, ".agents", "skills", "one"))
	if target == "" || !bytes.Contains([]byte(target), []byte("library")) {
		t.Fatal(target)
	}
}

func TestUpgradeAddsLocalePackSkills(t *testing.T) {
	root, _, library := withHome(t)
	source := filepath.Join(root, "sources", "demo")
	writeSkill(t, filepath.Join(source, "one"))
	if code, output := runCLI(t, library, "install", source); code != 0 {
		t.Fatal(output)
	}
	writeSkill(t, filepath.Join(source, "two"))
	code, out, errOut := runCLIStreams(t, library, "upgrade", "demo:one")
	if code != 0 || errOut != "" {
		t.Fatal(code, out, errOut)
	}
	pack := declaredPack(t, readLockMap(t, library), "demo")
	skills, _ := pack["skills"].(map[string]any)
	if _, ok := skills["two"]; ok {
		t.Fatal(skills)
	}
	if code, output := runCLI(t, library, "install", source, "--package", "demo"); code != 0 {
		t.Fatal(output)
	}
	pack = declaredPack(t, readLockMap(t, library), "demo")
	skills, _ = pack["skills"].(map[string]any)
	if _, ok := skills["two"]; !ok {
		t.Fatal(skills)
	}
	writeSkill(t, filepath.Join(source, "three"))
	code, out, errOut = runCLIStreams(t, library, "upgrade", "demo")
	if code != 0 || errOut != "" || !bytes.Contains([]byte(out), []byte("已安装 demo:three")) {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(library, "demo")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(source, "three", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
}

func TestUpgradeMissingLocaleSourceFails(t *testing.T) {
	root, _, library := withHome(t)
	source := filepath.Join(root, "sources", "demo")
	writeSkill(t, filepath.Join(source, "one"))
	if code, output := runCLI(t, library, "install", source); code != 0 {
		t.Fatal(output)
	}
	if err := os.RemoveAll(source); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := runCLIStreams(t, library, "upgrade", "demo")
	if code == 0 || errOut == "" {
		t.Fatal(code, errOut)
	}
	pack := declaredPack(t, readLockMap(t, library), "demo")
	skills, _ := pack["skills"].(map[string]any)
	if _, ok := skills["one"]; !ok {
		t.Fatal(pack)
	}
}

func TestUpgradeMigratedRefreshesLibrary(t *testing.T) {
	root, _, library := withHome(t)
	source := filepath.Join(root, "sources", "demo")
	writeSkill(t, filepath.Join(source, "one"))
	if code, output := runCLI(t, library, "install", "--migrate", source); code != 0 {
		t.Fatal(output)
	}
	writeSkill(t, filepath.Join(library, "demo", "two"))
	if code, output := runCLI(t, library, "upgrade", "demo"); code != 0 {
		t.Fatal(output)
	}
	pack := declaredPack(t, readLockMap(t, library), "demo")
	skills, _ := pack["skills"].(map[string]any)
	if _, ok := skills["two"]; !ok {
		t.Fatal(skills)
	}
}

func TestGitInstallRejectsMigrate(t *testing.T) {
	_, _, library := withHome(t)
	code, _, errOut := runCLIStreams(t, library, "install", "--migrate", "https://github.com/acme/widgets")
	if code != 2 || errOut != "Git 地址不接受 --migrate\n" {
		t.Fatalf("code %d err %q", code, errOut)
	}
}

func TestLockKeepsUnmigratedLocalePack(t *testing.T) {
	root, _, library := withHome(t)
	source := filepath.Join(root, "sources", "demo")
	writeSkill(t, filepath.Join(source, "one"))
	if code, output := runCLI(t, library, "install", source); code != 0 {
		t.Fatal(output)
	}
	if code, output := runCLI(t, library, "lock"); code != 0 {
		t.Fatal(output)
	}
	pack := declaredPack(t, readLockMap(t, library), "demo")
	if pack["kind"] != "locale" {
		t.Fatal(pack)
	}
}

func TestInitMigratesRealSkillAndRelinks(t *testing.T) {
	_, home, library := withHome(t)
	skills := filepath.Join(home, "skills")
	writeSkill(t, filepath.Join(skills, "extra"))
	if code, output := runCLI(t, library, "init"); code != 0 {
		t.Fatal(output)
	}
	if symlink.Target(filepath.Join(skills, "extra")) == "" {
		t.Fatal("extra should be a link")
	}
	if _, err := os.Stat(filepath.Join(library, "extra", "extra", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	pack := declaredPack(t, readLockMap(t, library), "extra")
	skillsLock, _ := pack["skills"].(map[string]any)
	url := lockSkillURL(t, skillsLock, "extra")
	if !bytes.Contains([]byte(url), []byte("library")) {
		t.Fatal(url)
	}
}
