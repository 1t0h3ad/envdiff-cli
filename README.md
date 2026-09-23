# envdiff-cli

Compare two captured environment files and see which variables were
added, removed or changed. Useful when a `.env` from staging and one
from production have drifted apart and you want the exact difference
instead of eyeballing two long files.

Pure Go standard library: no dependencies, no cgo, one static binary.

## Quick start

go build -o envdiff .
./envdiff --left staging.env --right production.env

Sample output:

```
$ ./envdiff --left staging.env --right production.env
+ API_URL=https://staging.internal
- LEGACY_TOKEN=abc123
~ LOG_LEVEL: debug -> info
1 added, 1 removed, 1 changed, 38 unchanged
```

The summary line always prints. Keys that match are hidden unless you
ask for them with `--same`.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--left` | none (required) | Baseline file, the before side |
| `--right` | none (required) | Comparison file, the after side |
| `--same` | `false` | Also list keys whose values match |
| `--quiet` | `false` | Print the summary line only |

## File format

One `KEY=VALUE` pair per line. Blank lines and `#` comments are skipped,
a leading `export ` is stripped, and matching single or double quotes
around the value are removed. When a key appears twice the last value
wins, which is what a shell would end up with after sourcing the file.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Both files agree |
| `1` | At least one key differs |
| `2` | Bad flags or an unreadable file |

## Tests

go test ./...

The suite covers parsing edge cases, the diff classification and the
exit codes returned by the command.
