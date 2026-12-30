# 变更记录

## [0.6.2]

- 本机 `install` 默认不迁入技能库，锁定记下包级和技能的本机地址。`--migrate` 把技能移动进技能库并删除原地址。`--package` 可指定包名并更新已有包
- `init` 把全局工作区里的 locale 真实目录迁入技能库，再链回
- `upgrade` 可按已记录的 pack 源把新子技能写入锁定。未迁入时不移动文件
- `list`、`add`、`sync` 能处理只记在锁定里的 locale 包。未迁入时链到源路径；目标已是该真实目录时视为对齐，且不写入 exclude
- `package-name` 接受本机目录
- 升级 `skill-manager` 成功后跑一次启动脚本，按当前版本补上运行时
- 新建工作区技能声明时写入 Release 安装地址和 `sync` 说明；全局工作区技能声明改为「全局技能包」和 `sync --global`

## [0.6.1]

- `sync` 与 `status` 可用 `--target` 指定宿主软件，用 `--target-url` 指定自定义目录。不带这两个旗标时仍只整理 `.agents/skills`。`workbuddy`、`codebuddy`、`claude` 链到各自技能目录，已读取 `.agents/skills` 的宿主软件不另链特殊路径

## [0.6.0]

- 工作区 `sync` 重写 `.agents/skill-lock.json`，`sync --global` 重写全局工作区里与技能声明同级的 `skill-lock.json`。remote 的 `url` 从技能库锁定原样复制，技能条目只留 `url`、不写树哈希。locale 只记 `kind`，`skills` 为空。可以提交，不写入 exclude
- 已有这份文件且技能库里缺少声明中的包或技能文件夹时，`sync` 先按该包的 `url` 安装，成功后再重写锁定并链出。安装失败则不重写这份文件。locale 和没有 `url` 的包不安装

## [0.5.6]

- 发布 zip 套一层 `skill-manager` 文件夹。解压到 `~/.agents/skills` 即得到技能目录

## [0.5.5]

- 本机有 git 时，`install` 可以装 GitHub 以外的 https 仓库。GitLab 地址里的 `/-/tree/<分支>/` 与 `/tree/<分支>/` 一样只取对应目录；没有 git 时这些地址不安装
- 当前目录是用户主目录时，`status` 只查看全局工作区，`sync` 按全局工作区处理，不再拆掉全局链接
- 锁定改为版本 2，有安装地址的技能文件夹记下 Git 树哈希，与远端 tree SHA 相同。`lock` 按磁盘重写并补上哈希。`upgrade` 先取远端树哈希，相同则不下载文件；没有哈希则下载并覆盖
- 锁定里包的类型只记 remote 或 locale。remote 的 url 每一项是完整安装地址，自己的类型是 pack 或 pick。pack 是直接子目录带技能正文的目录，升级时补上该目录里的新技能；pick 只更新点名的那一个。同一仓库同一分支只克隆一次。本机目录没有 url。省略 --package 时，地址就是 skills 目录仍用推导名；skills 下的这种目录才把目录名加到包名后。--package 把地址追加到指定包

## [0.5.4]

- `remove` 在技能库里没有该包时仍从技能声明删掉对应条目
- `lock` 按包名、类型对齐，每个技能各占一行
- `install` 把取文件过程追加写到系统临时目录的 `skill-manager-install.log`
- 发布 zip 里运行时与 `version` 放在 `bin/`。Unix 文件名为 `skill-manager`，Windows 为 `skill-manager.exe`。zip 文件名不变

## [0.5.3]

- 本机有 git 时，GitHub 安装浅克隆并只检出需要的目录；没有 git 时从 GitHub 接口取这些目录

## [0.5.2]

- Git 安装只把技能文件夹放进包，包里不留 `.git`。地址在 `/tree/<分支>/` 之后还有路径时只复制那一个；只到分支时只取 `skills/` 的直接子目录
- 新增 `package-name`。`install` 可写 `--package`；省略时按仓库名推导包名
- 锁定改为每个技能一条安装地址，不再写 `ref` 与 `revision`。本地路径安装不记地址
- `upgrade` 按安装地址重取并覆盖；没有地址则跳过
- 不再接受 `search --install`
- 总览 `--help` 的命令说明按列对齐
- 技能正文和启动脚本放在 `skills/skill-manager/`。发布 zip 的根目录仍是 `SKILL.md`、`scripts/` 和 `runtime/`
- `init` 不再按名字跳过 `skill-manager`。带 `SKILL.md` 的真实目录和其他技能一样收进技能库

## [0.5.1]

- `search --install` 核对最近 5 次列出的收录，不再用稳定身份回收集站检索

## [0.5.0]

- `search` 先问 SkillsMP，没有收录再问 ModelScope；`search --install` 把仓库根交给 `install`

## [0.4.2]

- `status` 按全局技能声明、全局工作区、工作区技能声明、工作区打印；链接行写成 `包名:技能名`
- 只有全局和工作区都声明的技能才显示「global 已覆盖」；真实目录显示为「跳过 名字（真实目录）」
- `list` 按包名、类型、技能数对齐成列

## [0.4.1]

- 启动脚本比较 `runtime/version` 与 `SKILL.md` 的 `version`，不一致时下载该版本，校验通过后才替换

## [0.4.0]

- 总览帮助每条命令一句，子命令 `--help` 写用法；
- `init` 把全局工作区里后放入的真实目录换成指向技能库的链接
- `status` 先打印全局配置，再全局工作区，再工作区
- `install` 接受本机目录或 Git URL（可选 `#ref`），默认重写 lock，`--unlock` 跳过
- `add` 不再 fetch，只把包名或 `包名:技能名` 写入技能声明
- `remove` 改为从技能声明删除完全相同的条目，不再删除库内包
- `link` 改名为 `sync`，不再保留旧命令名

## [0.3.0]

- 运行时改为 Go，安装不再需要 Python / uv

## [0.2.0]

- 新增 `init`：将 global `~/.agents/skills` 迁入库、写 `~/.agents/skills.json`、lock 与 `link --global`
- 新增 `upgrade <包名>`：对 origin 默认分支 `pull --ff-only` 并更新 lock
- `install` 尽量保留 `.git`；lock 扩展 `ref`、`revision`，有 origin 时 `source` 用远程 URL
- `add` 支持 Git URL（及本机 git 目录、可选 `#ref`）：先 fetch 进 skill-library，再写 skills.json；失败不改配置
- 库中缺包时 `add`/`status` 输出固定安装提示

## [0.1.0]

- 首次公开化整理：补 README、MIT 许可证、测试与持续集成
- global 配置从 `~/.agents/skills/skill-manager/skills.json` 迁到 `~/.agents/skills.json`
- `install` 额外忽略 `__pycache__`、`.venv`、`node_modules`、`.DS_Store` 与 `.skill-lock.json`
- 仓库文本与脚本写出的 lock、配置和 git exclude 统一为 LF
