# SOW-0192 - Rust Query Rows With One Open Per File

## Status

Status: completed

Sub-state: implemented and validated the Rust follow-up to SOW-0191.

## Requirements

### Purpose

A page of a Rust Netdata query keeps each selected row and opens each
file once during payload expansion. This closes the gap to Go that SOW-0191 left.

### User Request

Decision D1 of SOW-0191, by the user on 2026-12-25: Go ships first, Rust follows
later. The user activated this work as a separate local commit on the same
branch during the review of PR #39.

### Assistant Understanding

Facts before activation:

- `expand_located_row_payloads` in `rust/src/journal/src/netdata.rs` opens the
  file for each row and calls `seek_cursor`, which searches by time.
- Measured with the release build on files of 109 MB: about 0.8 ms for each row
  of an uncompressed file. A `.journal.zst` file is decompressed again for each
  row, about 0.45 s.
- In an intact file whose clock was set back, rows are left out with
  `no entry at current position`: 3 of 7 rows in the test file.
- Rust leaves out a row that it cannot read. Go keeps it without fields.

Unknowns:

- None remaining after D1 below.

### Acceptance Criteria

- Page expansion opens each of its files once, one at a time.
- Rows of a file whose clock was set back are complete.
- A row never shows the fields of another entry after a rotation.
- Go and Rust give the same answers for the test files of SOW-0191.

## Analysis

The cursor-only path in `explorer.rs` builds a public `ExplorerRow` while
`FileReader` still has the ENTRY offset. In `netdata.rs`, the merge attaches
the path and orders and limits the page before expansion. The existing
`CurrentRowView::load_entry` accepts a known offset, checks the object and
records the metadata needed to reconstruct the cursor. The public row and
result types support external struct literals and must keep their shapes.

## Pre-Implementation Gate

Status: ready

Problem and evidence

- The repeated open and time search are in `expand_located_row_payloads`.
  `FileReader::open_zst` stages a new temporary file for every open.
  `FileReader::seek_cursor` starts with a realtime seek, which can miss
  entries after the clock moves backwards. See SOW-0191 for measurements.
- Reviewed the Go implementation in `go/journal/netdata.go`, both Explorer
  paths, the Rust row view, product scope, reader performance and plugin
  specs. This is SDK query behavior. No external reference is needed.

Affected contracts and risks

- Rust Netdata queries must match Go's page and partial response behavior.
  Sorting, Compare's two passes and interleaved files can separate an offset
  from its row. Replacements can reuse offsets. A failed read must not leave
  partial payloads or reorder diagnostics.

Sensitive data handling plan:

- Use synthetic journal records and report aggregate results without local
  paths or personal identifiers.

Implementation and validation

1. Capture the offsets alongside private cursor-only results. Pair them with
   the scanned file ID before merging. Leave public Explorer types intact.
2. Group only selected rows by path. Open with the configured options, use
   the row view and owned payload collector, and validate file ID and cursor.
   Retain failed rows and report errors in page order.
3. Exercise real queries with backwards time, interleaving, compressed files,
   replacement and deletion. Check counts, reader lifetime, parity on Go
   files, the Rust SDK suite, Go queries, duplication, docs and the SOW audit.

Artifact impact

- Update product scope, the query guide and both SOW ledgers. No change to
  the file format, engine cache, CLI, project instructions or skills.
- Decisions are resolved below.

## Implications And Decisions

D1. On 2026-12-25 the user chose to keep unreadable rows as Go does. Dropping
them preserved the old Rust behavior but shortened pages after selection.
Keep the timestamp and file, omit journal fields and report a partial response
with the file and cursor. The user requested this follow-up now on the PR
branch. Publication remains separate.

## Plan

Follow the three steps in the gate.

## Implementation And Review Plan

Validate and self-review the whole change, including the Go comparison and
reader cleanup. Record and resolve failures before closing.

## Execution Log

### 2026-12-25

- Activated the follow-up after the user chose the partial response behavior.

- Captured cursor-only ENTRY offsets in scan order, discarding the first pass
  in Compare mode. Paired them with the file ID before sorting. Grouped row
  indices by file for expansion and restored page order for diagnostics.
- The dedicated reader loads its row view at the offset and compares the
  cursor before collecting any payloads. The response takes ownership of a
  fully collected row only on success.

## Validation

Acceptance criteria evidence:

- `netdata_rows_after_clock_was_set_back` returned four of seven rows with
  three errors before the fix. It now returns all seven with matching
  timestamps and messages and no errors.
- `netdata_rows_stage_each_selected_file_once` scans three real compressed
  files in Compare mode. Only the two retained files are opened for expansion,
  once each. The previous staging file is gone at every open and after return.
- `netdata_rows_keep_their_places_when_files_change` changes the files through
  the query progress callback. A new ID with identical cursors, a reused ID
  with one changed cursor, and a deletion produce four ordered errors. Two
  valid entries still expand and all six rows keep their timestamps.

Tests or equivalent validation:

- `cargo test --locked --offline -p systemd-journal-sdk` on Linux arm64 with
  Rust 1.101.0 passed all 269 tests. On macOS arm64, 265 passed and four
  platform assumptions failed. The same four failed on the unchanged branch
  in a separate build. Two fixtures require non-UTF-8 filenames and two tests
  expect group zero to be named root instead of wheel. All three new tests
  also passed in the macOS release build.
- In `go/`, `go test -count=1 ./...` and `go test -count=1 -race ./journal
  -run 'Test(Netdata|QueryCloses|Explorer)'` passed.
- The Go and Rust wrappers passed all four scenarios in
  `tests/netdata_function/run_anchor_regression.py`. The repository comparator
  reported no content differences across 28 queries on the same Go-written
  fixtures. Covered the backwards clock, interleaved page, compact and regular
  files, Zstandard and LZ4 DATA, whole-file Zstandard, both directions, data
  only, delta, text search, selections, facets and histograms. Messages,
  timestamps and file paths also matched directly. On the three ordered
  datasets all 21 answers matched the previous Rust wrapper.
- Formatting, duplication, wiki structure and all 39 documentation examples
  passed. The example harness resolved current compatible crates because its
  new project cannot select the yanked locked serde version. No dependency
  or lockfile change was needed.
- The required `bash .agents/sow/audit.sh` reported
  `SOW initialization complete and clean`. The additional changed-file scan
  flagged four unchanged lines in `netdata.rs`. Inspected the original lines
  with Git blame. The matches are a libc account lookup variable and three
  synthetic journal filenames containing an at sign. No credentials or
  email addresses are present. No changes to those lines are warranted.

Real-use evidence:

- Measured the same `netdata_function_wrapper` on macOS arm64 at bf3ef327
  and with this change. Both optimized builds used LTO off and 16 codegen
  units. The Go writer produced 2,000 entries in an 8 MiB file and the
  whole-file compressed copy was 119,782 bytes. One warmup pair and six
  alternating measured pairs included process startup and JSON. Every
  measured answer matched Go. Median elapsed time for 200 plain rows fell
  from 13.34 to 6.70 ms. For 40 compressed rows it fell from 346.80 to
  35.54 ms. These are local timings for this fixture.

Reviewer findings:

- Self-review covered public type compatibility, selection, page ordering,
  cleanup, counter updates, error paths, Compare and field-local recovery.
  No Rust blocker remains. The Rust changes keep public struct literals
  valid. Go's added private fields break external positional ExplorerRow
  literals, confirmed by compiling the same client at 9815f1d4 and bf3ef327.
  Reported for PR #39 review, outside the Rust implementation.
- A synthetic damaged ENTRY referencing another valid DATA object can return
  that object's value without a partial response. Reproduced in both languages
  before and after the change. File ID and cursor validate entry identity.
  Full link checking belongs to offline index verification. Go VerifyIndex
  rejected this fixture. Documented that boundary in the guide and spec.

Same-failure scan:

- The Netdata expansion loops in both SDKs now use recorded offsets.
  No other per-row reopen and cursor search was found in the query paths.
  The change leaves reader recovery, native indexes and serialized caches
  untouched.

Sensitive data gate:

- Only synthetic journals and aggregate evidence. No personal data, secrets
  or private paths in the changes. The core diff introduces no host discovery
  or process launches.

Artifact maintenance gate:

- Updated `product-scope.md` and `docs/Explorer-And-Netdata-Queries.md` for
  both query paths, partial rows and index integrity limits. No change to
  the performance or plugin rules, formats or public Rust types.
- Project instructions and runtime skills still apply. No operator skills
  are affected. Marked SOW-0192 completed, moved it to `done/` and updated
  both status ledgers.

## Outcome

Rust opens each selected file once during expansion and preserves the page
when an entry becomes unavailable.

## Lessons Extracted

Keep the recorded positions attached to the selected rows before merging.
Cursor validation and offline index verification answer different questions.

## Followup

The Rust follow-up to SOW-0191 is complete. The separate Go compatibility
finding was reported to the user as part of the read-only review.
