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

That's the interface I want to build. The Go CLI starts, but it only prints help for now. With Go 1.25 or newer, run this from the repository root:

```powershell
go run ./cmd/portis --help
```

You should see `Usage:`. No SSH connection is made, and there's no skill to install yet.

`[remote ssh]` selects the tool. `dev01` is just what I call that host in Portis; `[remote ssh][研发 / Dev #01] pwd` works as an example too. Portis looks up the name locally. Linux gets the command after the brackets.

## Where `pwd` goes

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
