<h1 align="center">
  <img src="./assets/portis-hero.svg" alt="Portis — 从 Windows 向 Linux 发送一条 SSH 命令" />
</h1>

<p align="center">
  <a href="./README.md" lang="en">English</a> · 简体中文
</p>

<p align="center">
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-AGPL--3.0--only-171717?style=flat-square" alt="许可证：AGPL-3.0-only" /></a>
  <a href="https://github.com/ai-doubao/Portis-Go/issues"><img src="https://img.shields.io/github/issues/ai-doubao/Portis-Go?style=flat-square&amp;color=525252" alt="待处理议题" /></a>
</p>

**正在为你准备 `pwd`。** 这可能需要几轮。第一轮写 PowerShell，第二轮修引号。不用担心，你的 `pwd` 仍然是 `pwd`。

Portis 省掉前面那几轮。AI 给工具这一行就够了。

```text
[remote ssh][dev01] pwd
```

## 在 Windows x64 上安装或解压

- **MSI 安装版。** 双击 MSI，选「快速安装」会装到 `%LOCALAPPDATA%\Programs\Portis`。要换位置，先点「更改目录」。安装完成后可以直接打开 Portis，也可以从开始菜单打开。卸载入口在 Windows 设置的「已安装的应用」中。
- **便携版 ZIP。** 解压到想放 Portis 的位置，从该目录打开 `Portis Desktop.exe`。[下载安装包、便携包和 SHA-256 校验值](https://github.com/ai-doubao/Portis-Go/releases)

两个版本都将当前 Windows 账户的设置保存在 `%LOCALAPPDATA%\Portis`。桌面端需要 Microsoft Edge WebView2 Runtime 和 Windows OpenSSH 客户端。安装包和程序均未签名。

1. 先用 `ssh` 登录一次 Linux 主机。核对并保存服务器主机密钥，再确认客户端密钥能正常登录。Portis 可用 SSH 代理、默认密钥，或你选中的私钥文件。
2. 在 Portis 桌面端添加主机。填地址、端口和 Linux 用户名，再给它起个别名，比如 `dev01`。
3. 在「适配器」中选中这台主机并创建配对。在 `portis.exe` 所在目录运行 `portis.exe setup`，把配对密钥粘贴到提示处。

请让 Portis 窗口保持打开。在同一目录的 PowerShell 里发出这条请求。

```powershell
.\portis.exe request '[remote ssh][dev01] pwd'
```

正在等待你确认。请核对目标主机和命令，然后批准执行。命令行会显示 JSON，里面有 `status`、`result.stdout`、`result.stderr` 和 `result.exitCode`。成功时，`pwd` 会返回远程登录目录。只想看看这一行怎么被读进去，可以把 `request` 改成 `preview`。

## 把 Portis 交给 AI

在 AI 工具的 MCP stdio 设置中，把程序设为 `portis.exe`，参数设为 `mcp`。下面是 Codex 的 `~/.codex/config.toml` 写法。请填入安装或解压后的完整程序路径。

```toml
[mcp_servers.portis]
command = 'C:\Tools\Portis\portis.exe'
args = ['mcp']
tool_timeout_sec = 255
```

把 [Portis Skill](./skills/portis/SKILL.md) 所在的文件夹复制到工具的技能目录，例如 Codex 的 `~/.agents/skills/`。保存配置后，重新打开 AI 工具，再告诉它这次用哪个主机别名。`list_hosts` 列出配对允许的别名，`remote_ssh` 收下上面那一行。想给工作用的适配器另存一份配对，可以用 `portis.exe setup work` 和 `mcp work`。

```mermaid
flowchart LR
    Agent["编码代理<br/>Portis Skill"] --> MCP["Portis MCP stdio"]
    MCP --> Desktop["Portis 桌面端<br/>确认命令"]
    Desktop --> SSH["Windows OpenSSH"]
    SSH --> Linux["Linux 主机"]
```

## 发送前，请核对主机和命令

每个适配器只可访问你选的主机。适配器的密钥由 Windows DPAPI 保存。每次执行前，桌面上会显示目标和完整命令。同样的一行出现在聊天、文件或服务器输出里，仍然只是一行文字。撤销配对会拦住新请求，也会取消该适配器当前的请求。以同一 Windows 用户身份运行的应用共享该用户的权限。

别名里可以有空格、中文和符号，比如 `[remote ssh][研发 / Dev #01] pwd`。别名里的 `]` 写成 `\]`，反斜杠写成 `\\`。右方括号后的第一个空格负责分隔，余下的内容交给远端。每次请求是一行 UTF-8，最多 16 KiB。

这个预览版使用直连和密钥登录。服务器主机密钥从 Windows OpenSSH 的记录中读取。若想给 Portis 单独准备一份 `known_hosts`，请把它放在 `%LOCALAPPDATA%\Portis`，然后重启桌面端。Portis 用你存下的地址、端口和用户名连接。目前支持的是直连，SSH 配置别名、`ProxyJump` 和端口转发留待后续。

一次处理一个请求。请在两分钟内确认，确认后命令有两分钟运行时间。标准输出和标准错误各返回前 8 KiB，截断时会标出来。取消会关闭本机 SSH 连接。远端已经启动的进程有可能继续运行。

## 从源码构建

在 Windows x64 上准备 Go 1.25 或更新版本、Node.js 22、Windows 自带的 .NET Framework 4.x 编译器，以及供 WiX 使用的 x64 .NET 6 或更新运行时。构建时会核对 Noto Sans SC 字体和固定版本的 WiX 工具包。

```powershell
go test ./...
.\scripts\build-windows.ps1
.\scripts\test-windows-packages.ps1
```

`dist/` 中会生成便携版 ZIP、MSI 和 `SHA256SUMS.txt`。请在尚未用 MSI 安装 Portis 的 Windows 账户下运行打包测试。测试会在临时目录中安装并卸载。

发布标签与 [VERSION](./VERSION) 一致。`X.X.X` 的每段为 0–999，分别对应大版本更新、新功能、修复与迭代。

## 许可证

[GNU Affero 通用公共许可证 3.0 版](./LICENSE)（仅此版本，`AGPL-3.0-only`）。[随包组件与字体许可](./THIRD-PARTY.md)

[![GitHub Readme Stats 提供的 Portis 仓库数据](https://github-readme-stats.vercel.app/api/pin/?username=ai-doubao&repo=Portis-Go&show_owner=true&theme=graywhite)](https://github.com/ai-doubao/Portis-Go)
