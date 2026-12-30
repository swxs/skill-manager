package tests

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func writeSelfSkill(t *testing.T, dir, version string, fail bool) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	skill := "---\nname: skill-manager\nversion: " + version + "\n---\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(skill), 0o644); err != nil {
		t.Fatal(err)
	}
	exit := "0"
	if fail {
		exit = "1"
	}
	unix := "#!/bin/sh\n" +
		"skill_root=$(CDPATH= cd -- \"$(dirname \"$0\")/..\" && pwd)\n" +
		"mkdir -p \"$skill_root/bin\"\n" +
		"version=$(awk 'NR==1 && $0==\"---\" {fm=1; next} fm && $0==\"---\" {exit} fm && $0 ~ /^version:/ {sub(/^version:[[:space:]]*/, \"\"); print; exit}' \"$skill_root/SKILL.md\")\n" +
		"printf '%s\\n' \"$version\" > \"$skill_root/bin/version\"\n" +
		"printf 'runtime\\n' > \"$skill_root/bin/skill-manager\"\n" +
		"printf 'ok\\n' > \"$skill_root/bin/launched\"\n" +
		"exit " + exit + "\n"
	windows := "$ErrorActionPreference = 'Stop'\n" +
		"$skillRoot = Split-Path -Parent $PSScriptRoot\n" +
		"$bin = Join-Path $skillRoot 'bin'\n" +
		"New-Item -ItemType Directory -Force -Path $bin | Out-Null\n" +
		"$version = ''\n" +
		"$inFront = $false\n" +
		"foreach ($line in Get-Content -LiteralPath (Join-Path $skillRoot 'SKILL.md')) {\n" +
		"  if (-not $inFront) { if ($line -eq '---') { $inFront = $true }; continue }\n" +
		"  if ($line -eq '---') { break }\n" +
		"  if ($line -match '^version:\\s*(\\S+)\\s*$') { $version = $Matches[1]; break }\n" +
		"}\n" +
		"[System.IO.File]::WriteAllText((Join-Path $bin 'version'), \"$version`n\")\n" +
		"[System.IO.File]::WriteAllText((Join-Path $bin 'skill-manager.exe'), \"runtime`n\")\n" +
		"[System.IO.File]::WriteAllText((Join-Path $bin 'launched'), \"ok`n\")\n" +
		"exit " + exit + "\n"
	if err := os.WriteFile(filepath.Join(dir, "scripts", "skill-manager"), []byte(unix), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "scripts", "skill-manager.ps1"), []byte(windows), 0o644); err != nil {
		t.Fatal(err)
	}
}

func selfSkillDir(library string) string {
	return filepath.Join(library, "skill-manager", "skill-manager")
}

func runtimeName() string {
	if runtime.GOOS == "windows" {
		return "skill-manager.exe"
	}
	return "skill-manager"
}

func TestUpgradeSkillManagerRunsLauncher(t *testing.T) {
	root, _, library := withHome(t)
	upstream := filepath.Join(root, "upstream")
	skill := filepath.Join(upstream, "skills", "skill-manager")
	writeSelfSkill(t, skill, "v0.6.1", false)
	initGitRepo(t, upstream)
	prefix := "https://github.com/swxs/skill-manager"
	pointGitHubAt(t, upstream, prefix)
	if code, output := runCLI(t, library, "install", prefix); code != 0 {
		t.Fatal(output)
	}
	dest := selfSkillDir(library)
	if err := os.MkdirAll(filepath.Join(dest, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "bin", runtimeName()), []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "bin", "version"), []byte("v0.6.1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeSelfSkill(t, skill, "v0.6.2", false)
	git(t, upstream, "add", ".")
	git(t, upstream, "commit", "-m", "v0.6.2")
	code, out, errOut := runCLIStreams(t, library, "upgrade", "skill-manager")
	if code != 0 {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
	got, err := os.ReadFile(filepath.Join(dest, "bin", "version"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "v0.6.2\n" {
		t.Fatalf("version %q", got)
	}
	if _, err := os.Stat(filepath.Join(dest, "bin", runtimeName())); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dest, "bin", "launched")); err != nil {
		t.Fatal(err)
	}
}

func TestUpgradeSkillManagerUnchangedStillRunsLauncher(t *testing.T) {
	root, _, library := withHome(t)
	upstream := filepath.Join(root, "upstream")
	writeSelfSkill(t, filepath.Join(upstream, "skills", "skill-manager"), "v0.6.2", false)
	initGitRepo(t, upstream)
	prefix := "https://github.com/swxs/skill-manager"
	pointGitHubAt(t, upstream, prefix)
	if code, output := runCLI(t, library, "install", prefix); code != 0 {
		t.Fatal(output)
	}
	dest := selfSkillDir(library)
	if err := os.RemoveAll(filepath.Join(dest, "bin")); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLIStreams(t, library, "upgrade", "skill-manager")
	if code != 0 {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
	got, err := os.ReadFile(filepath.Join(dest, "bin", "version"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "v0.6.2\n" {
		t.Fatalf("version %q", got)
	}
}

func TestUpgradeSkillManagerLauncherFailure(t *testing.T) {
	root, _, library := withHome(t)
	upstream := filepath.Join(root, "upstream")
	skill := filepath.Join(upstream, "skills", "skill-manager")
	writeSelfSkill(t, skill, "v0.6.1", false)
	initGitRepo(t, upstream)
	prefix := "https://github.com/swxs/skill-manager"
	pointGitHubAt(t, upstream, prefix)
	if code, output := runCLI(t, library, "install", prefix); code != 0 {
		t.Fatal(output)
	}
	writeSelfSkill(t, skill, "v0.6.2", true)
	git(t, upstream, "add", ".")
	git(t, upstream, "commit", "-m", "fail")
	code, _, errOut := runCLIStreams(t, library, "upgrade", "skill-manager")
	if code == 0 || errOut == "" {
		t.Fatalf("code %d err %q", code, errOut)
	}
}

func TestUpgradeOtherPackSkipsSelfLauncher(t *testing.T) {
	root, _, library := withHome(t)
	upstream := filepath.Join(root, "upstream")
	writeSkill(t, filepath.Join(upstream, "skills", "archify"))
	initGitRepo(t, upstream)
	prefix := "https://github.com/tt-a1i/archify"
	pointGitHubAt(t, upstream, prefix)
	if code, output := runCLI(t, library, "install", prefix); code != 0 {
		t.Fatal(output)
	}
	writeSkill(t, filepath.Join(upstream, "skills", "extra"))
	git(t, upstream, "add", ".")
	git(t, upstream, "commit", "-m", "extra")
	code, out, errOut := runCLIStreams(t, library, "upgrade", "archify")
	if code != 0 || errOut != "" {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
}
