# SOW-0184 - Review Follow-Ups After The Stack Merge

## Status

Status: completed

Sub-state: reopened 2026-12-05 for the PR #31 review round (decisions 8-12 below); reopened again 2026-12-06 for decision 13 after CI failed, and completed the same day; reopened 2026-12-07 for decisions 14-15 from the fourth bot round, and completed the same day; reopened 2026-12-08 for decisions 16-17 from the sixth bot round, and completed the same day; ships as one pull request.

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
- H3. Go end-of-data steps re-walk the entry arrays without first checking
  the header for a changed population (decision 6).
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

Decided by the user on 2026-12-05, after the PR #31 bot review (49 threads,
each verified against the code; systemd v262 and the Netdata plugin at
`netdata/netdata @ 97c551f829` read for each fork):

8. Chain clock wording: **A, change the docs to match the code**. Both
   languages take the clock (realtime, monotonic, boot ID) from the newest
   chain file with entries; an out-of-range tail realtime there leaves the
   seed (Rust: seed, else wall clock). No older file is consulted. Filtering
   on realtime during selection would take monotonic from an older file.
   systemd takes no floor from files at all and disposes a file whose tail
   clocks are invalid (`systemd/systemd @ v262`
   `src/libsystemd/sd-journal/journal-file.c:667`,
   `src/shared/journal-file-util.c:514,544`).
9. Backward ENTRY_ARRAY links: **A, add the mirror overlap check** in Go and
   Rust and keep SOW-0159's tolerance of acyclic backward links
   (`SOW-0159…md:2979`). systemd rejects every backward link
   (`journal-file.c:1080`), so no file systemd reads is affected.
10. A journal file reached through a symlink and directly: **A, one entry
    keyed by the resolved path**, preferring the non-symlink route. systemd
    keys files by the resolved path (`src/libsystemd/sd-journal/sd-journal.c:1650-1656,1671`);
    the Netdata plugin keys by the found path and would return duplicate
    rows (`systemd-journal-files.c:697-700,794`).
11. Scan route: **A, Netdata parity**. Fix the depth-limit visited bug (a
    directory at depth 11 is yielded but not descended, so it must not be
    marked visited, as Netdata checks depth before marking,
    `systemd-journal-files.c:645,660`); a directory first reached by a deeper
    route keeps first-visit-wins, as in Netdata.
12. A notify-initiated removal that disarms another watch sharing the inode:
    **A, track in pending SOW-0186** and state the limit in the spec. Neither
    systemd (ignores the second path, `sd-journal.c:2095-2099`) nor the
    Netdata plugin (5-minute full rescan, `systemd-internals.h:18`) solves it
    in the watcher itself.
13. 2026-12-06 (user), after CI failed
    `journal_file_reached_by_two_routes_is_registered_once`: **A, match
    removals by the file's resolved path.** A probe of 9 directory-name
    layouts (`root/<real>/system.journal` plus `root/<link> -> <real>`)
    showed that the scan keeps whichever route it walks first (the symlink
    route in 3 of 9), that notify reports events under its own route, also
    chosen by order, and that a deleted file therefore stayed registered in
    all 9 layouts, because removals matched the literal path. The registry
    now records each registered file's resolved path; a remove or rename
    event resolves its parent directory plus the file name and drops
    whichever route was registered for that file. The registered name is the
    first route found; the "prefer the non-symlink route" part of decision
    10 is withdrawn, because neither the scan (directory first-visit-wins,
    decision 11) nor notify can guarantee it. Before this PR the same
    layout registered the file twice and a removal cleared only one.
14. 2026-12-07 (user), fourth bot round on 9800352: **B, refresh
    retargeted routes.** 9800352 made alias checks resolve every symlinked
    registered route for each new file. That suppressed the new target's
    file while the registration kept the old target's indexed time range
    (queries could exclude the file), and cost O(n^2) resolutions during a
    scan reaching n journals through a directory symlink. Instead, the
    registry re-resolves its symlinked routes once per scan and before each
    event insert (amended the same day after the maintainer's measurement:
    once per scan, skipping routes the scan just resolved, and on symlink
    creation; not per event insert, which was O(n) per event under the
    write lock). A route that now leads elsewhere is re-registered with a
    fresh (unindexed) time range, or dropped when another registration
    already reaches its new target. Alias checks are a route-map lookup
    plus at most two path resolutions (the checked path, and the matching
    registered route), with no walk over registered routes. Creating a symlink inside a watched tree also triggers the
    refresh, so a retarget is seen without waiting for a scan.
15. 2026-12-07 (user), same round: **B, a replaced file drops the old
    registration.** The registry records each registered file's identity
    (device, inode and creation time where the platform gives them). A
    removal or rename reported under another route drops the registered
    file when the file now at its resolved path is a different file, so a
    replacement is registered with its own time range; an unrelated live
    file at the resolved path still keeps the registration. A scan also
    re-registers a registered file whose identity changed. Before this PR
    the second route's registration kept the old range the same way.
16. 2026-12-08 (user, long-term-best), sixth bot round on 309c933: **B, fix
    all findings in this PR.** A journal-file symlink retargeted by a create
    or rename goes through the same refresh as directory symlinks, and an
    insert drops the file's previous route entry. A refresh that moved a
    route reconciles the other watched directories, so a suppressed route
    to the displaced target takes over. A retargeted route is dropped as a
    duplicate only when the registration reaching its new target still
    resolves there. A scan checks the identity of every registered file it
    reaches, not only those lexically below the scanned directory.
17. 2026-12-08 (user, long-term-best): **A, record the source file's
    identity end to end.** Investigating the stale index result showed a
    wider gap: the index cache key holds only the path, and an archived
    file's cached index never expires (`journal-index/src/file_index.rs`
    `is_fresh`), so a different file later at the same path got the old
    file's histogram, facet bitmaps and entry offsets, and its time range
    was written back to the registry. `FileIdentity` (device, inode,
    creation time) becomes public next to `File`; `FileIndex` records the
    identity of the file it indexed (one `stat` before opening it, so a
    replacement in between can only cause a recompute); the engine accepts
    a cached index only when its identity matches the registry's current
    identity for the file (no per-query I/O); `Registry::update_time_range`
    takes the index's identity and ignores a result for a file that is no
    longer the registered one. `CACHE_VERSION` goes from 5 to 6 (one
    reindex after upgrading); the `update_time_range` signature change is a
    breaking change for the next 0.x minor release. Active-name files were
    not affected (they count as online, so their cache entries expire after
    one second). Go has no registry or index cache, so there is no Go
    surface.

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

### 2026-12-05 / 2026-12-06 - PR #31 review round

- 49 bot threads (44 cubic, 5 CodeRabbit), each verified against the code
  by read-only helpers; systemd v262 and the Netdata plugin read for every
  design fork; decisions 8-12 recorded before code.
- Readers: Rust `CollectLimit` re-reads a live file's extent before
  rejecting a chain (#46, a regression from X8: a long-lived reader could
  reject a valid grown file); `Cursor::collect_offsets` counts the current
  array; backward links whose target extends over the current array are
  rejected in Go and Rust (9A); the Rust recovery walks gained the overlap
  check Go had; the filtered past-end backward probes use the recovering
  step (#34); Go checks links in one helper, `followArrayLink`, only when
  the walk follows them, and in the lazy `appendNode` walk.
- Registry: dropping a vanished armed directory rebuilds the watcher; a
  watched directory recreated before its removal is handled is re-armed or
  rescanned; directories at the depth limit no longer claim a visit (11A);
  journal files are deduplicated by resolved path in the scan, on events
  and across watched roots (10A); a rescan keeps files under unreadable
  subdirectories and nested uninspectable watched directories.
- Docs, spec and SOW-0123 state the clock rule the code implements (8A);
  done-SOW regression notes record the reopen/complete lifecycle; SOW-0178
  records that X6 reversed its 2026-11-25 `jf` decision; SOW-0186 tracks the
  notify limits (12A, plus the unreadable-subdirectory limit found while
  testing).
- CI on c52c33b failed `journal_file_reached_by_two_routes_is_registered_once`
  in the Rust coverage job: the runner walked the symlink route first, so
  the "prefer the non-symlink route" rule did not hold. A probe of 9 layouts
  found the larger defect behind it (decision 13): removals reported under
  another route left deleted files registered. The registry now keeps a
  resolved-path map and matches remove and rename events through it; the
  scan keeps the first route found. Codacy flagged one test closure at
  complexity 21 (limit 20); its tail-row read moved into `readNewestRow`.
- Third bot round on 4a57878 (19 threads, 2026-12-06), implementing decision
  13 fully:
  - The scan keeps a route whose file name is not a symlink, because
    `File::from_path` takes source and status from the name (a file symlink
    `alias.journal` would register as `Source::Unknown`).
  - Alias checks re-resolve the registered route (a retargeted symlink no
    longer suppresses the file it used to reach).
  - A removal under an unregistered route drops the registered file only
    when no file exists at the resolved path any more, so a losing route or
    a retargeted directory cannot unregister a live file.
  - Removing a registered symlink route while its file survives rescans the
    watched directories, so a suppressed route takes over.
  - A rescan that reaches a registered file by another route keeps it and
    its indexed time range.
  - One alias helper serves the scan and events.
  - Docs: the seed limit states the "seed plus one" reason; the unset row
    of the options table no longer says a missing seed applies. Spec: the
    removal and rename rules as implemented, with move-out renames tracked
    by SOW-0186. SOW-0186 gained option trade-offs, pinned citations and its
    decision record; SOW-0178 records the X6 reversal under its decisions.
- Fourth bot round, on 89052f2 (3 threads, 2026-12-06); commit 9800352
  made alias checks also recheck registered routes that went through a
  symlink, because a route recorded under one target can be retargeted to
  lead to a new file (the route map key is the old target). SOW-0186 gained
  a move-out rename acceptance criterion and names the signal its re-arm
  option would use.
- Fifth bot round, on 9800352 (9 threads, 2026-12-07), decisions 14 and 15:
  - 9800352's per-file recheck is replaced by `refresh_retargeted`, run once
    per scan, before each event insert and when a symlink is created in a
    watched tree: a retargeted route is registered again with a fresh time
    range, or dropped when its new target is already registered. Alias
    checks no longer walk the registered routes.
  - Registered files record their identity (device, inode, creation time).
    A removal or rename under another route drops the registration when the
    file now at the resolved path is a different file, and a scan
    re-registers a file replaced at its registered path.
  - Spec: the symlink-only file-name fallback, when the time range is kept,
    retarget and replacement handling, and when a removal rescans (the
    sixth round corrected this: a removal also rescans when a replacement
    sits at the resolved path). SOW-0186: the move-out criterion
    needs a defined bound without an external rescan, and the rescan option
    no longer claims to cover files that come and go between two scans.
- Seventh bot round, on 314a052 (4 threads, 2026-12-09):
  - A journal-file symlink retargeted to a path that does not exist kept
    its registration and the old target's identity, so the old target's
    cached index was still served. A refresh now unregisters a symlinked
    route that no longer resolves, and an event insert skips a path that
    leads to no file, as the scan does. The suggested alternative, clearing
    the recorded identity, would not help: an unknown identity matches.
  - The spec's raw-path note no longer reads as "CACHE_VERSION stays at 4";
    the README says that passing no identity skips the check.
  - Not changed: treating a rename reported with only its old path as a
    removal does unregister the file, because `registered_route` returns the
    registration when the path is gone, so SOW-0186's option stands.
- Maintainer review of 0d1ec94 (2026-12-09, approved with three
  non-blocking comments) and one cubic comment; the user chose to fix all of
  them in this PR and request approval again:
  - Only a missing target unregisters a symlinked route; a permission, I/O
    or stale-mount error keeps it, as a rescan does (0d1ec94 had dropped it
    on any error). Event inserts likewise skip only a missing path.
  - The indexer reads the file identity again after opening it and fails
    with `IndexError::FileReplaced` when it changed, so an index never
    carries another file's identity (the old comment claimed a mismatch was
    harmless, which held only after the registry saw the replacement).
  - An event reported under an alias of a registered file now checks
    whether that file was replaced and registers it again; before, the
    alias check returned first and the old identity stayed.
  - `update_time_range` applies a result whose identity matches the file
    now at the path and records that identity, so a replacement the
    registry missed (a move into the tree, SOW-0186) costs one rebuild
    instead of one per query.
  - Cubic: the seventh-round validation text sat inside the sixth-round
    paragraph; moved to its own entry.
- Cubic round on e6fae72 (4 threads, 2026-12-09):
  - The retarget refresh resolved each moved route twice; a transient error
    on the second resolution, after the route was removed, lost the
    registration. It now resolves each route once and reuses the result.
  - The "one rebuild" claim for a missed replacement was wrong for archived
    files: the old cached index still matches the stale identity and stays
    fresh until evicted. The spec and SOW-0186 now say so.
  - Spec wording for alias events split into direct sentences.
  - Not changed: no test forces `IndexError::FileReplaced`; that needs a
    test-only hook in the indexer, and a timing-based test would be flaky.
- Master merge (2026-12-09): PR #32 used SOW-0185 for observed-time
  paging, so the pending registry SOW this SOW created is now SOW-0186
  (review replies and messages written earlier say SOW-0185).
- Sixth bot round, on 309c933 (12 threads, 2026-12-08), decisions 16 and
  17:
  - Decision 16: a journal-file symlink retargeted by a create or rename
    goes through `refresh_retargeted` (it ran only for non-journal names);
    an insert drops the file's previous route entry; a refresh that moved a
    route rescans the watched directories, so a route suppressed for the
    displaced target takes over; a retargeted route is dropped as a
    duplicate only while the registration reaching its new target still
    resolves there; a scan checks the identity of every registered file it
    reaches through any route; an event for a registered file that was not
    replaced no longer resets its time range.
  - Decision 17: `FileIdentity` is public in `journal-registry`;
    `FileIndex` records its source identity; the engine rejects a cached
    index whose identity differs from the registry's; `update_time_range`
    takes the identity and ignores a result for a replaced file;
    `CACHE_VERSION` 5 to 6. While testing, a file moved into the tree from
    outside turned out to be ignored (a one-sided rename), and removing a
    directory symlink unregisters nothing; both are older than this PR and
    are tracked by SOW-0186.
  - Wording: alias checks, the scan's growth (it sorts its files) and the
    rescan rules in this SOW and the spec; SOW-0186's Purpose and the bound
    for the later-symlink criterion.
- Maintainer review on 9800352 (2026-12-07), handled after 7deeefa:
  - Blocking: `watch_directory` was quadratic (measured up to 90 s for 4,000
    files behind a symlink). 7deeefa had already removed the per-file
    recheck; this round also removes the per-event refresh, refreshes only
    routes a scan did not just resolve, reuses the scan's resolved paths for
    alias checks and inserts, and keeps a reverse map so a removal no longer
    walks every route. Measured below: time grows in proportion to the
    number of files for the measured inputs.
  - Non-blocking: a watched directory reached through a symlink below
    another watched directory had stopped getting its own watch (`covers`
    follows symlinks since this PR), so files created behind a symlink made
    after the parent's watch were never reported. `outermost` now keeps a
    watch for such a directory, as before this PR.
  - Not new: a symlink created later under a watched parent is never
    followed; tracked by SOW-0186 with an acceptance criterion.
- Chunk 7: regression notes in SOW-0045, 0123, 0156, 0174, 0176, 0178;
  SOW-0182/0183 template repairs (SOW-0182 facts also cover files without a
  tail hint, its gate is blocked on the Go analysis rather than a
  non-existent decision; SOW-0183 records the open API-shape decision);
  `SOW-status.md`.

## Validation

Acceptance criteria evidence:

- Every inventory item is implemented with a test, or recorded without one
  where no test can show it (D, W3, R6, X11; see Follow-up mapping).
- Fail-before evidence (each fails with its fix reverted and passes with it,
  except the guards named after the list):
  A/B (Go directory and facade, Rust directory), C (Rust `FileReader`
  previous returned none), E (refresh failure: got 3, want 2), G (file,
  directory and facade), H3 (3 refreshes, want 0), F (got seqnum 7, want 6,
  both languages), X8 Rust (collected offsets beyond the real array), W2 (Go
  on a seqnum tie and a newer empty file, Rust on the newer empty file),
  R1-R5 (seven registry tests). The Go X8 test and the registry re-watch
  test are parity and regression guards that pass either way.
- D, the Rust refiltered-step error restore, has no fault-injection seam;
  it is untested and covered by review only.
- PR #31 review round (2026-12-05/06), each failing with its fix reverted:
  Go `TestPostingLinkInsideCurrentArrayIsRejected` (StepBack returned a row
  from a fake array), `TestBackwardEntryArrayLinkOverCurrentArrayIsRejected`
  (open succeeded), `TestUnusedEntryArrayLinkIsNotChecked` (open failed);
  Rust `backward_entry_array_link_over_current_array_is_rejected` (collected
  a seventh, garbage offset), `live_listing_outgrowing_cached_size_is_not_rejected`
  (`InvalidOffsetArrayOffset` after 85,292 offsets),
  `recreated_armed_directory_keeps_receiving_files`,
  `dropping_vanished_symlink_watch_keeps_its_target_armed`,
  `deep_symlink_does_not_hide_shallow_directory`,
  `journal_file_reached_by_two_routes_is_registered_once`,
  `rescan_keeps_files_it_cannot_inspect` (unit), and after decision 13 the
  rewritten `journal_file_reached_by_two_routes_is_registered_once` (5
  directory-name layouts; without the route map a deleted file stays
  registered in layout m/n), and in the third round, each failing with only
  its fix disabled: `symlinked_directories_and_files_are_followed` and the
  two-route test (file-symlink route kept), `deleting_registered_symlink_route_keeps_surviving_route`,
  `rescan_by_another_route_keeps_indexed_time_range`, unit
  `retargeted_route_is_not_an_alias` and
  `removal_under_other_route_keeps_existing_file`; in the fourth round the
  retargeted test's new assertion (the retargeted route now aliases its new
  target) failed with the symlinked-route recheck disabled; that assertion
  moved to `retargeted_route_is_registered_again` in the fifth round, where
  each new test fails with only its fix disabled: unit
  `retargeted_route_is_registered_again` and
  `route_retargeted_to_registered_file_is_dropped` (refresh disabled),
  integration `retargeted_symlink_route_drops_old_time_range` (6/6 runs
  fail without the symlink-creation refresh, 6/6 pass with it), unit
  `replaced_file_drops_registration_under_other_route` (identity check in
  removal matching disabled) and integration
  `rescan_drops_time_range_of_replaced_file` (scan identity check
  disabled). Maintainer round: `symlinked_child_added_later_keeps_its_own_watch`
  fails 3/3 with the symlink check in `outermost` disabled and passes 3/3
  with it; `retargeted_symlink_route_drops_old_time_range` still passes
  after the per-event refresh was removed (the symlink-creation refresh
  covers it). The renamed-alias event
  assertion (a symlink with another name created later) was fixed in
  4a57878 and has no separate fail-before run. Guards that pass either
  way: Rust `filtered_previous_from_past_end_recovers_damaged_tail` (#34: a
  freshly installed filter refreshes recovery first and an installed one
  answers from cached state, so no fixture reaches the unrecovered probe;
  the fix is covered by review), and the Rust posting-count overlap check
  (#28: an overlapping link lands on a slot whose type byte is a multiple of
  8, never ENTRY_ARRAY, so the header check rejects it first; kept for parity
  with Go).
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
- PR #31 review round (2026-12-06): `CGO_ENABLED=0 go test ./...` and
  `CGO_ENABLED=1 go test ./...` pass; `cargo test --workspace` passes; the
  log-writer lib suite passes with 4 threads; the registry suite passed
  three times in a row; duplication gate OK (4,310 production lines, no new
  duplication); 16 wiki pages validated; SOW audit clean. `cargo clippy
  --workspace` fails on pre-existing lints in the legacy
  `jf/journal_file/src/file.rs` (untouched; CI runs no clippy), and no
  clippy finding in the changed crates is on a changed line.

Real-use evidence:

- Interoperability with the pinned v262 oracle
  (`.local/sow0045-oracle/systemd-v262-build/journalctl`, `systemd 262`):
  reader hardening PASS (552 observations), directory matrix PASS, mixed
  directory 42/42, journalctl query matrix 3,590/3,590.
- Third round (registry, docs, SOWs): registry suite passes 3 times in a
  row; `cargo test --workspace` passes; no clippy finding on a changed
  line; `cargo fmt --check` clean; duplication gate OK; 16 wiki pages
  validated. Go code is unchanged in this round (CI passed it on 4a57878).
- Fifth round (registry, spec, SOWs, 2026-12-07): registry suite (56 tests)
  passes 3 times in a row; `cargo test --workspace` 798 passed, 0 failed;
  `cargo fmt --check` clean; no clippy finding on a changed line (the two
  `redundant_field_names` warnings in `update_time_range` predate it);
  duplication gate OK after test setup moved into shared helpers; lizard
  reports no function above 20 (`reconcile` 15). CI passed 9800352 (33
  checks, wiki publish skipped).
- Maintainer round (2026-12-07): registry suite (57 tests) passes 3 times in
  a row; `cargo test --workspace` 799 passed, 0 failed; fmt clean; clippy
  findings only in code this round did not change; duplication gate OK;
  lizard clean. `watch_directory` on one directory of N empty archived
  journal files, release builds, same host, best of 3, base 7f89127 vs this
  round (the maintainer's method; harness kept under `.local/bench-reg/`):

  | files | symlink on path | base | 9800352 (maintainer) | this round |
  |---|---|---|---|---|
  | 1,000 | no | 11 ms | 142 ms | 22 ms |
  | 1,000 | yes | 11 ms | 5.6 s | 27 ms |
  | 4,000 | no | 48 ms | 2.1 s | 89 ms |
  | 4,000 | yes | 57 ms | 90.4 s | 128 ms |
  | 10,000 | no | 147 ms | - | 308 ms |
  | 10,000 | yes | 161 ms | - | 337 ms |

  For these inputs time grows in proportion to the number of files (the
  scan also sorts the files, O(n log n), which these sizes do not show).
  The remaining cost over base is
  per file, paid once at registration: one path resolution (about 90 ms
  per 10,000 files; decision 13 registers each file once by its resolved
  path, as systemd keys files) and one `stat` for the file identity (about
  70 ms per 10,000 files; decision 15). Accepted as the cost of those
  decisions; a later scan of already registered files adds one `stat` per
  registered file for the replacement check.
- Sixth round (registry, index, engine, spec, SOWs, 2026-12-08): registry
  suite (63 tests) passes 3 times in a row; the engine test
  `replaced_file_is_not_served_from_the_old_files_cached_index` passes 3
  times in a row; `cargo test --workspace` 807 passed, 0 failed; fmt clean;
  clippy has one finding in a touched crate, `items_after_test_module` at
  `repository/file.rs`, which predates this PR; duplication gate OK; lizard
  clean. Each new test fails with only its fix disabled:
  `replaced_file_is_not_served_from_the_old_files_cached_index` (engine
  identity check), `time_range_from_replaced_file_is_ignored`
  (`update_time_range` guard), `retarget_restores_suppressed_route_to_old_target`
  (journal-file symlink refresh, and separately the rescan after a move),
  `dead_registration_does_not_hide_retargeted_route` (route validation),
  `overlapping_scan_drops_time_range_of_replaced_file` (identity check for
  reached files) and `reinserted_route_drops_previous_resolution` (insert
  drops the previous route). `retargeted_journal_file_symlink_drops_old_time_range`
  also passes with the symlink refresh disabled, because the identity check
  catches the same case; it guards the end-to-end behavior. The scan
  benchmark (same method, best of 3, same session) shows no regression
  against the previous round's ratio: 10,000 files 146 ms vs base 74 ms
  without a symlink, 172 ms vs 93 ms with one (the host ran faster than on
  2026-12-07, so compare ratios, not absolute times).
- Seventh round (2026-12-09):
  registry suite (65 tests) passes 3 times in a row; `cargo test
  --workspace` 815 passed, 0 failed after the master merge, and `go test
  ./journal/...` passes; `journal_file_symlink_retargeted_to_dangling_path_is_unregistered`
  fails with either change disabled; clippy has no finding on a changed
  line; duplication, lizard and audit clean.
- Maintainer approval round (2026-12-09): registry, index and engine suites
  (189 tests) pass 3 times in a row; `cargo test --workspace` and gates as
  listed in the execution log. Each registry fix fails its own new test when
  disabled: `unresolvable_symlink_route_keeps_registration`,
  `replacement_seen_through_alias_reregisters_file`,
  `time_range_for_current_file_is_applied_before_replacement_event`. The
  indexer's second identity check has no deterministic test: the window is
  between two `stat` calls around the open, and the SDK has no fault hook
  there; review covers it.
- Decision 13 change (registry only): the registry suite passed 5 times in
  a row; clippy has no finding on the changed lines; `cargo fmt --check`
  clean; duplication gate OK; lizard reports no function over 20 in the
  Go test file Codacy flagged.
- PR #31 review round, same oracle (2026-12-06): reader hardening PASS (552
  observations, 18 s), directory matrix PASS (40 s), mixed directory 42/42
  (17 s), journalctl query matrix 3,590/3,590 (212 s).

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
     because watch changes are rare and correctness needs it. PR #31 round:
     dropping a vanished armed directory now takes the same path.
  6. A subdirectory the scan cannot read is now skipped instead of failing
     the whole watch, as the Netdata plugin skips it; documented in
     `scan_journal_files`.
  7. PR #31 round: alias checks are one lookup of the file's resolved path
     in the registry's route map, reusing the path the scan resolved.
     Retargeted routes are found by resolving only the symlinked routes a
     scan did not just resolve, once per scan and on symlink creation, so
     the work per scan no longer grows with the square of the number of
     journals (9800352 did; measured above), apart from sorting the scanned
     files. A retarget that moved a registration also rescans the watched
     directories, which is rare. Replacement checks add one `stat` per registered file
     per scan and one per removal under another route. Scans resolve each
     journal file once.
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

Follow-up mapping (PR #31 review round):

- Fixed: #46, #7/#32, #30, #28, #34, #4/#33/#41, #38, #10/#35, #11/#47,
  #31, #48, #29 (10A, revised by 13A; a follow-up reply corrects the
  route claim), #17, #2/#37/#45, #5/#27, #19/#42, #22, #20, the
  clock wording (#0, #8, #9, #14, #23, #44), and the SOW/spec items.
- No change: #43 (the ledger's 3,587 is the 2026-11-01 run, labeled
  "Earlier"); #39 (the guard it asks to test is unreachable in the recovery
  count; the meaningful test is on `appendNode`).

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

- A bound computed from cached state (the reader's file size) must be
  re-read before it rejects anything on a live file; a test that grows the
  file under an open reader catches it.
- A filesystem-order-dependent behavior needs a test over several
  directory names: the local filesystem walked the direct route first, the
  CI runner the symlink route, and one layout hid the defect.
- A guard test must fail with only its guard removed; two fixtures here
  failed earlier for unrelated reasons and proved nothing.
- A "treat unknown as covered" shortcut hid two different states (missing
  and uninspectable) with opposite correct answers; the registry now names
  each state, and tests cover both.
- Existence checks on lexical `..` paths depend on directories outside the
  watched tree; use the watch's own removal event for them.
- Run the duplication gate before each commit, not only at PR time: a field
  added to a copied block grows the copy.

## Followup

- SOW-0186 (pending): notify-initiated watch loss on shared inodes, and
  notify's recursive watch failing on an unreadable subdirectory.
- Pending SOWs touched here (SOW-0165, SOW-0182, SOW-0183) keep their own
  scope.

## Regression Log

- None.
