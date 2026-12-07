# Setup

Do this before the training starts, not during it. Twenty minutes, and the check
at the end tells you whether it worked.

Three things are required: **Go 1.26 or newer, the Claude Code CLI and Git.** An
editor and Docker are optional. There is no build tool to install and no
third-party module to download — the Go toolchain does it all.

Without Go there is a fallback that runs the build in a container — see
[Docker](#docker--optional) — but it is slower and needs one extra line in your
`AGENTS.md`.

## Go — required

Install it from <https://go.dev/dl/>, or with your package manager:

**Windows:**

```powershell
winget install GoLang.Go
```

**macOS:**

```bash
brew install go
```

Open a new terminal afterwards, so that `go` is on the `PATH`. Then:

```bash
go version
```

Expected: `go version go1.26` or newer. The project needs 1.26; with an older
version, Go tries to download a newer toolchain on its own, which may fail behind
a corporate proxy.

## Editor — optional

Only if you would rather work in an editor than in the terminal. Either works:

- **VS Code** with the official Go extension. On first open it offers to install
  its tools (`gopls` and others) — accept.
- **GoLand**, or IntelliJ IDEA Ultimate with the Go plugin.

## Claude Code CLI — required

The native installer is the recommended way — it keeps itself up to date in the
background. No Node.js needed.

**Windows PowerShell:**

```powershell
irm https://claude.ai/install.ps1 | iex
```

**macOS, Linux, WSL:**

```bash
curl -fsSL https://claude.ai/install.sh | bash
```

**With Homebrew instead:**

```bash
brew install --cask claude-code
```

Homebrew does not auto-update — `brew upgrade claude-code` when you want a newer
version.

Then check it and sign in. Starting `claude` opens a browser for the login:

```bash
claude --version
claude
```

Needs a Pro, Max, Team or Enterprise account; the free plan does not include
Claude Code. If something looks wrong, `claude doctor` prints diagnostics without
starting a session.

On native Windows, install [Git for Windows](https://git-scm.com/downloads/win) as
well — with it Claude Code uses Git Bash for shell commands, without it PowerShell.

Documentation: <https://code.claude.com/docs/en/setup>

## Git — required

For cloning the repository and for the branch you work on. Any version.

```bash
git --version
```

## Docker — optional

For running the service in a container. Docker Desktop brings both parts.

```bash
docker --version
docker compose version
```

The commands you need:

```bash
docker compose up --build          # start the service, rebuilding the image
docker compose up                  # start it again later, no rebuild
docker compose down                # stop it and remove the containers
docker compose run --rm verify     # run the full build in a container
docker compose down -v             # the above, plus wipe the build cache
```

`up` serves the API on <http://localhost:8080> exactly as a local start does. Stop
it with `Ctrl+C` or `docker compose down` from another terminal.

The image build behind `up --build` skips the tests, so it is no substitute for
the build itself.

### If you cannot install Go

There is a second service that runs the build in a container:

```bash
docker compose run --rm verify
```

Same result as `go run ./cmd/verify`, no local Go needed. `--rm` deletes the
container afterwards; the build cache survives in a named volume, so only the
first run is slow. `docker compose down -v` clears that cache if you ever need
to.

Two things to know before you rely on it. It is slower than a local build,
especially on Windows, where the sources are read across a bind mount. And
Claude Code runs on your machine, not in the container — when it writes tests
and wants to run them, it will reach for `go test` unless your `AGENTS.md` tells
it to use this command instead.

A local Go is the smoother path. Use this one only if you have no choice.

## The check

```bash
go run ./cmd/verify
```

Expected: `Tests run: 13, Failures: 0, Skipped: 0` and `VERIFY SUCCESS`. The
first run takes a little longer because Go compiles the standard library into its
cache; every run after that takes seconds.

Then start the service and open <http://localhost:8080>:

```bash
go run .
```

## When it does not work

**`go: command not found`** or **`go` is not recognized** — the terminal was
opened before the install. Open a new one.

**`go: go.mod requires go >= 1.26`** or a hanging toolchain download — your Go is
too old. Install a current one.

**Port 8080 is already in use** — start it somewhere else:

```bash
PORT=8081 go run .                 # bash, zsh
$env:PORT=8081; go run .           # Windows PowerShell
```

With Docker, change the left half of the port mapping in `compose.yaml`.

**The page at `http://localhost:8080` stays blank** — the Swagger UI loads from
`unpkg.com`. If a proxy blocks it, the API still works; call it with curl, or
read the OpenAPI document at `/v3/api-docs`.
