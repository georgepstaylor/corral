# corral

Wrangler profile switcher - manage multiple Cloudflare accounts and switch between them

## Why

If you work across more than one Cloudflare account, Wrangler only keeps one active session at a time. **corral** stores each account as a named profile and swaps the active Wrangler credentials when you switch.

## Install

Requires Go 1.26+ and [Wrangler](https://developers.cloudflare.com/workers/wrangler/) on your `PATH` (or a local project install).

```bash
go install github.com/georgetaylor/corral@latest
```

Or clone and install locally:

```bash
git clone https://github.com/georgetaylor/corral.git
cd corral
make install
```

This installs `corral` to `~/.local/bin/corral`. Make sure that directory is on your `PATH`.

## Quick start

```bash
# Add a profile (runs wrangler login, then saves credentials)
corral add

# Switch profiles (interactive fuzzy picker)
corral use
# or simply
corral

# Switch directly when the match is unique
corral use work

# See what's active
corral which
```

## Commands

| Command                | Description                                                         |
| ---------------------- | ------------------------------------------------------------------- |
| `corral`               | Same as `corral use` — interactive profile picker                   |
| `corral use [<query>]` | Switch profile; fuzzy-filters when a query is given                 |
| `corral add`           | Add a profile via `wrangler login`                                  |
| `corral ls`            | List all profiles (alias: `list`)                                   |
| `corral rm <name>`     | Remove a profile (alias: `remove`)                                  |
| `corral which`         | Show the active profile                                             |
| `corral prompt`        | Print the active profile name (for shell prompts; hidden from help) |

### Flags

**`corral use`**

- `--reauth` — force a fresh `wrangler login` instead of reusing cached credentials
- `--browser <app>` — browser to open the login flow in (macOS only)

**`corral add`**

- `--browser <app>` — browser to open the login flow in (macOS only)

## How it works

Each profile stores a snapshot of Wrangler's credentials file. When you switch, corral copies the chosen profile into `~/.wrangler/config/default.toml`.

On switch, corral checks whether the session is still valid. If credentials are missing or expired, it re-runs `wrangler login` automatically. Re-authentication is tied to the profile's stored Cloudflare account — logging in as a different account is rejected so profiles don't silently drift.

Config and profile files live under `~/.config/corral/`:

```
~/.config/corral/
├── config.json          # profile metadata (names, account IDs, browser prefs)
└── profiles/
    └── <name>.toml      # saved Wrangler credentials per profile
```

## Shell prompt

`corral prompt` prints the active profile name when run inside a Wrangler project (a directory containing `wrangler.toml` or `wrangler.jsonc`). Use it in your shell prompt to show which account you're on:

### Zsh

```bash
# zsh example
if CORRAL_PROFILE=$(corral prompt 2>/dev/null); then
  PROMPT="[$CORRAL_PROFILE] $PROMPT"
fi
```

### Starship prompt

```bash
[custom.corral]
command = "corral prompt"
when = "corral prompt"
format = "as [☁ $output](#FAAD3F)"
```

## Environment variables

| Variable              | Description                                                                                                                                   |
| --------------------- | --------------------------------------------------------------------------------------------------------------------------------------------- |
| `CORRAL_WRANGLER_BIN` | Override the Wrangler binary corral invokes (default: local project binary, then `wrangler` on `PATH`, then `npx wrangler` / `bunx wrangler`) |

```

```
