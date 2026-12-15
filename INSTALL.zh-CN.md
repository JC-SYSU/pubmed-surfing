[English](INSTALL.md) · [返回首页](README.zh-CN.md)

# 安装 PubMed Surfing

默认在当前客户端启用 **MCP 服务和 Skill**。只要 MCP 时可跳过 Skill 相关步骤。已装用户从预检开始，按缺少的部分继续。Agent 负责解析版本、路径和命令参数。安装器只管理服务运行目录，客户端注册和 Skill 复制需分别完成。

## 预检与权限

1. 确认用户正在使用的客户端、配置范围和实际运行主机。终端可用 `uname -sm` 或 PowerShell 的 `[System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture`。检查转译、WSL、远程环境与客户端的进程架构。无法确定时先澄清。只有网页对话、没有本机执行权限时，说明需要能操作目标机器的 Agent。
2. 检查当前客户端可见的用户、项目配置和已启用的 Skill，按名称（含 `pubmed-surfing`、`pubmed_surfing`）、命令及实际路径查重。检查 `PUBMED_SURFING_GO_HOME`、活动版本、启动入口、同名目录和软链接。只读取必要字段，不输出密钥。多个客户端共用目录时，说明影响并征得许可。不要因检测到其他客户端就更改它们。
3. 列出拟下载的文件、目标路径、需改的条目及恢复步骤。写入前取得必要许可，记录旧入口、版本、参数和 Skill 来源，安全备份涉及的文件。只使用用户权限。遇到信任提示由用户决定。禁止绕过系统保护、改变全局 PATH 或自动安装无关插件。

## 选择并核验同一版本

从 [JC-SYSU/pubmed-surfing 最新稳定版](https://github.com/JC-SYSU/pubmed-surfing/releases/latest) 或 [GitHub API](https://api.github.com/repos/JC-SYSU/pubmed-surfing/releases/latest) 读取一次 `tag_name` 和 `assets`。固定标签和它指向的提交。下表 V 为去掉前缀 v 的版本号，按资产列表精确选取。每个包都要下载同名的 `.sha256` 文件，放在全新临时目录中。

| 目标 | 文件 |
|---|---|
| macOS Apple silicon | `pubmed-surfing-go-V-darwin-arm64.tar.gz` |
| Windows x64 | `pubmed-surfing-go-V-windows-amd64.zip` |
| Skill | `pubmed-surfing-skill-V.zip` |

- 两个预编译目标无需 Go 或克隆仓库。其他平台见[源码安装](#源码安装)。仅补 Skill 时先核实当前服务兼容，选择同版包。旧版本没有 Skill 时先说明升级影响。
- 只从上述官方 Release 的 HTTPS 资产链接下载。执行或解压前计算每个包的 SHA-256，对照对应的校验文件及 API 提供的 digest（如有）。macOS 可在专用下载目录运行 `shasum -a 256 -c ./*.sha256`。Windows 用 `Get-FileHash -Algorithm SHA256` 对照校验文件首列。校验和不能单独证明来源。缺件、来源不明或不符时停止，保留现有安装。
- 先检查归档条目，拒绝越界路径、链接或意外文件。在临时目录分别解到 `ctl/` 与 `skill/`。服务包根目录应只有 `RELEASE.json`、`pubmed-surfing` 和 `pubmed-surfingctl`（Windows 两个程序均有 `.exe`）。执行前核对 `version`、`release_id`、`goos`、`goarch`、`git_dirty: false`、与标签提交匹配的 `git_commit` 前缀和两个文件的 `payload_sha256`。核对官方构建记录。对照同标签源码检查 Skill 的 Markdown 内容，尤其是外部操作要求。

## 激活预编译服务

先确认实际目标目录。默认 macOS 用 `~/.local/share/pubmed-surfing-go`，Windows 用 `%LOCALAPPDATA%\pubmed-surfing-go`。环境变量 `PUBMED_SURFING_GO_HOME` 优先。若设置了自定义目录，保证客户端也使用相同目录，尤其是 Windows 的启动器。

- **同版已激活**且来源和文件核验一致时只运行 `verify`。**同版未激活**时先核对已有文件，再执行包内控制器的 `activate <release-id>` 和 `verify`。同名不同构建或来源未知时停止。重复 `install` 会报已存在。
- **首次安装或升级到新版本**时，在临时目录中保留唯一的已验证服务包及其校验文件。按平台只执行下面一组。示例中的 `entry` 是后续注册用的绝对路径。

macOS

```sh
set -e
select_pubmed_archive() {
  test "$#" -eq 1 && test -f "$1" || return 1
  archive="$1"
}
select_pubmed_archive "$PWD"/pubmed-surfing-go-*-darwin-arm64.tar.gz
./ctl/pubmed-surfingctl install "$archive"
./ctl/pubmed-surfingctl verify
entry="${PUBMED_SURFING_GO_HOME:-$HOME/.local/share/pubmed-surfing-go}/current/pubmed-surfing"
```

Windows PowerShell

```powershell
$ErrorActionPreference = 'Stop'
$packages = @(Get-ChildItem -File -Filter 'pubmed-surfing-go-*-windows-amd64.zip')
if ($packages.Count -ne 1) { throw 'Expected one Windows archive' }
$archive = $packages[0].FullName
& .\ctl\pubmed-surfingctl.exe install $archive
if ($LASTEXITCODE -ne 0) { throw 'install failed' }
& .\ctl\pubmed-surfingctl.exe verify
if ($LASTEXITCODE -ne 0) { throw 'verify failed' }
$runtime = if ($env:PUBMED_SURFING_GO_HOME) { $env:PUBMED_SURFING_GO_HOME } else { Join-Path $env:LOCALAPPDATA 'pubmed-surfing-go' }
$entry = Join-Path $runtime 'pubmed-surfingctl.exe'
```

安装和验证命令都应退出 0，成功时可以没有输出。安装器验证文件并在独立进程测试 MCP 后切换版本。对照已验证清单复核 `current` 软链接或 `current.json` 指向的 `releases/<release-id>/RELEASE.json`。Windows 另核对根目录启动器和本次控制器一致。任一步失败都要检查实际活动指针，再按[恢复](#恢复)处理。

## 源码安装

Linux、Intel Mac 或其他无对应包的平台，先确认原生 Go 工具链支持该系统和架构。取得许可后，由 Agent 用 Git 将官方仓库的固定标签检出到新临时目录，核对 HEAD、干净工作树与 `go.mod`，检查代码。使用 Go 1.25 或更高版本，在该标签的模块根目录运行 `go test ./...` 和 `go build -trimpath -o pubmed-surfing ./cmd/pubmed-surfing`（Windows 输出名加 `.exe`）。缺依赖时说明需要安装什么，未经许可不安装。

将程序复制到独立的用户级版本目录，例如 `~/.local/share/pubmed-surfing-source/V/`，记录提交和文件摘要。令 `entry` 指向该程序，直接注册，不加参数。更新时保留旧目录，只改已确认的客户端路径。源码程序没有预编译包的激活指针、`verify` 或自动回滚，用下方客户端验收。

## 只配置当前客户端

优先复用有效注册。失效时仅修复确认属于本工具的那一项，保留原名称、其他字段、注释与作用域。冲突或受管策略阻止时停止。用客户端命令或能保留格式的 TOML、JSONC 编辑器，核对差异。**仅当没有注册时，从以下示例选一行**。可执行路径和参数要分开传递。

macOS 和 Linux

```sh
codex mcp add pubmed-surfing -- "$entry"
claude mcp add --scope user --transport stdio pubmed-surfing -- "$entry"
```

Windows 预编译包

```powershell
codex mcp add pubmed-surfing -- "$entry" run-current
claude mcp add --scope user --transport stdio pubmed-surfing -- "$entry" run-current
```

| 客户端 | 注册检查 | 个人 Skill 父目录和加载方式 |
|---|---|---|
| [Codex](https://developers.openai.com/codex/mcp/) | `codex mcp get pubmed-surfing`，核对有效用户配置中的 command 和 args | [个人目录](https://developers.openai.com/codex/skills/) `~/.agents/skills/` 或支持的 `$CODEX_HOME/skills/`（通常 `~/.codex/skills/`），选 `$pubmed-surfing` |
| [Claude Code](https://code.claude.com/docs/en/mcp) | `claude mcp get pubmed-surfing`，新注册应为 user 范围 | [个人目录](https://code.claude.com/docs/en/skills) `~/.claude/skills/`，选 `/pubmed-surfing` |
| [OpenCode](https://opencode.ai/docs/mcp-servers/) | 合并到有效的用户 `opencode.json` 或 `opencode.jsonc`，用 `opencode mcp list` 检查 | [个人目录](https://opencode.ai/docs/skills/) `~/.config/opencode/skills/`，用 `opencode debug skill` 核对路径，再要求加载 `pubmed-surfing` |

OpenCode 默认配置目录是 `~/.config/opencode/`。仅合并以下条目，把示例路径替换为实际 `entry`。Windows 预编译包将 `run-current` 作为数组第二项。按 JSON 规则转义反斜杠。其他客户端无 CLI 时按官方文档配置同一条 stdio 命令，无法确认支持就报告缺口。

```json
{"mcp":{"pubmed-surfing":{"type":"local","command":["/absolute/path/to/pubmed-surfing"],"enabled":true}}}
```

**安装 Skill** 时按客户端实际配置目录操作。复用已有别名时，按实际注册名检查。先检查是否已从共享路径加载，OpenCode 也能发现 Claude Code 和 `.agents` 目录。只保留一个有效来源，别覆盖他人修改。把 `skill/skills/pubmed-surfing/` 整个文件夹复制到所选父目录，得到 `pubmed-surfing/SKILL.md` 和 `references/` 下的 `search.md`、`journals.md`、`records.md`。相同则跳过。更新前比对差异，备份后整体替换确认可更新的副本。安装服务不会自动复制或更新 Skill。

## 验收

给每次检查设置超时，例如 30 秒。报告以下各项的证据、失败或待验证原因。

1. **已安装并激活**。记录标签、提交、平台、核验结果、实际启动路径和 Skill 文件。安装器的进程内测试不能证明当前客户端已加载。
2. **客户端已加载**。在目标会话核对该服务的 11 个[工具名](USAGE.md#tool-examples)，允许客户端前缀。只读调用 `pubmed_format_citations`，传入下方原生数组。应返回 `count: 1`、含 Offline example 的引文和空 `errors`。检查 Skill 的实际路径，再显式选中并要求它说明“命中 250 条只收到 10 条能否排全量名次”。应看到加载记录或正文读取证据，答复应指出样本不足、扩大检索须确认。仅凭答对或文件存在无法证明加载。
3. **联网协作**。显式选中 Skill 后说“请用 PubMed Surfing 查 PMID 40971077，核实题名并给出 PubMed 链接”。检查实际调用，如 `pubmed_search` 的 `query` 为 `40971077[uid]`、`retmax` 为 1，应返回相同 PMID、非空题名及[记录链接](https://pubmed.ncbi.nlm.nih.gov/40971077/)。另开会话不点名 Skill 重试，可单独检查自动触发。网络受限、限流、超时、`error`、`partial` 或无匹配时保留离线结论，别宣称在线成功。自动触发取决于模型。

```json
{"papers":[{"title":"Offline example","authors":"Example A","journal":"Test Journal","year":"2025"}],"style":"apa"}
```

若当前会话无法刷新，请用户重新打开目标客户端，在新会话粘贴这一段。此前将加载和联网标为待验。

```text
请只续验当前客户端的 PubMed Surfing，不重装、不改配置。
核对 11 个工具并离线格式化一条虚构引文。
显式调用 pubmed-surfing Skill，查 PMID 40971077，给出题名、链接和工具证据。
区分已安装、已加载与联网成功，列出无法验证的项。
```

## 恢复

升级时从预检重走，只处理缺失或过期的组件。配置失败时按备份撤回本次改动，保留其他服务器和新出现的用户编辑。原来有预编译版本时，用可信控制器执行 `activate <原版本目录名>` 后 `verify`，并复核启动器。Windows 的 `activate` 只切换指针，启动器如需复原须另用备份。源码安装恢复旧命令。恢复原 Skill 副本并重新验收。首次安装没有旧版时只撤销新增注册和 Skill，保留运行目录待确认。若共享、被占用或状态不明，先停止并报告，勿清空配置或目录。
