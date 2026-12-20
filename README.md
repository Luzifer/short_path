# short_path

Keep deep directory paths from taking over your shell prompt. `short_path`
prints the current directory with your home directory displayed as `~` and
abbreviates earlier path components to their first character. By default, it
keeps the last two components in full.

| Current directory | Prompt path |
| --- | --- |
| `/home/luzifer/workspaces/private/go/src/github.com/Luzifer/short_path` | `~/w/p/g/s/g/Luzifer/short_path` |

## Install

From a local checkout, with Go 1.27.5 or later installed:

```sh
go install .
```

Make sure your Go binary directory is on `PATH`. This is `$GOBIN` when set,
or `$(go env GOPATH)/bin` for the default single workspace.

## Usage

Run `short_path` in the directory you want to display. Use `-e` to change how
many trailing components stay in full:

```sh
short_path       # ~/w/p/g/s/g/Luzifer/short_path
short_path -e 3  # ~/w/p/g/s/github.com/Luzifer/short_path
```

| Option | Description |
| --- | --- |
| `-e`, `--expanded-segments` | Number of trailing components to keep in full. Defaults to `2`. |
| `--log-level` | Logging verbosity. Defaults to `info`. |
| `--version` | Print the version and exit. |

## Bash prompt

Add this to `~/.bashrc` to show the shortened path in each prompt:

```bash
PS1='\u@\h:$(short_path)\$ '
```

The single quotes let Bash run `short_path` each time it displays the prompt,
so the path updates when you change directories.
