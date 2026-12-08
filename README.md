# Aliasly

A simple, cross-platform CLI tool for managing command aliases. Type less, do more.

```bash
# Instead of this:
git commit -am "fix login bug"

# Just type:
gc "fix login bug"
```

## Features

- **No prefix needed** - Use `gs` directly, not `al gs` (shell integration)
- **Simple aliasing** - Map short names to long commands
- **Parameterized commands** - Use `{{param}}` placeholders for dynamic values
- **Web-based configuration** - Visual UI for managing aliases (`al config`)
- **Interactive CLI** - Add aliases through guided prompts (`al add`)
- **Import/Export** - Backup and restore, or bring in your shell aliases (`al import --shell`)
- **Profiles and Git sync** - Separate sets, kept in your own repository
- **Ready for AI agents** - `al agent` and `al list --json`
- **Find and preview** - Search with `al`, check with `al show`
- **Cross-platform** - Works on macOS and Linux
- **Single binary** - No dependencies, just one executable

## Installation

### Quick Install (Recommended)

**macOS / Linux:**
```bash
curl -fsSL https://raw.githubusercontent.com/Eganathan/aliasly/refs/heads/master/scripts/install.sh | bash
```

### Download Binary

Download the latest release for your platform from [Releases](https://github.com/Eganathan/aliasly/releases):

| Platform | Download |
|----------|----------|
| macOS (Apple Silicon) | [al-darwin-arm64.zip](https://github.com/Eganathan/aliasly/releases/latest/download/al-darwin-arm64.zip) |
| macOS (Intel) | [al-darwin-amd64.zip](https://github.com/Eganathan/aliasly/releases/latest/download/al-darwin-amd64.zip) |
| Linux (x86_64) | [al-linux-amd64.tar.gz](https://github.com/Eganathan/aliasly/releases/latest/download/al-linux-amd64.tar.gz) |
| Linux (ARM64) | [al-linux-arm64.tar.gz](https://github.com/Eganathan/aliasly/releases/latest/download/al-linux-arm64.tar.gz) |

Then:
```bash
# macOS
unzip al-darwin-*.zip
sudo mv al-darwin-* /usr/local/bin/al

# Linux
tar -xzf al-linux-*.tar.gz
sudo mv al-linux-* /usr/local/bin/al
```

### Build from Source

Requires [Go 1.24+](https://go.dev/dl/)

```bash
git clone https://github.com/Eganathan/aliasly.git
cd aliasly
go build -o al .
sudo mv al /usr/local/bin/
```

## Quick Start

After installation, aliases work directly without any prefix:

```bash
# Use aliases directly (no 'al' prefix needed!)
gs                       # runs: git status
gc "fix bug"             # runs: git commit -am "fix bug"
gp                       # runs: git push origin main

# Management commands use 'al':
al list                  # List all aliases
al add                   # Add a new alias
al config                # Open web UI
al remove myalias        # Remove an alias
```

## Finding and checking commands

```bash
al                        # in a terminal: search your aliases and run one
al show gp feature-x      # print the command without running it
```

## Bring in your existing aliases

```bash
al import --shell            # reads your shell config files, shows what it found, asks
al import --shell -p work    # into a profile
```

The files are only read. Aliases that change the current shell, such as `cd`, are left as they are.

## AI agents

```bash
al agent --write CLAUDE.md   # or AGENTS.md: tells the agent how to use your aliases
al list --brief              # one line per alias, cheap for an agent to read
al list --json               # the same with every detail
```

An alias named like an Aliasly command (`sync`, `ls`) runs when you type its name on its own; `al <name>` runs the command.

An alias can run any command, so do not auto-approve `al *` in your agent's permission settings. Approve the specific aliases you trust.

## Profiles and Git sync

Your default aliases are always loaded. A profile adds a second set on top, and wins when both use a name.

```bash
al profile new work       # create (add --copy to start from your defaults)
al add -p work            # add an alias to it
al use work               # switch; "al use default" switches back
al profile                # list, * marks the one in use
```

To keep profiles in your own git repository (private is a good idea):

```bash
al source add git@github.com:you/aliases.git
al push                   # publish your profiles
al sync                   # on another computer: review, then apply (--check only looks)
```

Only profiles are published, never your default aliases. Nothing is synced automatically. Removing a profile is shared like any other change, after the same review. The file format is in [docs/profile-spec.md](docs/profile-spec.md).

## Usage

Aliases you add or remove show up in open terminals at the next prompt (in zsh, at once).

Values you pass are treated as text, never as shell code, and extra arguments are added to the end of the command (`al gs -s` runs `git status -s`). A parameter that must split into several words can set `raw: true` in the config file. Commands that read their input a second time (`eval`, `sh -c`, `ssh`) still need care.

### Running Aliases

```bash
al <alias-name> [parameters...]
```

**Examples:**
```bash
al gs                     # Simple alias
al gc "commit message"    # With required parameter
al gp feature-branch      # With optional parameter
al gp                     # Uses default value for optional param
```

### Managing Aliases

| Command | Description |
|---------|-------------|
| `al list` | List all configured aliases |
| `al add` | Add a new alias interactively |
| `al remove <name>` | Remove an existing alias |
| `al config` | Open web UI for visual management |

### Backup & Restore

| Command | Description |
|---------|-------------|
| `al export` | Print config to terminal |
| `al export backup.yaml` | Save config to file |
| `al import backup.yaml` | Merge aliases from file (adds new ones) |
| `al import backup.yaml --replace` | Replace entire config from file |

**Examples:**
```bash
# Create a backup
al export > ~/aliasly-backup.yaml

# Restore/merge from backup (adds new aliases, skips existing)
al import ~/aliasly-backup.yaml

# Completely replace config
al import ~/aliasly-backup.yaml --replace
```

### Command Flags

```bash
al --help       # Show help
al -v           # Show version (also: al version, al --version)
al update       # Install the latest release (--check to only look)
al feedback     # Report a bug on GitHub (--idea to suggest something)
```

## Configuration

Configuration is stored in `~/.config/aliasly/config.yaml`

### Config File Format

```yaml
version: 1
settings:
  shell: /bin/bash    # Shell to use for commands
  verbose: false      # Print commands before running

aliases:
  # Simple alias (no parameters)
  - name: gs
    command: git status
    description: Show git status

  # Alias with required parameter
  - name: gc
    command: git commit -am "{{message}}"
    description: Git commit with message
    params:
      - name: message
        description: Commit message
        required: true

  # Alias with optional parameter and default value
  - name: gp
    command: git push origin {{branch}}
    description: Push to remote branch
    params:
      - name: branch
        description: Branch name
        required: false
        default: main
```

### Parameter Syntax

Use `{{paramName}}` in your command to define parameters:

```yaml
- name: deploy
  command: ./deploy.sh {{env}} --version={{version}}
  params:
    - name: env
      required: true
    - name: version
      required: false
      default: latest
```

Usage: `al deploy production` or `al deploy staging v1.2.3`

### Config Location

The config file location follows XDG standards:

| Priority | Location |
|----------|----------|
| 1 | `$ALIASLY_CONFIG_DIR/config.yaml` |
| 2 | `$XDG_CONFIG_HOME/aliasly/config.yaml` |
| 3 | `~/.config/aliasly/config.yaml` (default) |

## Web Configuration UI

Run `al config` to open a browser-based interface for managing aliases:

- View all aliases at a glance
- Add new aliases with a form
- Edit existing aliases
- Delete aliases with confirmation
- Auto-detects parameters from `{{placeholders}}`
- Create and switch profiles

The web server runs locally on a random port and shuts down when you press `Ctrl+C`.

## Example Aliases

Here are some useful aliases to get you started:

```yaml
aliases:
  # Git shortcuts
  - name: gs
    command: git status
  - name: gd
    command: git diff
  - name: gl
    command: git log --oneline -20
  - name: gc
    command: git commit -am "{{message}}"
    params:
      - name: message
        required: true
  - name: gp
    command: git push origin {{branch}}
    params:
      - name: branch
        default: main
  - name: gco
    command: git checkout {{branch}}
    params:
      - name: branch
        required: true

  # Docker shortcuts
  - name: dps
    command: docker ps
  - name: dex
    command: docker exec -it {{container}} {{cmd}}
    params:
      - name: container
        required: true
      - name: cmd
        default: bash

  # Development
  - name: serve
    command: python -m http.server {{port}}
    params:
      - name: port
        default: "8000"

  # System
  - name: ports
    command: lsof -i -P -n | grep LISTEN
```

## Shell Completion

Generate shell completion scripts for tab-completion:

```bash
# Bash
al completion bash > /etc/bash_completion.d/al

# Zsh (add to ~/.zshrc)
al completion zsh > "${fpath[1]}/_al"

# Fish
al completion fish > ~/.config/fish/completions/al.fish
```

## Building Releases

To build binaries for all platforms:

```bash
./scripts/build.sh
```

To publish a release, update the version in `cmd/root.go`, `scripts/build.sh` and `scripts/install.sh`, then push a tag such as `v0.4.0`. GitHub Actions tests, builds and publishes it with checksums.

The build creates binaries in the `dist/` folder for:
- macOS (Intel & Apple Silicon)
- Linux (x86_64 & ARM64)

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

Apache License 2.0 - see [LICENSE](LICENSE) for details.
