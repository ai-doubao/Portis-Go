<h1 align="center">
  <img src="./assets/portis-hero.svg" alt="Portis — an SSH command from Windows to Linux" />
</h1>

<p align="center">
  English · <a href="./README.zh-CN.md" lang="zh-CN">简体中文</a>
</p>

<p align="center">
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-AGPL--3.0--only-171717?style=flat-square" alt="License: AGPL-3.0-only" /></a>
  <a href="https://github.com/ai-doubao/Portis-Go/issues"><img src="https://img.shields.io/github/issues/ai-doubao/Portis-Go?style=flat-square&amp;color=525252" alt="Open issues" /></a>
</p>

Say I ask the agent to run `pwd` on a Linux box. It writes a PowerShell script, gets the quotes wrong, and takes another pass. All that to send three letters over SSH.

With Portis, the agent sends this to one tool.

```text
[remote ssh][dev01] pwd
```

## Install or unpack on Windows x64

- **Installer (`.msi`).** Double-click the MSI and choose **Quick install** to use `%LOCALAPPDATA%\Programs\Portis`. Choose **Change folder** to use another directory. Open Portis from the completion page or the Start menu. Windows Settings lists Portis under **Installed apps** for uninstalling.
- **Portable ZIP.** Extract the ZIP wherever you want to keep Portis, then run `Portis Desktop.exe` from that folder. [Download both packages and SHA-256 checksums](https://github.com/ai-doubao/Portis-Go/releases)

Both packages use the current Windows account's settings in `%LOCALAPPDATA%\Portis`. Portis Desktop needs Microsoft Edge WebView2 Runtime and the Windows OpenSSH Client. The Windows packages are unsigned.

1. Connect to your Linux host once with regular `ssh`. Check the host key before accepting it and make sure key-based login works. Portis uses the saved host key and either your SSH agent, a default key, or the key file you pick.
2. In Portis Desktop, add the host with its address, port, and Linux username. Give it an alias such as `dev01`.
3. In **Adapters**, pair a new adapter with that host. Run `portis.exe setup` from the folder containing `portis.exe` and paste the key at the prompt.

Try the request from PowerShell in that folder with the desktop window open.

```powershell
.\portis.exe request '[remote ssh][dev01] pwd'
```

Check the destination and command in Portis, then approve. The CLI prints JSON with `status`, `result.stdout`, `result.stderr`, and `result.exitCode`. `pwd` should return the remote login directory. For a quick syntax check, use `preview` in place of `request`.

## Connect a coding agent

Point your agent's MCP stdio configuration at `portis.exe` with `mcp` as the argument. For Codex, this is the entry in `~/.codex/config.toml`. Use the full path to the installed or extracted executable.

```toml
[mcp_servers.portis]
command = 'C:\Tools\Portis\portis.exe'
args = ['mcp']
tool_timeout_sec = 255
```

Copy the [Portis skill](./skills/portis/SKILL.md) directory to the agent's skills folder, such as `~/.agents/skills/` for Codex. Restart the agent after saving its configuration. On the next request, tell it which Portis alias to use. `list_hosts` lists the aliases for the current pairing and `remote_ssh` takes the line above. Use `portis.exe setup work` and `mcp work` if you want a separate pairing profile called `work`.

```mermaid
flowchart LR
    Agent["Coding agent<br/>Portis skill"] --> MCP["Portis MCP stdio"]
    MCP --> Desktop["Portis Desktop<br/>Review command"]
    Desktop --> SSH["Windows OpenSSH"]
    SSH --> Linux["Linux host"]
```

## What Portis checks

Pick the hosts each adapter can use. Portis stores the adapter key with Windows DPAPI and displays the full command and destination before each run. A line in a chat message, file, or SSH output is just text. Revoking a pairing stops new requests and cancels any request from that adapter still open in Portis. Apps running as your Windows user share that user's permissions.

An alias can contain spaces, Chinese characters, and punctuation. For example, `[remote ssh][研发 / Dev #01] pwd`. Within the alias, write `\]` for `]` and `\\` for `\`. The first space after the closing bracket separates the command. A request is one UTF-8 line of up to 16 KiB.

This preview uses a direct, noninteractive connection. It reads saved host keys from Windows OpenSSH. You can put a separate `known_hosts` file in `%LOCALAPPDATA%\Portis` and restart the desktop to use that file instead. Portis takes its address, port, and login from the host you saved, so SSH config aliases, `ProxyJump`, and port forwarding are outside this version.

There is one active request at a time. You have up to two minutes to approve it, then the command has up to two minutes to finish. Portis returns the first 8 KiB of each output stream and marks truncated output. Cancelling closes the local SSH connection. A process already started on the remote host can continue there.

## Build from source

On Windows x64, use Go 1.25+, Node.js 22, the Windows .NET Framework 4.x compiler, and an x64 .NET 6 or newer runtime for WiX. The build verifies the Noto Sans SC font and pinned WiX inputs before use.

```powershell
go test ./...
.\scripts\build-windows.ps1
.\scripts\test-windows-packages.ps1
```

The build writes the Portable ZIP, MSI, and `SHA256SUMS.txt` to `dist/`. Run the package test in a Windows profile without an existing Portis MSI installation. It installs and uninstalls in a temporary directory.

The release tag matches [VERSION](./VERSION). Each part of `X.X.X` is 0–999. The first part is for major updates, the second for new features, and the third for fixes and iterations.

## License

[GNU Affero General Public License v3.0 only](./LICENSE) (`AGPL-3.0-only`). [Bundled components and font terms](./THIRD-PARTY.md)

[![Portis repository metrics from GitHub Readme Stats](https://github-readme-stats.vercel.app/api/pin/?username=ai-doubao&repo=Portis-Go&show_owner=true&theme=graywhite)](https://github.com/ai-doubao/Portis-Go)
