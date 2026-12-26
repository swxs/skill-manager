# 宿主软件技能路径调研

调研日期：2026-12-26。问题：第一版名单里每个宿主软件实际读取技能的路径，以及它是否已经读取工作区 `.agents/skills` 或全局 `~/.agents/skills`。

方法：以官方文档、第一方仓库和产品源码为准。本机目录只作旁证，不单独当作官方加载路径。未写明的路径、符号链接或 Windows 目录联接，一律标为未文档化，不补猜。

Windows 上 `~` 指 `%USERPROFILE%`。下文「用户级」对应 `sync --global`，「项目级」对应工作区 `sync`。

## 总表

| 宿主软件 | 用户级技能目录 | 项目级技能目录 | 已读工作区 `.agents/skills` | 已读全局 `~/.agents/skills` | 符号链接 / 目录联接 |
| --- | --- | --- | --- | --- | --- |
| WorkBuddy 桌面端 | `~/.workbuddy/skills` | `{workspace}/.workbuddy/skills` | 未发现技能发现扫描 | 未发现技能发现扫描 | 源码跟随符号链接；目录联接未写明 |
| Cursor | `~/.cursor/skills`，同时读 `~/.agents/skills` | `.cursor/skills`，同时读 `.agents/skills` | 是 | 是 | 公开文档现跳到 Grok Build；本机 Cursor 源码未单独写明联接 |
| GitHub Copilot | `~/.copilot/skills`，同时读 `~/.agents/skills` | `.github/skills`，同时读 `.agents/skills`、`.claude/skills` | 是 | 是 | CLI 更新记录写明加载符号链接目录；目录联接未写明 |
| Grok Build | Agents Window：`~/.agents/skills`、`~/.cursor/skills`；TUI：`~/.grok/skills`、`~/.agents/skills` | Agents Window：`.agents/skills`、`.cursor/skills`；TUI：`.grok/skills` 以及源码中的 `.agents/skills` | 是 | 是 | 文档写明技能文件可为符号链接；目录联接未写明 |
| DSH | `~/.dsh/skills`，同时读 `~/.agents/skills` | `<projectRoot>/.dsh/skills`，同时读 `<projectRoot>/.agents/skills` | 是 | 是 | 源码跟随符号链接；目录联接未写明 |
| Claude Code | `~/.claude/skills` | `.claude/skills` | 官方文档未列 | 官方文档未列 | 文档写明技能文件夹可以是符号链接；目录联接未写明 |
| Codex | `~/.agents/skills`；兼容读取 `~/.codex/skills` | `.agents/skills`；兼容读取 `.codex/skills` | 是 | 是 | 官方文档写明跟随符号链接；目录联接未写明 |
| Gemini CLI | `~/.gemini/skills`，别名 `~/.agents/skills` | `.gemini/skills`，别名 `.agents/skills` | 是 | 是 | 加载器用会跟随链接的 `stat`/`glob`；目录联接未写进正式文档 |

已经读取 `.agents/skills` 的：Cursor、GitHub Copilot、Grok Build、DSH、Codex、Gemini CLI。  
需要特殊路径的：WorkBuddy（`.workbuddy/skills`）、Claude Code（`.claude/skills`）。  
Grok 消费端 Bot 不是文件系统技能目录，见下文。

---

## WorkBuddy

本机安装的是 WorkBuddy 桌面端 5.13.2，路径 `D:\Tencent\WorkBuddy\versions\5.13.2`。同站点还有一套「WorkBuddy Code CLI」文档，路径不同，分开写。

### 桌面端

用户级：`~/.workbuddy/skills`。  
项目级：`{workspace}/.workbuddy/skills`。

依据：

1. 官方 Skills 页只写「用户配置目录」和「工作目录下的项目技能目录」，没有写出文件夹名。[WorkBuddy Skills](https://www.workbuddy.ai/docs/workbuddy/From-Beginner-to-Expert-Guide/Function-Description/Skills)
2. 安装包 `cli/product.json` 写明 `"dataFolderName": ".workbuddy"`。`D:\Tencent\WorkBuddy\versions\5.13.2\resources\app.asar.unpacked\cli\product.json`
3. 第一方提示词片段写明：用户级 `~/{{ dataFolderName }}/skills/`，项目级 `{workspace}/{{ dataFolderName }}/skills/`。`D:\Tencent\WorkBuddy\versions\5.13.2\resources\app.asar.unpacked\resources\plugins\workbuddy-builtin\prompt-common\fragments\agent-skills.md`
4. 安装包内扫描逻辑用 `WORKBUDDY_DATA_FOLDER_NAME` 或默认 `.workbuddy` 拼出项目技能目录；用户技能目录是数据目录下的 `skills`。`D:\Tencent\WorkBuddy\versions\5.13.2\resources\app.asar`

是否已读 `.agents/skills`：

- 官方桌面 Skills 页没有提到 `.agents/skills`。
- 第一方提示词只列 `dataFolderName` 下的两级目录。
- 安装包里出现 `~/.agents/skills/` 的位置是沙箱可读路径白名单，以及 Windows 安装失败时的路径恢复，不是技能发现扫描。
- 因此：**不能认定桌面端已经把 `.agents/skills` 当作技能根目录。** 若以后要给 WorkBuddy 用现有默认链出，需要另做加载实测；本调研按「未兼容」记录。

符号链接：安装包 `scanSkillsDirectory` 在 `readdir(..., { withFileTypes: true })` 之后，若条目不是目录但是符号链接，会再 `stat`，目标是目录就继续扫。因此**跟随符号链接**。Windows 目录联接没有单独写明。Node 在 Windows 上有时把联接报成目录，这不是 WorkBuddy 文档承诺。

旁证：本机 `C:\Users\46656\.workbuddy\skills` 存在；守护进程日志监视该目录。这只说明本机安装用了这个目录，不能代替上面的产品配置。

### WorkBuddy Code CLI

官方企业文档写的是另一套路径：

- 用户级 `~/.codebuddy/skills/`
- 项目级 `.codebuddy/skills/`

出处：[Skills Features](https://www.workbuddy.ai/docs/enterprise/222639537529131008)、[Directory Structure of .codebuddy](https://www.workbuddy.ai/docs/enterprise/222639540633563136)。

本机没有 `C:\Users\46656\.codebuddy`。第一版名单写的是 WorkBuddy，桌面端路径以 `.workbuddy` 为准。Code CLI 若要单独支持，应另开条目，不要和桌面端混用。

---

## Cursor

用户级：`~/.cursor/skills`，并且读取 `~/.agents/skills`。  
项目级：`.cursor/skills`，并且读取 `.agents/skills`。  
兼容目录还包括 `.claude/skills`、`.codex/skills` 及其用户级对应路径。内置技能在 `~/.cursor/skills-cursor/`，不是用户技能安装位置。

依据：

1. 2026-12-26 访问 `https://cursor.com/docs/skills` 得到 **308**，跳到 `https://docs.grok.com/build/agents-window/skills`。当前公开技能文档已经按 Grok Build 发布，不能再把该 URL 当成独立的 Cursor 文档页。
2. 本机仍装着独立 Cursor：`D:\cursor\resources\app\package.json` 版本 `3.36.4`，`product.json` 的 `nameLong` 为 `Cursor`，`dataFolderName` 为 `.cursor`。
3. 该安装的 `extensions/cursor-agent-host/dist` 里，用户级技能根是 `homedir()` 下的 `.agents/skills` 与 `.cursor/skills`。
4. 同一安装把 `.cursor/skills`、`.agents/skills`、`.claude/skills`、`.codex/skills`、`.grok/skills` 当作技能路径标记。

是否已读 `.agents`：**是**，工作区和全局都读。默认 `sync` 链到 `.agents/skills` / `~/.agents/skills` 即可被本机这份 Cursor 看到。

符号链接：当前公开文档已跳到 Grok Build，见下一节。本机 Cursor 3.36.4 的技能发现代码没有单独写出「目录联接」承诺。不要把 Grok Build 文档里的符号链接句子直接算成这份 Cursor 安装的承诺。

旁证：本机有 `C:\Users\46656\.cursor`，但没有 `C:\Users\46656\.cursor\skills`。内置技能在 `C:\Users\46656\.cursor\skills-cursor`。

---

## GitHub Copilot

用户级：`~/.copilot/skills`，并且读取 `~/.agents/skills`。  
项目级：`.github/skills`，并且读取 `.agents/skills`、`.claude/skills`。

依据：

- [Agent skills](https://docs.github.com/en/copilot/concepts/customizations/agent-skills)：项目技能在 `.github/skills`、`.claude/skills` 或 `.agents/skills`；个人技能在 `~/.copilot/skills` 或 `~/.agents/skills`。并写明「支持位置取决于具体界面」。
- [Adding agent skills for GitHub Copilot](https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/add-skills) 与 [Adding agent skills for GitHub Copilot CLI](https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/add-skills) 列出同一组路径。
- [Copilot customization cheat sheet](https://docs.github.com/en/copilot/reference/customization-cheat-sheet) 再次列出这些路径。
- Copilot CLI 更新记录：[0.0.401 支持 `.agents/skills`](https://github.com/github/copilot-cli/blob/main/changelog.md)；[1.0.11 增加 `~/.agents/skills/`](https://github.com/github/copilot-cli/blob/main/changelog.md)。设置 `COPILOT_HOME` 或 `--config-dir` 后不再从 `~/.agents/skills` 加载。

界面差异：

- GitHub 文档把上述路径写成 Copilot 支持的位置，并提醒云端会话不一定能看到本机个人技能。
- [VS Code Agent Skills reference](https://code.visualstudio.com/docs/agents/reference/agent-skills-reference) 的表格写 Copilot 的「创建位置」是项目 `.github/skills/`、个人 `~/.copilot/skills/`，并注明这不是它识别的全部目录。同一页写已弃用的 Local harness 还会读 `.agents/skills` 与 `~/.agents/skills`。
- 因此：**GitHub 官方文档认定 Copilot 已兼容 `.agents`。** VS Code 创建向导的默认落点仍是 `.github/skills` / `~/.copilot/skills`。规格若只保证「Copilot 能读到」，链到 `.agents/skills` 符合 GitHub 文档；若只保证 VS Code 向导默认位置，才需要 `.github/skills`。

符号链接：Copilot CLI 更新记录写明 “Load skills from symlinked directories outside the configured root”，以及 “Skills with sibling symlinks keep their folder names”。[changelog.md](https://github.com/github/copilot-cli/blob/main/changelog.md)。GitHub Docs 技能页没有写 Windows 目录联接。

旁证：本机有 `C:\Users\46656\.copilot`，没有 `skills` 子目录。

---

## Grok / Grok Build

名单写的是「Grok / Grok Build」。二者不是同一套文件系统路径。

### Grok Build

Agents Window 与 Terminal UI 读的目录不同。两边都读的用户级目录只有 `~/.agents/skills/`。[Agent skills](https://docs.grok.com/build/agents-window/skills.md)

| 界面 | 项目级 | 用户级 |
| --- | --- | --- |
| Agents Window | `.agents/skills/`、`.cursor/skills/` | `~/.agents/skills/`、`~/.cursor/skills/` |
| Terminal UI | `./.grok/skills/`，并向上走到仓库根；另有插件与 `[skills] paths` | `~/.grok/skills/`、`~/.agents/skills/` |

出处：

- Agents Window：[https://docs.grok.com/build/agents-window/skills.md](https://docs.grok.com/build/agents-window/skills.md)。兼容读取 `.claude/skills/`、`.codex/skills/`、`~/.claude/skills/`、`~/.codex/skills/`。
- TUI 公开页：[https://docs.grok.com/build/features/skills-plugins-marketplaces.md](https://docs.grok.com/build/features/skills-plugins-marketplaces.md)。该页列出 `.grok/skills`、`~/.grok/skills`、插件、`[skills] paths`，以及用户级 `~/.agents/skills/`。
- 第一方用户指南与源码比 TUI 公开页更完整：每个层级还会扫 `.agents/skills/`，并在 cwd 与仓库根之间向上走。[08-skills.md](https://github.com/xai-org/grok-build/blob/main/crates/codegen/xai-grok-pager/docs/user-guide/08-skills.md)；[`discovery.rs`](https://github.com/xai-org/grok-build/blob/main/crates/codegen/xai-grok-tools/src/implementations/skills/discovery.rs) 写明 `.grok` 与 `.agents` 始终扫描。

是否已读 `.agents`：**是**。Agents Window 的项目级和用户级都读；TUI 的用户级读 `~/.agents/skills`，项目级以用户指南和源码为准也读 `.agents/skills`。

符号链接：[Grok Build SDK changelog](https://docs.grok.com/build/agents-window/sdk/changelog) 写明：作为符号链接的 skill，仅当目标文件名是 `.md`、`.mdc`、`.markdown` 或 `.cursorrules` 时加载。源码用 `Path::is_dir()` / `is_file()`，并在去重时 `canonicalize`，这会跟随符号链接。Windows 目录联接没有写明。插件目录 `.cursor/plugins/local` 的符号链接限制是另一件事，不适用于技能目录。

旁证：本机有 `C:\Users\46656\.grok`，没有 `C:\Users\46656\.grok\skills`。

### Grok Bot

[Grok Bot 技能文档](https://docs.grok.com/grok-bot/skills-routines-and-automations.md) 把技能写成 Bot 之间共享的说明库，通过对话保存、在 Connect apps 里启用。该页没有给出 `~/.grok/skills`、`.agents/skills` 或其它本机技能目录。  
**Grok Bot 没有可链出的本机技能路径。** 名单里的「Grok / Grok Build」应按 Grok Build 的文件系统路径处理。

---

## DSH

用户级：`$DSH_HOME/skills`，默认 `~/.dsh/skills`；同时读 `$DSH_AGENTS_HOME/skills`，默认 `~/.agents/skills`。  
项目级：最近含 `.git` 的祖先目录下的 `.dsh/skills` 与 `.agents/skills`；没有 `.git` 时用当前工作目录。

依据：

- 第一方包文档 [`@deepseek-ai/dsh-skill-filesystem` README](https://raw.githubusercontent.com/deepseek-ai/deepseek-harness/master/packages/skill/skill-filesystem/README.md)
- 子系统文档 [docs/subsystems/skills.md](https://github.com/deepseek-ai/deepseek-harness/blob/master/docs/subsystems/skills.md)
- 本机安装 `C:\Users\46656\.dsh\installs\dsh\0.2.2-rc.1\node_modules\@deepseek-ai\dsh-skill-filesystem\`，与上述根目录表一致。

优先级（rank 越小越优先）：项目 `.dsh/skills` 100，项目 `.agents/skills` 200，自定义 300，用户 `~/.dsh/skills` 400，用户 `~/.agents/skills` 500。

是否已读 `.agents`：**是**，工作区和全局都读。

符号链接：包文档写明目录符号链接和文件符号链接可以按普通文件打开。本机 `lib/index.js` 的 `nodeEntryKind` 对 `isSymbolicLink()` 再 `stat`，目标是目录或文件就纳入。`watchFollowSymlinks` 默认 `true`。Windows 目录联接没有写明。

旁证：本机有 `C:\Users\46656\.dsh`，没有 `skills` 子目录。

---

## Claude Code

用户级：`~/.claude/skills/<skill-name>/SKILL.md`。  
项目级：`.claude/skills/<skill-name>/SKILL.md`。还会从启动目录向上扫到仓库根，以及 `--add-dir` 目录里的 `.claude/skills/`。

依据：[Extend Claude with skills](https://code.claude.com/docs/en/skills)、[Explore the .claude directory](https://code.claude.com/docs/en/claude-directory)、[Agent SDK skills](https://code.claude.com/docs/en/agent-sdk/skills)。

是否已读 `.agents`：**官方技能文档没有列出** `.agents/skills` 或 `~/.agents/skills`。第一方仓库里仍有未关闭的功能请求，要求补上这两处，例如 [anthropics/claude-code#31005](https://github.com/anthropics/claude-code/issues/31005)。在官方文档改口之前，按**未兼容**记录。

符号链接：官方技能文档写明，企业、个人、项目位置里的 `<skill-name>` 可以是指向别处目录的符号链接，Claude Code 从目标读取 `SKILL.md`。[Extend Claude with skills](https://code.claude.com/docs/en/skills)。Windows 目录联接没有在技能文档里写明。插件市场文档里的 `mklink /D` 针对的是插件内共享文件，不是技能发现承诺。

---

## Codex

用户级：`$HOME/.agents/skills`。  
项目级：从当前工作目录向上直到仓库根，每一层的 `.agents/skills`。

依据：

- 官方文档 [Build skills](https://learn.chatgpt.com/docs/build-skills)（`https://developers.openai.com/codex/skills` 现指向同一页）：`USER` 为 `$HOME/.agents/skills`，`REPO` 为 `$CWD/.agents/skills` 及其祖先，直到 `$REPO_ROOT/.agents/skills`。并写明 **Codex supports symlinked skill folders and follows the symlink target**。
- 第一方源码 [`host_roots.rs`](https://github.com/openai/codex/blob/main/codex-rs/ext/skills/src/host_roots.rs)：用户层加入 `$HOME/.agents/skills`；仓库层收集 cwd 到项目根之间的 `.agents/skills`。同一文件仍把 `$CODEX_HOME/skills`（通常即 `~/.codex/skills`）标为弃用但保留的用户目录。项目配置层还会加入 `.codex/skills`。
- [`discovery.rs`](https://github.com/openai/codex/blob/main/codex-rs/ext/skills/src/loader/discovery.rs)：Host 布局下 `follow_directory_symlinks` 为真。

是否已读 `.agents`：**是**，这是当前文档给出的主路径。

符号链接：官方文档和源码都写明跟随。Windows 目录联接没有写明。

管理员目录 `/etc/codex/skills` 与系统内置技能不在本次 `sync` 范围内。

---

## Gemini CLI

用户级：`~/.gemini/skills/`，别名 `~/.agents/skills/`。  
项目级：`.gemini/skills/`，别名 `.agents/skills/`。工作区技能只在文件夹被信任后加载。

依据：

- [Agent Skills](https://geminicli.com/docs/cli/skills/)
- [Managing Agent Skills](https://geminicli.com/docs/cli/using-agent-skills/)
- 第一方仓库 [docs/cli/skills.md](https://github.com/google-gemini/gemini-cli/blob/main/docs/cli/skills.md)
- 源码 [`skillManager.ts`](https://github.com/google-gemini/gemini-cli/blob/main/packages/core/src/skills/skillManager.ts) 依次加载用户 `.gemini/skills`、用户 `.agents/skills`、工作区 `.gemini/skills`、工作区 `.agents/skills`
- [`storage.ts`](https://github.com/google-gemini/gemini-cli/blob/main/packages/core/src/config/storage.ts) 把上述路径写成 `getUserSkillsDir`、`getUserAgentSkillsDir`、`getProjectSkillsDir`、`getProjectAgentSkillsDir`

同一层里，`.agents/skills` 优先于 `.gemini/skills`。文档原文如此。

是否已读 `.agents`：**是**。

符号链接：[`skillLoader.ts`](https://github.com/google-gemini/gemini-cli/blob/main/packages/core/src/skills/skillLoader.ts) 用 `fs.stat` 判断目录，再用 `glob` 找 `SKILL.md` 与 `*/SKILL.md`。`stat` 会跟随符号链接。第一方 issue [gemini-cli#30916](https://github.com/google-gemini/gemini-cli/issues/30916) 写明：加载器会跟随符号链接；Windows 上 `gemini skills link` 会放入 junction。正式技能文档没有单独写「目录联接」四个字。信任对话框是否列出链接技能，与加载器是否读取，是两件不同的事。

---

## 本机旁证（不能单独当官方路径）

| 路径 | 本机是否存在 | 用途 |
| --- | --- | --- |
| `C:\Users\46656\.workbuddy\skills` | 是 | 与 WorkBuddy 桌面端数据目录一致 |
| `C:\Users\46656\.cursor` | 是 | Cursor 用户目录存在；没有 `skills` 子目录 |
| `C:\Users\46656\.agents\skills` | 是 | 本仓库默认全局链出目标 |
| `C:\Users\46656\.grok` | 是 | 没有 `skills` 子目录 |
| `C:\Users\46656\.dsh` | 是 | 没有 `skills` 子目录 |
| `C:\Users\46656\.copilot` | 是 | 没有 `skills` 子目录 |
| `C:\Users\46656\.claude\skills` | 否 | 未安装或未创建 |
| `C:\Users\46656\.codex\skills` | 否 | 未安装或未创建 |
| `C:\Users\46656\.gemini\skills` | 否 | 未安装或未创建 |
| `C:\Users\46656\.codebuddy` | 否 | 未见 Code CLI 用户目录 |

---

## 对后续规格的含义（不是实现）

- 默认继续链到工作区 `.agents/skills` 与全局 `~/.agents/skills`，已经能覆盖 Cursor、Copilot（按 GitHub 文档）、Grok Build、DSH、Codex、Gemini CLI。
- WorkBuddy 桌面端要另链 `~/.workbuddy/skills` 与 `{workspace}/.workbuddy/skills`。
- Claude Code 要另链 `~/.claude/skills` 与 `.claude/skills`。
- 多数产品文档写了符号链接，几乎都没写 Windows 目录联接。联接是否可用，要另做实测，不能从「支持符号链接」直接推出来。
- 「已经兼容 `.agents` 就不要再链特殊路径」这条已锁定决定，可以直接套到上表里标记为「是」的产品；WorkBuddy 与 Claude Code 不在此列。
