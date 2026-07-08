# corral

Wrangler profile switcher - manage multiple Cloudflare accounts and switch between them

## Why

If you work across more than one Cloudflare account, Wrangler only keeps one active session at a time. **corral** stores each account as a named profile and swaps the active Wrangler credentials when you switch.

## July 2026 Update
As of 2nd July 2026, cloudflare wrangler natively supports profiles:
https://developers.cloudflare.com/changelog/post/2026-07-02-wrangler-auth-profiles/

## Install

Requires Go 1.24+.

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
# Add a profile (OAuth login, then saves credentials)
corral add

# Switch profiles (interactive fuzzy picker)
corral use
# or simply
corral

# Switch directly when the match is unique
corral use work

# See what profile is active
corral which
```

## Commands

| Command                | Description                                                         |
| ---------------------- | ------------------------------------------------------------------- |
| `corral`               | Same as `corral use` — interactive profile picker                   |
| `corral use [<query>]` | Switch profile; fuzzy-filters when a query is given                 |
| `corral add`           | Add a profile via Cloudflare OAuth login                            |
| `corral ls`            | List all profiles (alias: `list`)                                   |
| `corral rm <name>`     | Remove a profile (alias: `remove`)                                  |
| `corral which`         | Show the active profile                                             |
| `corral prompt`        | Print the active profile name (for shell prompts; hidden from help) |

### Flags

**`corral use`**

- `--reauth` — force a fresh Cloudflare login instead of reusing cached credentials
- `--browser <app>` — browser to open the login flow in (macOS only)

**`corral add`**

- `--browser <app>` — browser to open the login flow in (macOS only)

## How it works

Each profile stores a snapshot of Wrangler's credentials file. When you switch, corral copies the chosen profile into `~/.wrangler/config/default.toml`.

corral handles OAuth login and session verification natively — no Wrangler or Node.js install required for profile management. When you run `wrangler deploy`, `wrangler dev`, etc., Wrangler reads the credentials corral wrote.

On switch, corral checks whether the session is still valid. If credentials are missing or expired, it re-runs OAuth login automatically. Re-authentication is tied to the profile's stored Cloudflare account — logging in as a different account is rejected so profiles don't silently drift.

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
