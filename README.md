# filesdiff

A terminal UI for comparing two directory trees. Walks both folders, matches files by relative path, and shows colored, syntax-highlighted line-level diffs for matching files. Apply changes from one side to the other, jump between hunks, open files in `$EDITOR`, filter by status, and more — all from the keyboard (or the mouse).

## Install

From inside the project directory:

```
go install ./cmd/filesdiff
```

This installs the binary to `$GOBIN` (or `$GOPATH/bin`, default `~/go/bin`). Make sure that directory is on your `PATH`:

```
export PATH="$HOME/go/bin:$PATH"
```

To update after pulling new commits, run `go install ./cmd/filesdiff` again — it rebuilds and replaces the binary.

To uninstall: `rm $(which filesdiff)`.

## Usage

```
filesdiff [folderA] [folderB]
```

- With both folders given: scans and opens the comparison immediately.
- With one or zero given: opens an interactive picker that prompts for the missing path(s).

CLI flags:

```
-version       print version and exit
-h, -help      show full help
```

## What you'll see

A bordered banner at the top with both folder paths, a file count, and aggregate `+adds -dels` across the whole comparison.

A list pane showing every file that has differences (identical files are hidden by default). Each row has a status icon, the relative path, and a per-file `+N -M` counter once its diff is computed.

A diff pane below showing the diff for the selected file with:

- **Syntax highlighting** by language (via [chroma](https://github.com/alecthomas/chroma)), Dracula theme.
- **Line numbers** in the gutter, with `A`/`B` labels indicating which file each line came from.
- **GitHub-style colored backgrounds** on `+` (green) and `-` (red) lines.
- **Intra-line highlighting** — when a delete and insert line are paired, the characters that *actually changed* get a brighter background and bold weight, so you see at a glance exactly what's different.
- **Hunk separators** (`···`) between non-contiguous changes.
- A header showing the resolved A and B paths for context.

A status bar at the bottom shows current focus, view mode, active toggles (status filter, context lines, ignore-whitespace), scroll percentage when focused on the diff, and key hints.

## Keys

### Navigation
| Key            | Action                                                 |
| -------------- | ------------------------------------------------------ |
| `↑` / `k`      | Previous file in list                                  |
| `↓` / `j`      | Next file in list                                      |
| `enter`        | Focus diff pane                                        |
| `esc`          | Focus list pane                                        |
| `n`            | Jump to next change in diff (when diff pane focused)   |
| `N`            | Jump to previous change in diff                        |
| `/`            | Filter list by filename                                |

### View
| Key            | Action                                                 |
| -------------- | ------------------------------------------------------ |
| `t`            | Toggle unified ↔ side-by-side diff                     |
| `f`            | Cycle status filter: all → changed → only-A → only-B   |
| `c`            | Cycle context lines: 0 → 5 → 10 → 25                   |
| `w`            | Toggle whitespace-only changes (ignore vs honor)       |
| `?`            | Show in-app help screen                                |

### Actions
| Key            | Action                                                 |
| -------------- | ------------------------------------------------------ |
| `a`            | Overwrite B with A's version (with confirm)            |
| `b`            | Overwrite A with B's version (with confirm)            |
| `e`            | Open A's version of the selected file in `$EDITOR`     |
| `E`            | Open B's version of the selected file in `$EDITOR`     |
| `q` / `ctrl+c` | Quit                                                   |

### Mouse
- **Wheel up/down** over the list scrolls the list; over the diff scrolls the diff.
- **Left click** on a list item selects it and focuses the list.
- **Left click** on the diff pane focuses the diff (so wheel/keyboard navigation routes there).

## Status icons

| Icon | Meaning                                                |
| ---- | ------------------------------------------------------ |
| `≠`  | Exists in both folders, contents differ                |
| `◀`  | Only in folder A                                       |
| `▶`  | Only in folder B                                       |

Identical files are filtered out of the list by default. Press `f` to cycle filters if you want to see "only A" or "only B" alone.

## Apply / edit workflow

When you press `a` or `b`, the status bar shows a confirmation prompt: `overwrite B with A's version of <path>?`. Press `y` to confirm; any other key cancels.

After a successful apply, the file is now identical on both sides, so the entry disappears from the list automatically.

When you press `e` or `E`, `$EDITOR` opens with the chosen file. After you save and quit, the diff is recomputed automatically — if your edit made the files identical, the entry vanishes; otherwise the per-file `+N -M` counters update.

The default editor is `vi` if `$EDITOR` is unset.

## Config

Optional file at `~/.config/filesdiff/config.toml` extends the baked-in defaults for which files to consider text and which paths to skip.

```toml
text_extensions       = [".liquid", ".njk"]   # added to defaults
extensionless_allowed = ["Brewfile"]           # added to defaults (matched by basename)
ignore_paths          = ["coverage", "tmp"]   # added to defaults
```

The baked-in defaults cover common code, markup, and config extensions (`.go`, `.py`, `.js`, `.ts`, `.md`, `.json`, `.yaml`, `.toml`, `.html`, `.css`, etc.) and ignore typical noise directories (`.git`, `node_modules`, `target`, `dist`, `build`, `.venv`, `__pycache__`, `.DS_Store`, `.idea`, `.vscode`).

A missing config file is not an error — defaults are used. A malformed config file aborts startup with a clear parse error.

## Notes

- Binary files are skipped silently (no entries created for files outside the text-extension allowlist).
- Symlinks are not followed.
- Diffs are computed eagerly at startup so the file list shows accurate `+N -M` counters and aggregate totals immediately. For very large trees this trades startup time for browsing responsiveness.
