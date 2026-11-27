# 🔑 gmp

[![CI](https://github.com/cumulus13/gmp/actions/workflows/ci.yml/badge.svg)](https://github.com/cumulus13/gmp/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/cumulus13/gmp)](https://github.com/cumulus13/gmp/releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Quick access to the Gmail **app passwords** stored in your [gmtui](https://github.com/cumulus13/gmtui) config.
Copy a password to the clipboard with one short command, or inspect an account section in color.

Single static binary, no runtime dependencies, works on Windows, Linux and macOS.

## Features

- 📋 **Copy** an app password to the clipboard: `gmp cum*`
- 🎨 **Inspect** an account section with a different color + emoji per value: `gmp i cum*`
- 🧹 **Auto-clear** the clipboard after 30 s (only if it still contains the password)
- 🔎 Glob / substring matching on account name and e-mail, with an interactive picker when ambiguous
- 📚 **Multiple gmtui config files** (wildcards and `~` supported) via a `~/.gmp/config.toml`
- 🛟 **Forgiving parser**: stray garbage lines (e.g. leftover ANSI codes) don't break reading, they are flagged
- ✅ Validation hints: bad e-mail, port, hex color, masked (`****`) or odd-length passwords
- 🙈 Passwords are masked in `gmp i` (including commented-out ones) unless you pass `--reveal`

## Install

**With Go**

```sh
go install github.com/cumulus13/gmp/cmd/gmp@latest
```

**Prebuilt binaries** — download from the [Releases](https://github.com/cumulus13/gmp/releases) page and put
`gmp` (or `gmp.exe`) somewhere on your `PATH`.

**From source**

```sh
git clone https://github.com/cumulus13/gmp
cd gmp
make build        # or: go build -o gmp ./cmd/gmp
```

Requires Go 1.21+. The clipboard uses native tools: `clip`/PowerShell on Windows, `pbcopy` on macOS,
and `wl-copy`, `xclip` or `xsel` on Linux.

## Quick start

```sh
gmp init                 # creates ~/.gmp/config.toml pointing at ~/.gmtui/config.toml
gmp ls                   # list accounts
gmp cum*                 # copy cumulus13's app password
gmp i cum*               # show the account section
```

> In bash/zsh quote the pattern (`gmp 'cum*'`) so the shell doesn't expand it. PowerShell doesn't need quotes.

## Usage

| Command | Description |
|---|---|
| `gmp <pattern>` | Copy the app password to the clipboard |
| `gmp get <pattern>` | Same, but safe if an account is named like a command (`list`, `show`, …) |
| `gmp i [pattern...]` | Show account section(s); all accounts if no pattern |
| `gmp ls [pattern...]` | Compact account list |
| `gmp config` / `gmp show` | Show gmp settings and the gmtui files in use |
| `gmp config path` / `gmp path` | Print settings + gmtui config paths (plain paths when piped) |
| `gmp config init [file...]` / `gmp init` | Create `~/.gmp/config.toml` |
| `gmp config add <file...>` | Add gmtui config file(s) |
| `gmp config rm <number\|path>` | Remove a gmtui config file |
| `gmp config set clear_after <sec>` | Clipboard auto-clear delay (`0` disables) |

### Options

| Option | Description |
|---|---|
| `-f, --config <file>` | Use this gmtui config file (repeatable, or comma separated) |
| `-r, --reveal` | Show real passwords in `gmp i` |
| `-n, --nospace` | Strip spaces from the app password when copying |
| `-c, --clear <sec>` | Override clipboard auto-clear (`0` = off) |
| `--force` | Overwrite existing settings on `init` |
| `--no-color` | Disable colors (`NO_COLOR` is honored too) |
| `-h`, `-V` | Help / version |

### Pattern matching

A pattern is compared case-insensitively with the account **name**, the **e-mail** and the e-mail **local part**.

- With wildcards (`*`, `?`, `[...]`) it is a glob: `cum*`, `*13`, `*@gmail.com`
- Without wildcards it is a substring match: `licf`
- An exact match wins over partial matches
- If several accounts still match, `gmp` shows a numbered picker (or exits with code 2 when not interactive)

## Configuration

### Which gmtui files are read

In order of priority:

1. `--config <file>` (repeatable)
2. `$GMP_CONFIG` (paths separated by `,` or `;`)
3. `files` in `~/.gmp/config.toml`
4. `~/.gmtui/config.toml`

### `~/.gmp/config.toml`

```toml
# gmtui config files to read; multiple files, wildcards and ~ are supported
files = [
  'C:\Users\Admin\.gmtui\config.toml',
  'D:\backup\gmtui-*.toml',
]

# clear the clipboard N seconds after copying (0 = disabled)
clear_after = 30
```

### gmtui account format

`gmp` reads the `[[accounts]]` sections of the gmtui config:

```toml
[[accounts]]
email     = "someone@gmail.com"
password  = "abcd efgh ijkl mnop"   # Gmail app password
name      = "someone"
imap_host = "imap.gmail.com"
imap_port = 993
smtp_host = "smtp.gmail.com"
smtp_port = 587
color     = "#00FFFF"
```

## Security notes

- App passwords are stored in plain text by gmtui — protect the file (`chmod 600` on Unix, NTFS permissions on Windows).
- Auto-clear removes the password from the clipboard, but **Windows Clipboard History (Win+V)** and clipboard
  managers may keep their own copy. Disable them if that matters to you.
- The background cleaner never receives the password; it only gets a SHA-256 hash to compare against the clipboard.
- Never paste real app passwords into issues, chats or commit them. If one leaks, revoke it at
  <https://myaccount.google.com/apppasswords>.

## Development

```sh
make test     # go test ./... -v
make vet      # go vet ./...
make fmt      # gofmt -w .
make build    # build ./gmp with version info
```

Layout:

```
cmd/gmp/            CLI (argument parsing, commands)
internal/tomlite/   forgiving TOML-subset parser
internal/config/    gmp settings, config resolution, accounts + matching
internal/clip/      clipboard access and delayed auto-clear
internal/ui/        colors, emoji messages, terminal setup
```

### Releasing

Tag a version and push it — the `Release` workflow builds archives for Linux, macOS and Windows
(amd64 + arm64) with [GoReleaser](https://goreleaser.com) and publishes them to GitHub Releases:

```sh
git tag v1.0.0
git push origin v1.0.0
```

## License

[MIT](LICENSE)

## 👤 Author
        
[Hadi Cahyadi](mailto:cumulus13@gmail.com)
    

[![Buy Me a Coffee](https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png)](https://www.buymeacoffee.com/cumulus13)

[![Donate via Ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/cumulus13)
 
[Support me on Patreon](https://www.patreon.com/cumulus13)