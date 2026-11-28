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

Portis 想省掉的是前面那几轮。让 AI 只交这一行：

```text
[remote ssh][dev01] pwd
```

上面是接口草案。Go 命令行程序现在可以启动，目前只有帮助页。用 Go 1.25 或更新版本，在仓库根目录运行：

```powershell
go run ./cmd/portis --help
```

你会看到 `Usage:`。这一步只显示帮助，不连接 SSH；Skill 还没有可安装版本。

`[remote ssh]` 选中远程工具。`dev01` 是你给主机起的名字，也可以写成 `[remote ssh][研发 / Dev #01] pwd`。Portis 在本地查主机，两对方括号后面的 `pwd` 才是交给 Linux 的命令。

## 这一行怎么到 Linux

Skill 告诉 AI 请求怎么写，宿主适配器才负责把工具调用交给 Portis。同样的一行出现在聊天、文件或服务器输出里，仍然只是一行文字。

```mermaid
flowchart LR
    Agent["编码代理<br/>Portis Skill"] --> Adapter["宿主工具适配器"]
    Adapter --> Client["Portis Go 客户端<br/>检查配对和执行确认"]
    Client --> SSH["Windows OpenSSH"]
    SSH --> Host["Linux 主机"]
```

确认后，Go 客户端直接启动 Windows OpenSSH。本机少写一份脚本，标准输出、标准错误和退出码照常经适配器返回给 AI。

## 发送前，请核对主机和命令

计划用 `/portis setup` 在本机给适配器配对。配对用自己的凭据，和 SSH 凭据分开。你选它可以用哪些主机，撤销配对时不用换 SSH 密钥。

默认会显示目标和完整命令，在本机确认后才发送。配对只检查访问权限，不隔离以同一 Windows 用户身份运行的其他程序。

桌面端先给主机列表和确认界面留位置。黑、白、灰，瑞士网格，字体用 HarmonyOS Sans。

## 许可证

[GNU Affero 通用公共许可证 3.0 版](./LICENSE)（仅此版本，`AGPL-3.0-only`）。

[![GitHub Readme Stats 提供的 Portis 仓库数据](https://github-readme-stats.vercel.app/api/pin/?username=ai-doubao&repo=Portis-Go&show_owner=true&theme=graywhite)](https://github.com/ai-doubao/Portis-Go)
