---
name: skill-manager
version: v0.6.2
description: >-
  Manages the skill library at ~/.agents/skill-library and links skills
  from a workspace or global-workspace skills.json. Use when the user runs
  /skill-manager, or asks to init, list, install, upgrade, lock, status,
  add, remove, sync, or search skills.
disable-model-invocation: true
---

# skill-manager

管理本机技能库，并按工作区或全局工作区的技能声明链出技能。

## 术语

- **技能库**：`~/.agents/skill-library`
- **工作区**：项目里的 `.agents/`
- **全局工作区**：`~/.agents/`
- **技能声明**：工作区或全局工作区里的 `skills.json`
- **宿主软件**：会读取技能目录的软件

## 调用

Windows：

```powershell
& "$env:USERPROFILE\.agents\skills\skill-manager\bin\skill-manager.exe" <命令>
```

macOS / Linux：

```bash
~/.agents/skills/skill-manager/bin/skill-manager <命令>
```

参数原样交给运行时。旗标以 `skill-manager <命令> --help` 为准。

`--root` 传包含该工作区的目录，也就是 `.agents/` 的上一级。当前窗口里每个这样的目录各传一次。不写则用当前目录。
`--global` 与 `--root` 同时出现时以全局工作区为准。
`sync` 与 `status` 可用可重复的 `--target <短名>` 指定宿主软件，用 `--target-url <目录>` 指定自定义目录。不带这两个旗标时，只处理 `.agents/skills`。

## 按意图选命令

| 意图 | 命令 |
| --- | --- |
| 初始化技能管理体系 | `init` |
| 查看当前技能库 | `list` |
| 从收集站查找技能 | `search` |
| 安装技能到技能库 | `install` |
| 从 Git 地址推导包名 | `package-name` |
| 更新技能库中的技能 | `upgrade` |
| 锁定技能库信息 | `lock` |
| 查看全局工作区, 工作区技能状态 | `status` |
| 添加技能声明 | `add` |
| 移除技能声明 | `remove` |
| 按技能声明同步技能 | `sync` |

安装或启用技能时按这个顺序代跑：`install`，再 `add`，再 `sync`。全局工作区用 `add --global` 和 `sync --global`。不要把目录复制进 `.agents/skills`。

`add` 和 `remove` 只改技能声明。声明改完后再 `sync`，链接才会变。没有从技能库删除整个包的命令。

要把技能链到宿主软件路径时，在 `sync` 上加 `--target` 或 `--target-url`。已读取 `.agents/skills` 的宿主软件只保证默认链出。`workbuddy`、`codebuddy`、`claude` 链到各自的技能目录。

`sync` 在技能声明读成功后，重写旁边的 `skill-lock.json`。工作区是 `.agents/skill-lock.json`，全局工作区是 `~/.agents/skill-lock.json`。可以提交，不写入 exclude。声明不存在或读失败时不改这个文件。`locale` 和 `remote` 的 `url` 都从技能库锁定原样复制，`skills` 只留声明选中的技能文件夹，不写树哈希。

已有 `skill-lock.json` 且技能库里缺少声明中的包或技能文件夹时，`sync` 先按该包的 `url` 安装，成功后再重写锁定并链出。安装失败则不重写这个文件，已经在技能库里的技能仍然链出。`locale` 和没有 `url` 的包不安装。`sync --global` 同样处理全局工作区的这份文件。

把脚本输出告诉用户。退出码不是 0 时停住，不要自行补链、覆盖真实目录或删除技能库里的包。

## search

`search <检索词>` 只列出。把三行展示给用户看，不自动安装。没有收录行时告诉用户没有收录。不要使用 `search --install`。

用户选定一条之后看第三行。第三行是 `没有 Git 地址` 时告诉用户，不调用 `package-name`，也不调用 `install`。

第三行是 Git 地址时：

1. 跑 `package-name <该地址>`。退出码不是 0 就停住，不调用 `install`。
2. 技能库里已经有这个包：不再问，`install <该地址> --package <包名>`。
3. 还没有这个包：问一次是否用这个默认名新建。同意则 `install <该地址>`。拒绝则让用户另给包名，再 `install <该地址> --package <用户给的名字>`。只问这一次。

`package-name` 给出仓库推导名。地址就是 `skills` 目录，或不写 `--package` 点名一个技能文件夹时，`install` 使用这个推导名。地址指向 `skills` 下面、自己没有 `SKILL.md`、直接子目录有的目录时，不写 `--package` 的 `install` 使用 `<推导名>-<目录名>`。写了 `--package` 就用这个名字，并把这次地址追加到该包已有的地址后面。把 `install` 实际打印的包名告诉用户。

本机目录先跑 `package-name <目录>`。给出默认包名和将收入的技能名；若输出里有跳过联接，一并告诉用户。说明默认不迁入；`--migrate` 会把技能移进技能库并删除原地址。

1. 库锁定里已有该包：可以 `install <目录> --package <包名>` 更新。若只是已记录的 pack 源上多了子技能，优先跑 `upgrade <包名>`。
2. 新包：问一次是否用默认名。同意则 `install <目录>`；否则请用户给包名后再 `--package`。只问一次。若用户要迁入，再确认一次将删除原地址，然后加 `--migrate`。
3. 成功后按现有顺序 `add` 再 `sync`。`--migrate` 之后必须 `sync`，工作区才能重新出现这些技能的链接。需要宿主软件时再加 `--target`。

用户要初始化技能管理体系时跑 `init`。它会把全局工作区里的 locale 真实目录迁入技能库，原地址换成链接。

`install` 退出码是 0 时，把标准输出告诉用户，再对这次装进的每个技能文件夹代跑 `add` 再 `sync`。声明写成 `包名:技能名`。全局工作区用 `add --global` 和 `sync --global`。

退出码不是 0 时，把标准错误那一行告诉用户。把系统临时目录里 `skill-manager-install.log` 末尾同一次安装的记录也告诉用户，然后停住。标准错误是 `同名技能来源不同: …` 时同样停住；用户另给包名才用 `--package` 再装一次。

## upgrade

`upgrade <包名>` 或 `upgrade <包名:技能名>` 按锁定里的安装地址更新。Git 地址比较树哈希。相同则不下载文件，并写出 `未变化 <包名:技能名>`。没有哈希或树哈希不同则下载并覆盖。locale 包未迁入时只刷新锁定名单，pack 源上新出现的真实技能文件夹写入锁定；已迁入后按技能库磁盘刷新锁定。升级 `skill-manager` 成功后跑一次启动脚本，由它按当前版本补上运行时。退出码不是 0 时把标准错误告诉用户并停住。标准输出里的 `没有安装地址: <包名:技能名>` 和 `未变化 <包名:技能名>` 也告诉用户，不要从包里的 `.git` 补地址。

## 技能声明怎么写

技能声明是字符串数组：

```json
["mattpocock", "baoyu:baoyu-translate"]
```

- `包名`：纯包展开，每个技能一条链接。单个技能的包同样展开成那一个技能。
- `包名:技能名`：只链这一个。
- 混合包只写包名，整包一条链接到 `.agents/skills/<包名>`。

`remove` 只删完全相同的条目，不连带删掉 `包名:技能名`。

## 链出

同名技能报冲突并跳过，不覆盖、不加前缀。目标已是真实目录则跳过；未迁入的 locale 技能若目标就是源真实目录，视为已对齐。`sync --global` 不删除、不覆盖。`locale` 且地址就是当前真实目录时，工作区 `sync` 不把该路径写入 exclude。

工作区 `sync` 与 `sync --global` 还会重写各自的 `skill-lock.json`。链接被跳过时这份文件仍按技能声明重写。技能库里缺少声明中的包或技能时，先按这份文件的包级 `url` 安装，安装成功才重写。

全局工作区技能声明里的技能名盖住工作区里的同名链接：工作区 `sync` 不新建这些名字，并删掉工作区里已有的同名链接。`status` 用同一套规则判断是否对齐。当前目录是用户主目录时，`status` 只看全局工作区，`sync` 按 `sync --global` 处理。

新链入的技能从下一次 Agent 对话开始可用。
