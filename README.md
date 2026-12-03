# peek

A lightweight TUI for reading command output with vim keybindings.

Built with [goeditor](https://github.com/ionut-t/goeditor).

## Install

```sh
go install github.com/ionut-t/peek@latest
```

## Usage

```sh
go build ./... 2>&1 | peek
git diff | peek
curl -s https://api.example.com/items | peek
docker compose logs -f postgres |& peek
peek < config.yaml
```

Use `2>&1 |` or `|&` to include errors; a plain `|` only carries stdout.

peek detects JSON, diffs, logs, markdown and more. Override with
`--lang <name>` (`yaml`, `go`, `log`, `text`, …).

Output that keeps coming is followed like `less +F`; move up to stop, `G` to
resume.

## Keybindings

Vim motions, search and visual mode all work.

| Key          | Action                             |
| ------------ | ---------------------------------- |
| `gx`         | open the http(s) link under cursor |
| `:w <file>`  | save to a file                     |
| `:wq <file>` | save and exit                      |
| `:q`         | exit (never asks to save)          |
| `ctrl+l`     | redraw the screen                  |
