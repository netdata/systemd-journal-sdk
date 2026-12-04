# SOW-0184 - Review Follow-Ups After The Stack Merge

## Status

Status: in-progress

Sub-state: decisions recorded 2026-12-04; implementation in progress.

## Requirements

### Purpose

Close every valid follow-up left by the reviews of the merged stack (PRs #14
to #30) in one pull request, so no reviewer finding is silently lost.

### User Request

After the stack merged, the user asked to "gather all the followups, including
codacy into a new PR", decided on 2026-12-04 to use one umbrella SOW (decision
7A below), and approved the recommendations listed under Implications And
Decisions.

### Assistant Understanding

Facts:

- The stack (#14 to #28, plus #30 integrated) is in master at 7f89127.
- Reviewer follow-ups were collected from every PR's last review and verified
  against the merged code; the inventory is below.
- The "Rust coverage" CI job fails on master because of a test race
  (item T1), reproducible locally with `--test-threads=4`.

Inferences:

- Each item is small, but together they touch readers, writer, registry and
  bookkeeping in both languages, so they are implemented and committed in
  chunks.

Unknowns:

- None blocking.

### Acceptance Criteria

- Every inventory item is implemented with a fail-before test where a test
  can show it, or rejected or tracked with evidence (Follow-up mapping).
- Go and Rust behave the same for every shared item.
- Full Go (CGO on and off) and Rust suites pass; the log-writer lib tests
  pass with `--test-threads=4`.
- Every follow-up review thread is answered in-thread and resolved.

## Analysis

Sources checked:

- Last reviews of PRs #14 to #30 (raw text kept under `.local/review/`).
- `systemd/systemd @ v260.1`: `src/libsystemd/sd-journal/journal-file.c`,
  `sd-journal.c`, `journal-verify.c`, `src/basic/inotify-util.c`.
- `netdata/netdata @ c2f7f7a695`:
  `src/collectors/systemd-journal.plugin/systemd-journal-files.c:643-707`.

Current state (inventory, verified at 5957069):

Readers (owner SOW-0045):

- A. Go directory reader and facade: a match added after a past-end cursor
  seek drops the seek location (`invalidateFilterCandidates` sets
  `merging = currentKey != nil` without `pastEnd`).
- B. Rust `DirectoryReader`: same (`invalidate_filter_candidates`).
- C. Rust `FileReader`: when a filter exists at seek time, `park_past_end`
  parks on the last row matching that filter, so a later match cannot see
  newer rows.
- D. Rust `step_back_refiltered` returns inner errors with `?` after taking
  `past_end`/`past_end_refilter`, leaving a wrong current entry.
- E. Go tests: the add-match and refresh past-end tests pass with the fix
  reverted; no fail-before fault test for the restore-on-failure branch.
- F. Sequential directory reading after end-of-data polls files in index
  order, so appends to several live files can come back out of order.
- G. Go backward realtime seek misses live appends.
- H. `product-scope.md` past-end/follow wording (four points).
- I. Go past-end refresh-failure test does not assert `EIO`.
- J. Rust position test reuses seqnum 4 for a fixture row.

Readers, damaged files (owner SOW-0176):

- X7. Damaged-boots tests pass when open fails; `file.rs:761` `as usize`
  truncates on 32-bit.
- X8. ENTRY_ARRAY nodes that overlap on disk are collected repeatedly, so the
  offset vector can exceed the file size on a crafted file.

Compression (owner SOW-0178):

- X6. Legacy `jf` crate lz4 path lacks the 255x expansion bound that the SDK
  readers have.

Writer (owners SOW-0123, SOW-0156):

- T1. Log-writer test race: `log_refuses_entry_that_does_not_fit_an_empty_file`
  drops a `Log` (archive sync) without `ARCHIVE_SYNC_TEST_LOCK`.
- W1. Fresh-seed tests do not assert the zero-entry file exists.
- W2. Chain tail election takes clocks from a file with no entries; Go has
  no tie-break (Rust uses `head_realtime`).
- W3. Stale wording in SOW-0123, SOW-0165, `docs/Options-Reference.md:61`,
  `product-scope.md:432`.
- W4. Codacy: the Rust crash-recovery test in `entries_policy.rs` is long and
  re-executes the test binary through `current_exe`.

Registry (owner SOW-0174, Rust only; Go has no registry):

- R1. A child renamed out of the tree stays registered after unwatch.
- R2. A `..` watch path plus a transient lstat error disarms the child.
- R3. `unwatch(parent)` fails after a watched child is deleted.
- R4. Unwatching a parent drops the inotify watch of a separately armed
  child under it.
- R5. Registry scan does not follow symlinked directories, notify does, and
  the rustdoc says the opposite.
- R6. SOW-0174 regression section structure.

Bookkeeping:

- X11. `SOW-status.md` date, SOW-0045 test count, SOW-0182/0183 template gaps.
- Already fixed in the stack, reply and resolve only: X1-X5, X9, X10.

Risks:

- Reader position changes can regress cursor and follow behavior; covered by
  the existing position contract tests in both languages plus new tests.
- Following symlinks in the registry can loop; guarded by visited-directory
  tracking and a depth cap, as Netdata does.

## Pre-Implementation Gate

Status: ready

Problem / root-cause model:

- Each item's cause is listed in the inventory with file and line evidence.

Evidence reviewed:

- Reviewer text, the merged code, systemd v260.1 and the Netdata plugin (see
  Sources checked).

Affected contracts and surfaces:

- Go `Reader`, `DirectoryReader`, facade; Rust `FileReader`,
  `DirectoryReader`, `journal-core` cursor and offset arrays; Go and Rust
  `Log` chain startup; Rust `journal-registry`; legacy `jf` crate;
  `product-scope.md`, `docs/Options-Reference.md`.

Existing patterns to reuse:

- Past-end parking (`parkPastEnd`, `park_past_end`), merge path,
  `liveEntriesChanged`, existing position contract tests, the Go crash test
  helpers in `log_boot_test.go`.

Risk and blast radius:

- Moderate: reader position and registry discovery. Mitigated by fail-before
  tests and full suites in both languages.

Sensitive data handling plan:

- Not applicable: synthetic fixtures only.

Implementation plan:

1. T1, W4 (log-writer tests).
2. Readers A-E, G, I, J, then F.
3. X8, X6, X7.
4. W1, W2.
5. Registry R1-R5.
6. Docs, specs and bookkeeping: H, W3, R6, X11, regression notes.

Validation plan:

- Fail-before tests per item; full Go (CGO on/off) and Rust suites; the
  log-writer lib tests at `--test-threads=4`; directory and reader-hardening
  matrices for the reader changes.

Artifact impact plan:

- AGENTS.md: unaffected (no workflow change).
- Runtime project skills: unaffected unless a lesson emerges.
- Specs: `product-scope.md` (H, W3, registry symlinks).
- End-user/operator docs: `docs/Options-Reference.md` (W3).
- End-user/operator skills: none exist.
- SOW lifecycle: dated regression notes in the owning done SOWs, pointing
  here (decision 7A); SOW-0165, SOW-0182, SOW-0183 repaired in place.
- SOW-status.md: updated.

Open-source reference evidence:

- `systemd/systemd @ v260.1` and `netdata/netdata @ c2f7f7a695`, cited per
  decision below.

Open decisions:

- None; all resolved 2026-12-04.

## Implications And Decisions

All decided by the user on 2026-12-04.

1. X8 overlapping ENTRY_ARRAY: **C, both**. Reject a next pointer that does
   not move past the current array, and cap the total collected offsets by
   what the file can hold. systemd's reader rejects non-increasing links
   (`journal-file.c:1061`) and walks at most `n_entries`, which is bounded by
   the file size at open (`journal-file.c:667`, `:671`); its verifier
   rejects arrays that are not real objects (`journal-verify.c:723`).
2. F sequential order after end-of-data: **A, merge after end-of-data**. The
   sequential fast path stays for bulk reading; once a forward read reaches
   end-of-data, later steps merge all files. systemd always merges across
   files (`sd-journal.c:1138`, `:1155`).
3. W4 Codacy test: **A**. Split the Rust test into helpers and simulate the
   crash in-process with `sync` plus `std::mem::forget`, removing the
   `current_exe` re-execution. The Go twin has no finding and keeps its
   re-execution.
4. R3 unwatch after a watched child is deleted: **B**. A watched directory
   that no longer exists is dropped from the watched set automatically, as
   systemd frees a deleted child (`sd-journal.c:3087`).
5. R5 symlinks: **B, match the Netdata plugin**. Scan and notify follow
   symlinked directories and journal files, with visited-directory tracking
   by resolved path and a depth cap of 10
   (`netdata/netdata @ c2f7f7a695`
   `src/collectors/systemd-journal.plugin/systemd-journal-files.c:643-707`).
6. H3 end-of-data refresh in Go: **A**. Use the cheap header check
   (`liveEntriesChanged`) before re-walking, as systemd compares
   `n_entries` per file (`sd-journal.c:1009-1016`).
7. Process: **A**. One umbrella SOW; the owning done SOWs get dated
   regression notes pointing here.

## Plan

See Implementation plan.

## Implementation And Review Plan

Implementation:

- The project manager implements the chunks in order and commits each
  verified chunk.

Reviewers:

- Whole-SOW self-review after local validation; tests are the gate. External
  reviewers are not used.

Repository boundary block for every external-agent prompt:

```text
CRITICAL REPOSITORY BOUNDARY:
- Do not make changes outside this repository for any reason.
- Repository path: current repository root.
- You may inspect external references read-only when the task requires it.
- Write, edit, delete, move, reset, checkout, install, generate, cache, or format nothing outside this repository.
- The only write exception outside the repository is /tmp.
- Prefer .local/ inside this repository for scratch work, generated temporary files, cloned references, logs, and working notes.
```

Failure handling:

- A failing test or audit stops the chunk; the failure and its fix are
  recorded in the Execution Log.

## Execution Log

### 2026-12-04

- SOW created; decisions recorded.

## Validation

Pending.

## Outcome

Pending.

## Lessons Extracted

Pending.
