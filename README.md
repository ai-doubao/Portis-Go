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

Here's what I'd rather have it send:

```text
[remote ssh][dev01] pwd
```

For now, Portis can show what it reads from that line. Try it from the repository root with Go 1.25 or newer:

```powershell
go run ./cmd/portis preview '[remote ssh][dev01] pwd'
```

```json
{"host":"dev01","command":"pwd"}
```

`dev01` is an alias, not a DNS name. For a name with spaces and punctuation, try `[remote ssh][研发 / Dev #01] pwd`. Inside the alias, write `\]` for `]` and `\\` for `\`. The first space after the closing bracket is the separator; the rest is the command, as written.

A tool can also call `portis preview` without an argument. Write one UTF-8 request to stdin and close it. The request is limited to 16 KiB; a final LF or CRLF is optional and doesn't count. On success, stdout contains one JSON line. Bad input exits `2`; I/O errors exit `1`.

Preview stops at parsing. It doesn't look up the host or open SSH, and the skill isn't ready to install yet.

## Where `pwd` will go

The skill shows the agent how to make the call. The host adapter passes that tool call to Portis. A line that looks like a request in a chat message, file, or SSH output is still just text.

```mermaid
flowchart LR
    Agent["Coding agent<br/>Portis skill"] --> Adapter["Host tool adapter"]
    Adapter --> Client["Portis Go client<br/>Check pairing and approval"]
    Client --> SSH["Windows OpenSSH"]
    SSH --> Host["Linux host"]
```

After approval, the Go client starts Windows OpenSSH directly. The agent gets stdout, stderr, and the exit code back through the adapter. There's no local script to write first.

## Who gets to send a command?

The plan is to pair each adapter on this PC with `/portis setup`. You pick the hosts it can use and can revoke that pairing without changing any SSH keys. The pairing credential is separate from the SSH credentials.

By default, you'd see the destination and the exact command and approve it here before it goes anywhere. Pairing checks access; it doesn't isolate other apps running as your Windows user.

That gives the desktop app two things to show: saved hosts and requests to review. Think black, white, and gray on a Swiss grid, set in HarmonyOS Sans.

## License

[GNU Affero General Public License v3.0 only](./LICENSE) (`AGPL-3.0-only`).

[![Portis repository metrics from GitHub Readme Stats](https://github-readme-stats.vercel.app/api/pin/?username=ai-doubao&repo=Portis-Go&show_owner=true&theme=graywhite)](https://github.com/ai-doubao/Portis-Go)
