# Backlog

One row per session: a ready prompt, size (S/M/L) and model. State lives in issues and CHANGELOG.

| Prompt | Size | Model |
|---|---|---|
| #89: after the docs site has redeployed with ssg v1.9.23, confirm `x-robots-tag: noindex` on `/robots.txt` and `x-frame-options` on pages with `curl -sI`, then close #89; if the headers are still missing, report it in spagu/ssg | S | Sonnet |
| #92 follow-up: bound the REST comment walk under `--limit`/`--limit-posts` — read comments only for the documents the run kept (`/wp/v2/comments?post=<ids>`, in chunks), as `--local` already does; update docs/COMMENTS.md | M | Sonnet |
| #92 follow-up: call `cli.UsageOnlyForUsageErrors` from `wpxmlrpc` and `wpmcp` too (`internal/cli/xmlrpccli/main.go`, `internal/cli/mcpcli/main.go`), with tests bringing both files to 98% | M | Sonnet |
| #93 follow-up: `getAllContent` reports "the site lists N records here" when `X-WP-Total` counts records hidden after paging; decide whether a shortfall with every stated page read is a gap or a note, and word it so | S | Opus |
