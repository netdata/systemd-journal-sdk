# SOW-0191 - Read The Rows Of A Page With One Open Per File

## Status

Status: completed

Sub-state: Go source compatibility restored. SOW-0192 covers Rust.

## Requirements

### Purpose

A page of a log Function must cost what its rows cost, not what the size of the
files costs.

### User Request

The user approved a performance fix for Netdata's history Functions, one part of
which is in this SDK: a page of 200 rows opens the journal file again for each
row. The request asks for a proper design of the reader's ownership, for
rotation and deletion during the read (on Windows too), damaged files and memory
faults, for a comparison of whole answers before and after, and for a report on
the Rust crate, which must not change without the user's choice.

### Assistant Understanding

Facts:

- `expandRowPayloads` in `go/journal/netdata.go` opened the row's file for each
  row, searched the row's cursor and read the entry. Each open loads the whole
  entry array (SOW-0167). On a file of 107 MB this takes about 25 ms, so a page
  of 200 rows took about 5 s.
- `SeekCursor` searches by time and stops at the first entry at or after the
  cursor. Go did not compare the cursor of the entry that it found. A row could
  show the fields of another entry in three cases: a new file at the path after
  a rotation, a damaged file, and an intact file whose clock was set back, where
  a search by time is not reliable. Journald writes such files.
- Rust opens the file for each row too, but its open reads only the header. It
  compares the cursor and leaves the row out when it differs.

Inferences:

- None that carry the design.

Unknowns:

- None that block the Go part.

### Acceptance Criteria

- A page opens each of its files once, one at a time, and closes it on every
  path. Verified by unit tests, including a memory fault.
- Whole answers stay equal for intact files. Verified by a randomized comparison
  of the old and the new code.
- A row never shows the fields of another entry. Verified by unit tests with a
  rotation, a deletion and a clock that was set back.

## Analysis

Sources checked:

- `go/journal/{netdata,explorer,reader,reader_entry,reader_cursor_direction}.go`
- `rust/src/journal/src/{netdata,lib,explorer}.rs`

Current state:

- `currentExplorerRow` is the only place that builds an `ExplorerRow`, and it
  stands on the entry, so the entry offset is known there.
- `readEntryAt` reads an entry at an offset without the entry array, checks the
  object type and the bounds, and returns copies of the payloads.

Risks:

- An offset is valid only in the file that was scanned. The cursor check covers
  a file that was replaced: it holds the sequence ID, sequence number, boot,
  times and hash of the entry. The file ID tells a replaced file from a damaged
  one.

## Pre-Implementation Gate

Status: ready

For the Go compatibility fix, apply the dated regression plan at the end of
this SOW. The user requested the same separation as Rust, a separate local
commit and a push of both follow-ups to the PR branch.

Problem / root-cause model:

- One open for each row, an open whose cost grows with the file, and a search by
  time where the position was known already.

Evidence reviewed:

- Measurements of a 2 GB history in Netdata, the code above, SOW-0167 and
  SOW-0188.

Affected contracts and surfaces:

- Netdata Function responses of the Go SDK. Preserve the exported row shape.
  The regression section below supersedes the original metadata layout.

Existing patterns to reuse:

- `openFileWithOptions(..., loadEntries=false)`, which header and index
  operations use already; `readEntryAt`.

Risk and blast radius:

- Every Go log Function that uses the library.

Sensitive data handling plan:

- Synthetic journals only.

Implementation plan:

1. Record the file ID and the entry offset in the row; group the page's rows by
   file; read each file with one reader.
2. Compare the file ID, and the cursor of the entry with the cursor of the row.

Validation plan:

- Unit tests, mutations of the change, the randomized comparison, the race
  detector, vet for Linux and Windows, a measurement in Netdata.

Artifact impact plan:

- AGENTS.md: unaffected.
- Runtime project skills: unaffected.
- Specs: `product-scope.md`, reader contract.
- End-user/operator docs: `docs/Explorer-And-Netdata-Queries.md`.
- End-user/operator skills: unaffected.
- SOW lifecycle: closes with the Go part; Rust is SOW-0192.
- SOW-status.md: updated.

Open-source reference evidence:

- None needed; the change concerns this SDK's own response layer.

Open decisions:

- None. D1 below is decided.

## Implications And Decisions

D1. What to do with the Rust reader, which has the same loop. Measured with the
release build on three files of 109 MB, on a Linux server:

- An uncompressed file costs about 0.8 ms for each row: 0.38 s for 1 row and
  0.54 s for 200 rows.
- A `.journal.zst` file is decompressed again for each row: about 0.45 s a row
  for one file, so 20.6 s for 40 rows.
- In an intact file whose clock was set back, rows are left out with
  `no entry at current position`: 3 of 7 rows in the test file.

Options:

- A. Port the Go design to Rust in this SOW, before the next release. Both
  languages then have the same cost and results. More work and another review
  of a public crate.
- B. Release the Go part first and track Rust in a SOW of its own. Netdata's Go
  Functions get the fix earlier. Needs the user's approval of a staged delivery,
  as `AGENTS.md` demands.

Recommendation: B. The cost of an ordinary Rust page is small, and Go carries the
reported problem. The missing rows and the compressed files deserve the Rust work
soon after.

Selection: B, by the user on 2026-12-25. Go ships first, Rust follows later in
SOW-0192. This is the staged delivery that `AGENTS.md` asks the user to approve.

## Plan

1. Go: rows with offsets, one reader for each file.
2. Rust: in SOW-0192, after decision D1.

## Implementation And Review Plan

Implementation:

- One change in `go/journal`, with its tests.

Reviewers:

- Self-review after local validation; tests are the gate. One independent
  read-only review, asked for by the consumer's task.

Failure handling:

- Recorded in the execution log.

## Execution Log

### 2026-12-25

- First version: one reader for each file, `SeekCursor` and a cursor check. The
  randomized comparison with clocks that were set back showed that a search by
  time loses rows that exist. The second version searched by sequence number and
  still needed the entry array. The final version reads the entry at the offset
  that the scan recorded. It needs neither a search nor the entry array.
- Errors are collected by row and reported in the order of the rows, in the old
  text format.
- The reader belongs to `expandFileRows`, which closes it in a `defer`, so a
  memory fault that the caller recovers leaves no file or mapping open. On
  Windows an open file blocks its deletion; the page now holds one file at a
  time, and for a shorter time.

## Validation

Acceptance criteria evidence:

- `TestNetdataRowsOfAFileShareOneReader`: the rows of two files alternate, each
  file is opened once, the former reader is closed first, no entry array.
- `TestNetdataRowsOfAChangedFileAreReported`: rotation and deletion between the
  scan and the read.
- `TestNetdataRowsAfterTheClockWasSetBack`: fails on `v0.12.0`.
- `TestQueryClosesRowReaderOnMemoryFault`: a file truncated under the reader.
- Six mutations fail the tests: an open for each row, no file ID check, no
  cursor check, no close, a search by time, and an open that loads the entry
  array.

Tests or equivalent validation:

- `go test ./...`: passed. `go test -race` for the queries of `go/journal`:
  passed.
- `go vet` for Linux: passed. For Windows it reports one finding in
  `reader_access_mmap_windows.go`, which this change does not touch; the tests
  build for Windows.
- `tests/duplication/check_duplication.py`: no new duplication.
- Randomized comparison of the old and the new code, whole answers with rows,
  order, facets, histogram, paging in both directions, `data_only`, `delta`,
  `tail`, filters, text search and observed-time paging, on 1 to 4 interleaved
  files, compact and regular, with and without compression:
  - 1,243 directories, 854 of them damaged at random: 14,710 answers equal. In
    206 more answers the old code was wrong about rows of damaged files: 168
    with the fields of another entry and 38 with rows that it could not read.
    The new code read all these rows.
  - 314 directories of intact files whose clock was set back: 1,657 answers
    equal. In the others the old code showed 18,587 rows with the fields of
    another entry. The new code read them right.

Real-use evidence:

- Netdata's packages that use the library pass with the race detector: event
  journals, SQL Server, PostgreSQL, SNMP traps, eBPF DNS, RUM and synthetic
  history. The measurement on a 2 GB history is part of the Netdata change.

Reviewer findings:

- An independent read-only review found no blocker. It read 46,984 rows of
  varied files and 296,573 rows during live rotations, none with the fields of
  another entry. Fixed: after a rotation the recorded offset usually points into
  another object, so a healthy file was reported as `corrupt object`. The row now
  also carries the ID of its file, and the error says that the row is no longer
  available.

Same-failure scan:

- Rust has the same loop; see D1. No other Go code reads rows by reopening a
  file.

Sensitive data gate:

- Synthetic data only; no hosts, users or paths of workstations.

Artifact maintenance gate:

- AGENTS.md: no update needed; no workflow or boundary changed.
- Runtime project skills: no update needed; the recipes stay valid.
- Specs: `.agents/sow/specs/product-scope.md`.
- End-user/operator docs: `docs/Explorer-And-Netdata-Queries.md`.
- End-user/operator skills: none affected.
- SOW lifecycle: completed and moved to `done/`; SOW-0192 is open in `pending/`.
- SOW-status.md: both files updated.

Specs update:

- Contract for reading the rows of a page in Go, and the difference of Rust.

Project skills update:

- None needed.

End-user/operator docs update:

- What happens to a selected row that a rotation, retention or damage removed.

End-user/operator skills update:

- None affected.

## Outcome

Go queries open each file of a page once and read its rows at the recorded
offsets. A row never shows the fields of another entry.

## Lessons Extracted

- A comparison of old and new code finds more when it also covers valid but
  unusual files. The clock test changed the design.

## Followup

- SOW-0192: the same change in Rust.
- SOW-0167 keeps the general cost of a Go open. This change removes it only for
  the rows of a page.

## Regression - 2026-12-25

The user requested restoring Go source compatibility while keeping the
one-open-per-file optimization. The change in `go/journal/explorer.go`
added two private fields to the exported `ExplorerRow`. A separate Go
client using `journal.ExplorerRow{1, "cursor", nil}` compiled at 9815f1d4
but failed at bf3ef327 and 742f80a8 with too few values. Internal tests
and response comparisons missed the failure because they did not compile
an external positional literal.

Plan and risks

- Restore the original public row. Return the file ID and selected offsets
  alongside the private cursor-only result, following SOW-0192. Associate
  them with private Netdata rows before merging and sorting. A normal
  Explorer query must not allocate the extra list.
- Keep one offset per returned row on traversal, index and comparison paths.
  Compare returns the indexed pass. Do not mix its offsets with traversal.
  Preserve the ID and cursor checks and the handling of unavailable rows.
- Test the external Go contract and verify selection, grouping, expansion
  and ordering with synthetic journals. Run the Go suite, targeted race
  checks, comparison against the Rust wrapper, duplication and audit.
- Rust already separates the positions. The query behavior, public docs
  and product scope stay unchanged. Update both status ledgers. No new
  decisions or external source references are needed.

Fix and validation

- The private cursor-only result carries one file ID and a slice of ENTRY
  offsets. The merge attaches each position to its Netdata row before
  sorting and trimming. Public Explorer calls collect payloads directly.
- Self-review traced both scan loops to the same row append. Compare runs
  two scans, so it resets the offset slice before the indexed scan whose
  rows it returns. A backward, limited Compare test checks the number of
  offsets and reopens and expands the selected rows in order. File ID and
  cursor checks, partial responses and grouping by path remain intact.
- The external-package literal failed to compile before the fix and passed
  afterward. A standalone client also compiled and ran. To check for
  similar changes, compared `go doc -all ./journal` with 9815f1d4. The
  outputs were identical.
- From `go/`, `go test -count=1 ./...` and `go test -race -count=1 ./journal
  -run 'Test(Netdata|QueryCloses|Explorer)'` passed. Journal vet passed
  locally and for Linux amd64. The Windows amd64 journal tests compiled.
  Formatting, duplication and whitespace checks passed.
- Compared 28 queries with the original Go PR and the Rust follow-up
  using the Function wrappers. All matched, including interleaved files,
  compression and backward clocks. Both peers passed all four scenarios
  in `tests/netdata_function/run_anchor_regression.py`.
- Used synthetic files and recorded no private data. No new dependency,
  format, public behavior or operational change requires updates to
  `AGENTS.md`, project skills, specs, README, docs or help. Updated both
  SOW ledgers. The SOW audit reported `SOW initialization complete and
  clean`. No open findings remain for this regression.
