# SOW-0184 - Review Follow-Ups After The Stack Merge

## Status

Status: completed

Sub-state: implemented and validated 2026-12-04; ships as one pull request.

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
- Chunk 1 (66e79bc), T1 and W4: the empty-file log test takes
  `ARCHIVE_SYNC_TEST_LOCK`; the Rust crash-recovery test is split into
  helpers and simulates the crash in-process (`sync` plus
  `std::mem::forget`), with no `current_exe` re-execution (decision 3A).
- Chunk 2 (30ff7e8), readers A-J, X6, X7, X8 (decisions 1C, 2A, 6A):
  - A/B: `invalidateFilterCandidates` / `invalidate_filter_candidates` keep
    merging when parked past the end.
  - C/D: Rust `park_past_end` parks on the last entry regardless of the
    filter; `step()` refilters backward whenever a filter exists; a failed
    refiltered step restores the parked position.
  - G: Go refreshes live entries before a backward step after a realtime
    seek, in both the unfiltered and filtered paths.
  - F: sequential directory reads switch to merging after a forward
    end-of-data (`pollFromFirst` / `poll_from_first` removed).
  - H3: Go end-of-data steps check `liveEntriesChanged` before
    re-walking.
  - X8: Go (`array_chain.go` helpers, used by the reader, explorer and
    posting walks) and Rust (`Node::next`, `collect_limit`) reject a link
    inside the current array and cap items by file size / 16.
  - X6: legacy `jf` lz4 size bound; X7: boots tests pin the recovered
    listing, `usize::try_from` for the entry count.
  - I/J and E: tests strengthened; H: `product-scope.md` position contract.
- Chunk 3 (a4c89fe), W1-W3: chain clocks from the newest file with entries
  in both languages; fresh-seed tests assert the empty file; docs, spec and
  SOW-0165 plan wording.
- Chunk 4 (e1ff985), R1-R6 (decisions 4B, 5B): registry coverage, vanished
  directories, rebuild on removal, Netdata-style symlink scan; spec bullet;
  SOW-0174 regression sections restructured.
- Chunk 5 (b90da40): the duplication gate flagged chunk 3, which grew a
  pre-existing duplicated `TailState` construction in `chain.rs`;
  `tail_state_of` now owns it, and the baseline records only reductions.
- Deviation found during chunk 4 and fixed before commit: the first vanish
  check dropped a `..` watch whose intermediate directory was briefly
  missing, although its target and notify watch were intact
  (`dotdot_watch_survives_transient_missing_component` caught it). A `..`
  path is now dropped only on its own removal event. This refines decision
  4B without changing it.
- Chunk 6 (00a39d4): self-review found that a vanished directory holding
  its own notify watch left notify's entry behind; it is now released.
  `vanished_armed_directory_can_be_watched_again` passes with and without
  this change (notify re-arms either way), so it is a guard, not a
  fail-before test.
- Chunk 7: regression notes in SOW-0045, 0123, 0156, 0174, 0176, 0178;
  SOW-0182/0183 template repairs (SOW-0182 facts also cover files without a
  tail hint, its gate is blocked on the Go analysis rather than a
  non-existent decision; SOW-0183 records the open API-shape decision);
  `SOW-status.md`.

## Validation

Acceptance criteria evidence:

- Every inventory item is implemented with a test, or recorded without one
  where no test can show it (D, W3, R6, X11; see Follow-up mapping).
- Fail-before evidence (each fails with its fix reverted, passes with it):
  A/B (Go directory and facade, Rust directory), C (Rust `FileReader`
  previous returned none), E (refresh failure: got 3, want 2), G (file,
  directory and facade), 6A (3 refreshes, want 0), 2A (got seqnum 7, want 6,
  both languages), X8 Rust (collected offsets beyond the real array), W2 (Go
  on a seqnum tie and a newer empty file, Rust on the newer empty file),
  R1-R5 (seven registry tests). The Go X8 test and the registry re-watch
  test are parity and regression guards that pass either way.
- D, the Rust refiltered-step error restore, has no fault-injection seam;
  it is covered by review.
- Go and Rust behave the same for every shared item; the registry is
  Rust-only (Go has no registry).

Tests or equivalent validation:

- Go: `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=1 go test ./...` pass.
- Rust: `cargo test --workspace` passes; the log-writer lib tests pass three
  runs at `--test-threads=4`; the registry suite passes repeated runs.
- Clippy: no warning on any changed line (40 pre-existing warnings in the
  touched crates).
- `tests/duplication/check_duplication.py`: OK; the baseline records only
  reductions (eight pairs shrank).
- `tests/docs/check_wiki_docs.py`: 16 pages validated.

Real-use evidence:

- Interoperability with the pinned v262 oracle
  (`.local/sow0045-oracle/systemd-v262-build/journalctl`, `systemd 262`):
  reader hardening PASS (552 observations), directory matrix PASS, mixed
  directory 42/42, journalctl query matrix 3,590/3,590.

Reviewer findings:

- Whole-SOW self-review. Findings and dispositions:
  1. The first vanish check dropped a `..` watch whose intermediate
     directory was briefly missing: fixed before commit (see Execution Log).
  2. The duplication gate flagged a grown duplicated block in `chain.rs`:
     fixed by one owner, `tail_state_of`.
  3. A vanished armed directory left notify's entry behind: fixed.
  4. A symlinked directory reachable by two paths under one watch is
     scanned once, under whichever path the walk meets first, as the Netdata
     plugin does; accepted as the decided behavior (5B).
  5. Every notify watch removal now rebuilds the watcher and rescans the
     remaining watched directories, so unwatch costs a rescan; accepted,
     because watch changes are rare and correctness needs it.
  6. A subdirectory the scan cannot read is now skipped instead of failing
     the whole watch, as the Netdata plugin skips it; documented in
     `scan_journal_files`.
- External reviewers were not used.

Same-failure scan:

- X8: every ENTRY_ARRAY walk (Go reader, explorer, filter postings; Rust
  offset-array list and cursor) applies the overlap and cap checks.
- W2: both chain scans in each language (`scanChainState`; Rust
  `tail_state`, `online_chain_file`) read the state through one helper.
- Registry: every coverage decision goes through `covers`/`reached`.
- Readers: past-end handling in the file, directory and facade readers of
  both languages is covered by the position contract tests.

Sensitive data gate:

- Synthetic fixtures and identities only; the branch diff contains no
  credentials, personal data or endpoints.

Artifact maintenance gate:

- AGENTS.md: no workflow change.
- Runtime project skills: no new lesson about how to work here; the
  journal compatibility skill already requires the matrices run.
- Specs: `product-scope.md` (live position contract, chain clock source,
  registry watch behavior).
- End-user/operator docs: `docs/Options-Reference.md`, `docs/Go-API.md`,
  `docs/Rust-API.md` (chain tail wording).
- End-user/operator skills: none exist.
- SOW lifecycle: completed and moved to `done/` in the same commit as the
  last artifacts; regression notes in the owning done SOWs (decision 7A).
- SOW-status.md: updated (date, SOW-0045 entry, SOW-0182/0183, this SOW).

Specs update:

- `product-scope.md`, as above.

Project skills update:

- None needed; see Artifact maintenance gate.

End-user/operator docs update:

- As above.

End-user/operator skills update:

- None exist.

Lessons:

- See Lessons Extracted.

Follow-up mapping:

- A-J, X6-X8, T1, W1-W4, R1-R5: implemented.
- R6, X11, W3: implemented as artifact repairs.
- PR #15 thread on SOW-0071's status narrative (found while answering the
  review threads; not in the inventory): the paused and waiting lines are
  now in the past tense.
- X1-X5, X9, X10: already fixed in the stack; the review threads are
  answered and resolved with the commits.
- SOW-0182, SOW-0183, SOW-0165: remain pending, repaired in place.

## Outcome

Every follow-up from the stack's reviews is implemented or recorded. Readers
keep a past-end location through match changes and see live appends after
realtime seeks and end-of-data in time order; ENTRY_ARRAY walks are bounded;
chain startup takes clocks from the newest file with entries; the registry
follows symlinks like the Netdata plugin and survives vanished directories;
the log-writer test race behind the failing coverage job is gone.

## Lessons Extracted

- A "treat unknown as covered" shortcut hid two different states (missing
  and uninspectable) with opposite correct answers; the registry now names
  each state, and tests cover both.
- Existence checks on lexical `..` paths depend on directories outside the
  watched tree; use the watch's own removal event for them.
- Run the duplication gate before each commit, not only at PR time: a field
  added to a copied block grows the copy.

## Followup

- None. Pending SOWs touched here (SOW-0165, SOW-0182, SOW-0183) keep their
  own scope.

## Regression Log

- None.
