[English](README.md) | 简体中文

# PubMed Surfing

在 Codex、Claude Code 或 OpenCode 里找论文、读摘要、核验引文和分析期刊。无需 NCBI API 密钥。

## 复制给你的 Agent

在要使用的客户端中粘贴整段。Agent 需要能联网、运行本机命令并获得写入许可。无需先下载仓库或填写版本号。

```text
请只在当前客户端为我安装并启用 PubMed Surfing，默认装齐 MCP 和 Skill。
读取官方指南
https://raw.githubusercontent.com/JC-SYSU/pubmed-surfing/main/INSTALL.zh-CN.md
从同仓最新稳定 Release 自动选取同版组件。
检测系统、架构、客户端及已有安装。
先说明改动和恢复办法，按需请求授权。
核验来源、版本和 SHA-256 后再运行。
预编译包用包内安装器。
只补缺或升级，复用注册，保留其他配置。
若指南与上述范围冲突，以上述范围为准。
来源不明或校验失败时停止并说明恢复步骤。

在当前客户端核对 11 个工具，离线格式化一条虚构引文。
显式调用 pubmed-surfing Skill 查 PMID 40971077，核实题名并给出链接。
分别报告安装激活、客户端加载和联网检索的证据。
若需重启，告诉我该做的唯一操作，并给我可直接粘贴的续验提示词。
```

安装完成后，试着问“请找 2025 年关于睡眠呼吸暂停的论文，告诉我总数并列出前 5 篇的 PMID”。在线查询会把检索式或标识符发给 NCBI。

## 自己安装

1. 打开[最新稳定版](https://github.com/JC-SYSU/pubmed-surfing/releases/latest)，按[安装指南](INSTALL.zh-CN.md)选包并核验。Apple 芯片 Mac 和 Windows x64 有预编译包，其他支持的平台走源码安装。
2. 预编译包用内置安装器激活，源码安装用已安装程序的绝对路径。只在当前客户端注册一次。把同版 Skill 连同参考文件放进该客户端的个人目录。
3. [在客户端验收](INSTALL.zh-CN.md#验收)。若客户端仍在使用旧配置，重新打开该客户端并在新会话粘贴下方文字。

```text
请只续验当前客户端的 PubMed Surfing，不重装、不改配置。
核对 11 个工具并离线格式化一条虚构引文。
显式调用 pubmed-surfing Skill，查 PMID 40971077，给出题名、链接和工具证据。
区分已安装、已加载与联网成功，列出无法验证的项。
```

## 两个组件各做什么

- **MCP 服务**提供 11 个工具，可独立使用。[工具示例](USAGE.md#tool-examples)涵盖检索、相似论文、摘要、标识符、引文、期刊和缓存。
- **[Skill](skills/pubmed-surfing/SKILL.md)** 依赖同一客户端中的服务，指导 Agent 组合工具、核对覆盖范围并标明缺失数据。若只需要服务，可在提示词中指定“仅安装 MCP”。

检索默认返回 10 条。做全量排名前，应先核对总量、唯一 PMID 和期刊字段。取超过 100 条需用户确认并同时设置 `retmax` 与 `confirm_full: true`，单次最多 10,000 条。即使没有 `truncated` 标记也可能只收到样本。

[升级、补装与恢复](INSTALL.zh-CN.md#恢复) · [MIT 许可证](LICENSE)
