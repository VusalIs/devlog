# devlog

devlog is a developer work journal that captures what you shipped, fixed, and learned — automatically from your git pushes. When it's time to update your CV or write a performance review, the evidence is already there.

## Installation

```sh
go install github.com/vusalismayilov/devlog@latest
```

## Quick start

```sh
devlog init          # set up a project
# ... push some code ...
devlog digest        # review what you built this week
```

## Commands

### `devlog init`

Interactive setup wizard. Registers a project, installs a git hook, and optionally connects Linear and Anthropic.

```
Project name: Retrieval Lab
Company: GLNK
Role: Senior Backend Engineer
Directory [current dir]: /Users/vusal/projects/retrieval-lab
Tag:
  1. backend
  2. frontend
  3. fullstack
  4. devops
  5. other
Select: 1

Enable automatic capture on git push? [Y/n]: y

────────────────────────────────────────
✓ Project saved  → ~/.devlog/projects/retrieval-lab.toml
✓ Hook installed → /path/to/.git/hooks/post-push
✓ Anthropic API  → enabled
✓ Linear         → enabled
────────────────────────────────────────
```

### `devlog capture --project <slug>`

Called automatically by the git post-push hook. Reads recent commits, shows them with context hints, and prompts for a note. Silent on empty input.

### `devlog log`

Manual entry without git context. Opens `$EDITOR` for a free-form note.

```sh
devlog log
```

### `devlog digest`

Weekly review of logged entries and unlogged commits across all projects.

```sh
devlog digest           # last 7 days (default)
devlog digest --days 30 # last 30 days
devlog digest --auto    # auto-generate notes with Claude, no prompts
```

Schedule a weekly digest reminder with cron:

```
0 17 * * 5 devlog digest
```

### `devlog measure`

Track before/after performance baselines.

```sh
devlog measure          # open a new baseline
devlog measure --close  # close an open baseline
devlog measure --list   # list all baselines
```

### `devlog stats`

Aggregate metrics from entries and git history.

```sh
devlog stats
devlog stats --company GLNK
devlog stats --project retrieval-lab
devlog stats --period 18mo
```

Output includes: entries logged, active weeks, commit counts, language breakdown, and measurement summary.

### `devlog bullet`

Generate polished resume bullets or LinkedIn posts from your entries using Claude.

```sh
devlog bullet                                          # interactive generation
devlog bullet --list --project retrieval-lab           # view saved bullets
devlog bullet --export --project retrieval-lab --format bullet   # export to markdown
```

Requires Anthropic API key. See below.

### `devlog config`

View and update API keys.

```sh
devlog config --list
devlog config --set anthropic-key=sk-ant-...
devlog config --set linear-key=lin_api_...
devlog config --unset linear-key
devlog config --test
```

Keys are masked in `--list` output (last 4 characters only).

### `devlog projects`

Manage registered projects.

```sh
devlog projects                          # list all
devlog projects --show retrieval-lab     # full detail
devlog projects --edit retrieval-lab     # interactive edit
devlog projects --remove retrieval-lab   # remove (keeps entries)
devlog projects --remove retrieval-lab --purge  # remove + delete all entries
```

### `devlog entries`

Browse and search logged entries.

```sh
devlog entries --list
devlog entries --list --project retrieval-lab --days 30
devlog entries --list --from 2026-01-01 --to 2026-06-01
devlog entries --search "pgvector"
```

Select an entry by number to view full detail, edit, or delete it.

### `devlog hook`

Manage the git hook independently after init.

```sh
devlog hook --install --project retrieval-lab
devlog hook --remove --project retrieval-lab
```

## Connecting Linear (optional)

Linear integration auto-fetches ticket context during `devlog capture` when the branch name contains a ticket ID (e.g. `ENG-123-add-search`).

```sh
devlog config --set linear-key=lin_api_...
```

Key must start with `lin_api_`. devlog tests the connection before saving.

## Connecting Anthropic (optional)

Anthropic integration enables `[g] generate with Claude` in `devlog digest`, auto mode in `devlog digest --auto`, and the full `devlog bullet` command.

```sh
devlog config --set anthropic-key=sk-ant-...
```

Key must start with `sk-ant-`. devlog tests the connection before saving.

## Managing projects

```sh
devlog init                                    # add a new project
devlog projects                                # list all projects
devlog projects --edit retrieval-lab           # update name, company, role, tag
devlog projects --remove retrieval-lab         # remove project, keep entries
devlog projects --remove retrieval-lab --purge # remove everything
```

## File storage

```
~/.devlog/
  config.toml                    global config and API keys
  devlog.db                      SQLite database
  errors.log                     silent capture errors
  projects/
    retrieval-lab.toml           per-project config
    retrieval-lab_last_push      last push timestamp
```
