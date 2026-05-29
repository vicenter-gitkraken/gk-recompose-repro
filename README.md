# Repro: "Recompose commit with AI" fails on renamed-and-modified files

Case 45634689821 · GitKraken Desktop 12.1.2.

## Steps
1. Open this repo in GitKraken Desktop.
2. Select the **top commit** on `main`:
   *"refactor: improve tracking endpoints and implement cursor pagination"*.
   Its detail panel shows **4 modified · 3 renamed** (`internal/locations/` was
   renamed to `internal/track/`).
3. Click **Recompose commit with AI**.

## Expected (the bug)
An **AI Error** toast, and **no commits are created**:

```
error: internal/locations/handlers.go: does not exist in index
error: internal/locations/handlers_test.go: does not exist in index
```

`handlers.go` and `handlers_test.go` were **renamed AND modified** in this commit.
`fake_clickhouse_test.go` was a **pure rename** and does NOT error.

## Why
Commit Composer applies each recomposed commit as a patch whose `a/` header is
the OLD path, via `git apply --index`. After the rename the old path is not in
the index, so git aborts (`error: <path>: does not exist in index`, from git's
own `apply.c`). One failed file aborts the whole compose.

## Workarounds
- Don't recompose commits that mix a rename with content edits.
- Or split the rename and the edits into separate commits, then recompose.
- Pure renames (100% similarity) are unaffected.
