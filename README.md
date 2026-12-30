# skill-manager

把本机技能记入技能库锁定，需要时再迁入 `~/.agents/skill-library`，再按配置链到当前仓库的 `.agents/skills`，或链到用户级 `~/.agents/skills`。

这个仓库是公开的项目。技能正文在 `skills/skill-manager/`。装到 `~/.agents/skills/skill-manager` 之后，技能正文里的脚本路径才成立。下载对应平台的完整压缩包，解压到 `~/.agents/skills`，或把仓库克隆到普通项目目录后再安装。

## 做什么

- 把本机目录记入技能库锁定，或把 Git URL 安装进技能库，并默认重写 `.skill-lock.json`。本机目录加 `--migrate` 时移动进技能库
- 按 `.agents/skills.json` 把选中的技能链接进当前仓库
- 按 `~/.agents/skills.json` 把选中的技能链接进 `~/.agents/skills`
- `sync` / `status` 可用 `--target` 或 `--target-url` 指定宿主软件路径
- 查看库、列出包内技能、从 `skills.json` 删掉条目

## 不做什么

- 不提供从技能库删除整个包的命令
- 不修改 `SKILL.md` 正文
- 不覆盖已有链接，也不覆盖真实目录
- 不给冲突的技能名加前缀

## 依赖与平台

运行时是静态的 Go 单文件。承诺支持 Windows、macOS 与 Linux，各有 amd64 与 arm64。持续集成在 Ubuntu 与 Windows 上跑 `go test`。

二进制没有签名。macOS 上启动脚本会在核对通过后去掉隔离属性。Windows 首次运行可能被 SmartScreen 拦截，需要选择仍要运行。

## 安装

目标目录都是 `~/.agents/skills/skill-manager`。

下载 [GitHub Release](https://github.com/swxs/skill-manager/releases) 里当前平台的 zip，解压到 `~/.agents/skills`。压缩包里套着一层 `skill-manager`，其中有 `SKILL.md`、两条启动脚本，以及 `bin/` 下的运行时和 `version`。

克隆仓库时放到普通项目目录，不要放到 `~/.agents/skills/skill-manager`：

```bash
git clone https://github.com/swxs/skill-manager.git
```

换版本时，zip 安装是覆盖整个技能目录，压缩包里的 `bin/version` 与 `SKILL.md` 一致。同一版本的发布文件被替换时，已记下的运行时不会更新。

## 命令

Windows：

```powershell
powershell -NoProfile -File "$env:USERPROFILE\.agents\skills\skill-manager\scripts\skill-manager.ps1" status --root "<根目录>"
```

macOS / Linux：

```bash
~/.agents/skills/skill-manager/scripts/skill-manager status --root "<根目录>"
```

| 命令 | 作用 |
| --- | --- |
| `init` | 初始化技能管理体系 |
| `list` | 查看当前技能库 |
| `search` | 从收集站查找技能 |
| `install` | 安装技能到技能库 |
| `package-name` | 从 Git 地址推导包名 |
| `upgrade` | 更新技能库中的技能 |
| `lock` | 锁定技能库信息 |
| `status` | 查看全局工作区, 工作区技能状态 |
| `add` | 添加技能声明 |
| `remove` | 移除技能声明 |
| `sync` | 按技能声明同步技能 |

`skill-manager <命令> --help` 打印该命令的用法和旗标。总览不写旗标。

`sync` 与 `status` 接受可重复的 `--target <短名>` 和 `--target-url <目录>`。不带这两个旗标时，只整理或查看 `.agents/skills`。`--target` 的短名是 `workbuddy`、`codebuddy`、`cursor`、`copilot`、`grok`、`grok-build`、`grok-bot`、`dsh`、`claude`、`codex`、`gemini`。已读取对应层级 `.agents/skills` 的宿主软件不再另链特殊路径。`workbuddy`、`codebuddy`、`claude` 会链到各自的技能目录。未知短名跳过并提示。

不写 `--root` 时，`add`、`remove`、`sync` 和 `status` 使用当前目录。链接和查看要对当前每个工作区根目录各传一次 `--root`。当前目录是用户主目录时，`status` 只查看全局工作区，`sync` 按全局工作区处理。

`install <本机目录>` 默认不迁入技能库，只把源路径和技能名单写入锁定。包名按路径推导：`<根>/.agents/skills` 用 `<根>` 的目录名。`--package` 指定包名，也可更新已有包。`--migrate` 把收入的真实技能文件夹移动进技能库并删除原地址；对 `.agents/skills` 只移动真实目录，联接留下。库锁定里已有该包且源地址已记录时写出「跳过复制」。

`install <Git地址>` 把技能文件夹放进包，包里不留 `.git`。地址在 `/tree/<分支>/` 或 GitLab 的 `/-/tree/<分支>/` 之后还有路径时只复制那一个文件夹。只到分支时只取仓库 `skills/` 的直接子目录。本机有 git 时浅克隆并只检出这些目录，GitHub 以外的 https 仓库也这样装。没有 git 时只从 GitHub 取这些目录。省略 `--package` 时从地址推导包名。同名技能的安装地址相同则覆盖，不同则整次不改磁盘。`--unlock` 只跳过写锁定。Git 地址里的 `#ref` 不参与取文件。每次 `install` 把过程追加写到系统临时目录的 `skill-manager-install.log`。Windows 上该目录是 TEMP。

`package-name <Git地址或本机目录>` 只打印推导出的包名，不安装。

`add` 只接受库内 **包名** 或 **包名:技能名**，可以多个。缺包、混合包拆开或其他不合法条目会使整次不改技能声明，并提示先 `install`。`remove` 同样接受包名或 `包名:技能名`，可以多个；库里没有该包也能移除声明。有一条在技能声明里对不上就不改文件。`remove` 不连带删除 `包名:技能名`。已有条目不重复添加。

配置写入后需再执行 `sync` / `sync --global` 才会创建链接。Agent 安装或启用技能时，应尽量代跑 `install` → `add` → `sync`，不要手 copy 到 `.agents/skills`。

## 库布局

库根是 `~/.agents/skill-library/`。库根只放包，不直接放技能。

| 类型 | 磁盘结构 | 安装来源 |
| --- | --- | --- |
| 远端（remote） | `skill-library/<包名>/<技能名>/SKILL.md` | 从 Git 地址安装 |
| 本机（locale） | 未迁入时正文在源路径；迁入后在 `skill-library/<包名>/` | 从本机目录安装 |
| 混合包（mixed） | 包根和子目录都有 `SKILL.md` | 链出时整包一条链接。锁定仍按有没有安装地址记成 remote 或 locale |

安装时跳过 `__pycache__`、`.venv`、`node_modules`、`.DS_Store` 和源里的 `.skill-lock.json`。以 `.` 开头的目录不计入技能，但其余文件仍会复制。Git 安装不把 `.git` 留在包里。

`.skill-lock.json` 是磁盘索引，版本 2。每个包的 `kind` 是 `remote` 或 `locale`。`locale` 和 `remote` 都写 `url` 列表，每一项是完整地址，自己的 `kind` 为 `pack` 或 `pick`。本机路径不会因为写了 `url` 就记成 `remote`。`pack` 指向一个目录：该目录没有 `SKILL.md`，直接子目录里有。升级这个包时，补上该目录里新出现的技能文件夹。`pick` 指向一个技能文件夹，升级只更新它。同一个包可以同时有这两种地址。`skills` 是技能文件夹名到安装地址。`remote` 另写 Git 树哈希，与远端该路径的 tree SHA 相同。`locale` 不写树哈希。没有安装地址的技能文件夹不写入。`install`（除非 `--unlock`）、`upgrade` 与 `lock` 会更新索引。`lock` 按磁盘重写；库外 `locale` 包按源路径补名单，源路径失效则保留旧名单并失败。Git 地址的技能文件夹写上树哈希，已有的 `url` 列表保留。`upgrade` 对 Git 地址按仓库和分支克隆，同一仓库同一分支只克隆一次。先取远端树哈希，相同则不下载文件；没有哈希或树哈希不同则下载并覆盖。远端没有的技能文件夹留在库里。`locale` 未迁入时 `upgrade` 只刷新锁定名单；已迁入后按技能库磁盘刷新。升级 `skill-manager` 成功后跑一次启动脚本，按当前版本补上运行时。`remove` 不更新索引。

工作区 `sync` 在读到技能声明后重写 `.agents/skill-lock.json`。`sync --global` 重写全局工作区的 `skill-lock.json`，与 `skills.json` 同级。声明不存在或读失败时不改这份文件。版本同样是 2。锁定里有的 `locale` 包即使库中无目录也写入，并带上本机 `url`。`remote` 的 `url` 从技能库锁定原样复制；`skills` 只保留声明里选中、且技能库锁定里有的技能文件夹，每项只留 `url`，不写树哈希。声明是包名则留下该包在技能库锁定里的全部技能；声明是 `包名:技能名` 则只留这些。技能库锁定里没有、但磁盘上有的包记为 `locale`。这份文件可以提交，不写入 `.git/info/exclude`。声明读成功且已有这份文件时，技能库里缺少声明中的包或技能文件夹，会先按该包的 `url` 安装，成功后再重写锁定并链出。安装失败则不重写这份文件。`locale` 和没有 `url` 的包不安装。`sync --global` 对全局工作区的 `skill-lock.json` 同样处理。

省略 `--package` 时，点名一个技能文件夹，或地址就是 `skills` 目录时，仍用仓库名推导包名。地址指向 `skills` 下面的这种目录时，默认包名是推导名加 `-` 和该目录名。`--package` 把这次地址追加到指定包，不替换已有地址。

## 配置格式

仓库配置是 `<仓库>/.agents/skills.json`。用户级配置是 `~/.agents/skills.json`。两者都是字符串数组，可以带 `//` 行注释、块注释和尾随逗号。

```json
["mattpocock", "baoyu:baoyu-translate"]
```

- `包名`：纯包展开，每个技能一条链接，目标是 `.agents/skills/<技能名>`。只含一个技能的包同样展开成那一个技能。
- `包名:技能名`：只链这一个技能。
- 混合包只能写包名，整包一条链接到 `.agents/skills/<包名>`。

## 链接行为

- 优先创建符号链接。没有权限时，在 Windows 上用目录联接（junction）兜底。
- 同名技能报冲突并跳过，不覆盖，不加前缀。
- 目标路径已经是真实目录时跳过。未迁入的 `locale` 技能若目标就是源真实目录，视为已对齐。`sync --global` 不会删除或覆盖真实目录。
- global 配置里的技能名会盖住仓库同名链接：仓库 `sync` 不新建这些名字，并删掉仓库里已有的同名链接。`status` 用同一套规则判断是否对齐。
- 仓库 `sync` 会维护该仓库 `.git/info/exclude` 里由本工具管理的一段，把新链入的 `.agents/skills/<名字>` 排除出版本库。`locale` 且技能地址就是当前这条真实目录时不写入 exclude。带 `--target` 或 `--target-url` 时，这次链入的宿主软件路径同样排除。下次不带这两个旗标时，那些宿主软件路径的 exclude 行留下。`sync --global` 不改 exclude。
- 工作区 `sync` 重写 `.agents/skill-lock.json`，`sync --global` 重写全局工作区的 `skill-lock.json`。可以提交，不写入 exclude。
- 配置里去掉的链接，下次 `sync` 时删除。
- 新链入的技能从下一次 Agent 对话开始可用。

## 平台支持

| 能力 | Windows | macOS / Linux |
| --- | --- | --- |
| 运行时 | `bin/skill-manager.exe` | `bin/skill-manager` |
| 符号链接 | 优先尝试 | 优先尝试 |
| 目录联接 | 符号链接失败时兜底 | 不使用 |
| 持续集成 | `windows-latest` 上的 `go test` | `ubuntu-latest` 上的 `go test` |
| 换行 | 仓库文本与脚本写出的文件均为 LF | 同左 |

## 卸载与回滚

撤回某一次选择：

```bash
~/.agents/skills/skill-manager/scripts/skill-manager remove --root "<根目录>" "<包名或包名:技能名>"
~/.agents/skills/skill-manager/scripts/skill-manager sync --root "<根目录>"
```

`remove` 只从 `skills.json` 删掉完全相同的条目。再跑 `sync` 才会删掉仓库里指向它的链接。技能库里的目录保持不动。用户级配置用 `remove --global`，再跑 `sync --global`。

卸掉这个工具本身：删掉 `~/.agents/skills/skill-manager` 这条链接。技能库里的包、其它链接和 `~/.agents/skills.json` 都还在。要连技能库里的这份一起去掉，再删 `~/.agents/skill-library/skill-manager`。

## 开发

源码在 `src/`。需要 Go 1.22 或更新。

```powershell
go test -C src ./...
```

测试把 `HOME` 和 `USERPROFILE` 指到临时目录，并用 `--library` 隔离技能库，不会读写真实的 `~/.agents`。

## 致谢

`search` 使用的收录来自下列收集站，感谢它们公开检索接口：

- [SkillsMP](https://skillsmp.com/)。
- [ModelScope 魔搭技能中心](https://www.modelscope.cn/skills)。

## 许可

[MIT](LICENSE)
