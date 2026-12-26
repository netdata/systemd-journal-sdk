# SOW-0193 - Forward Pages Over Overlapping Files

## Status

Status: completed

Sub-state: completed the ordered-journal opt-in and per-file batch stop
on 2026-12-26. The last two regression sections supersede the earlier
generic paging designs.

## Requirements

### Purpose

A user who pages through Netdata logs sees every stored entry, in both
directions, whatever the files of the queried sources look like.

### User Request

On 2026-12-25 the user asked to fix the skipped rows in Go and Rust. They were
found while checking SNMP trap logs of several trap jobs in Netdata.

### Assistant Understanding

Facts:

- Forward `data_only` pages without `delta` and `tail` can leave out rows of a
  file that starts earlier than another file and ends later. The next page
  starts after them, so paging never returns them.
- It happens with a correct clock. It needs files that overlap in time, such as
  those of two Log chains, one with a rotation or a restart.
- Backward pages, full answers, `delta` and `tail` are not affected.

Unknowns:

- None.

### Acceptance Criteria

- Forward and backward pages return the rows that the stored entries require.
- A page does not read a file whose entries are all beyond a full page.
- Go and Rust give the same pages.

## Analysis

Sources checked:

- `go/journal/netdata.go`, `rust/src/journal/src/netdata.rs`, both Explorer
  row selections, `systemd-journal-plugin-facets.md` and `product-scope.md`.
- `netdata/netdata @ cebcf39e57`,
  `src/collectors/systemd-journal.plugin/systemd-journal-execute.h:490-500`:
  the C plugin uses the first entry time only to select files for the window.
  It has no such early stop.

Risks:

- Reading more files than needed would slow down forward pages.

## Pre-Implementation Gate

Status: ready

For regressions, follow the dated plans below. The latest gate covers the
per-file batch stop for opt-in ordered forward paging.

Problem / root-cause model:

- The files of a query are in the order of their last entries. After each file,
  a full page ended the loop when the next file could not add rows to it.
- For backward pages this is right: later files end even earlier. For forward
  pages the decision uses the first entry, and the order says nothing about it.
  A long file that starts early can follow a short one that starts late.
- Present since the Netdata function wrapper was added (2a23b41f in Go).

Affected contracts and surfaces:

- Rows of `data_only` pages, and `_journal_files.matched` for them. No change to
  request or response fields, public types, file format or caches.

Existing patterns to reuse:

- The header times and the slack of each file, already collected for the order.

Risk and blast radius:

- The Netdata Logs queries of both SDKs. A wrong decision would lose rows, so
  pages are compared with answers computed without the SDK.

Sensitive data handling plan:

- Synthetic journals only.

Implementation plan:

1. Decide before each file whether it can add rows to a full page, and leave
   out only this file. This removes the decision about the files after it.
2. Test paging over overlapping files, and the number of files read, in both
   languages.

Validation plan:

- The failing tests first, both suites, and random histories compared with
  computed pages and between the languages.

Artifact impact plan:

- Specs: the paging rules of the plugin spec. Both status ledgers.
- No change to `AGENTS.md`, project skills or the guide: they do not describe
  the file loop, and the documented paging contract now holds.

Open-source reference evidence:

- See Analysis.

Open decisions:

- None. Go and Rust change together.

## Implications And Decisions

No user decision was needed. Sorting forward files by their first entries would
also have allowed the early stop, but not with a different slack for each file.

## Plan

Follow the two steps in the gate.

## Execution Log

### 2026-12-25

- Added the tests. Both failed: the rows of the long file at 4 and 50 seconds
  were never returned.
- Replaced the check of the next file with a check before each file. The last
  row of a full page is its boundary, because merged rows are in page order.

## Validation

Acceptance criteria evidence:

- `TestNetdataForwardPagesReadALongFileAmongShortOnes` and
  `netdata_forward_pages_read_a_long_file_among_short_ones` return all rows.
  The first page reads two of four files.
- Random histories of one to four Log chains with rotations, 240 histories and
  2,168 files, against pages computed from the written entries. Go: 0 of 1,456
  pages by timestamp and 0 of 1,920 by observed time differ. Before: 78 and 114.
- Rust on 120 of these histories: 0 of 744 pages differ, before 38. All 960
  pages equal those of Go.

Tests or equivalent validation:

- `go vet ./journal`, `go test -count=1 ./...`, and
  `go test -race -run 'Test(Netdata|QueryCloses|Explorer)' ./journal` passed.
- `cargo test --locked -p systemd-journal-sdk` on Linux x86_64 with Rust 1.91:
  270 passed. Formatting passed. Clippy reports the same number of warnings for
  `netdata.rs` as before.
- `tests/netdata_function/run_anchor_regression.py` passed its four scenarios
  for both wrappers.

Real-use evidence:

- Netdata's SNMP trap writer and Logs Function, two jobs for 20 hours, one of
  them restarted: pages of newer rows left out 59 to 69 of 120 rows of the quiet
  job. With this change they left out none. PostgreSQL Plan Changes showed 9 of
  11 rows, now 11.

Performance:

- A skipped file costs two comparisons and is not opened. A page reads more
  files than before only where another file can hold rows of the page.

Reviewer findings:

- Self-review covered deadlines and cancellation: a file that is left out does
  not mark a full page as partial, as before. An unreadable file has no first
  entry time, so a forward page still tries it.

Same-failure scan:

- No other loop decides about later files. The stop inside one file and the one
  of `delta` queries look only at entries of that file.
- In the default mode, rows with a delayed `_SOURCE_REALTIME_TIMESTAMP` are
  taken from one file in journal order. This is the known limit of that mode.
  Observed-time paging does not have it. Not changed.

Sensitive data gate:

- Synthetic data only. No private paths or identifiers.

Artifact maintenance gate:

- Updated `systemd-journal-plugin-facets.md` and both status ledgers. Reasons
  for the other artifacts are in the gate above.

## Outcome

Forward pages return every row of files that overlap in time.

## Lessons Extracted

An early stop is only valid for the key that orders the list. Test paging with
several chains and rotations: one chain never shows this.

## Followup

None in this repository. Netdata gets the fix when it updates its dependency.

## Regression - 2026-12-25

The user requested a separate fix commit on PR #40 for both SDKs, with
regression tests. At 2516dc61, forward `data_only` paging with `last=2`
returns six of seven rows from four journals. The base returned all seven.
The new loop can skip a distant file and merge another overlapping one.
Every merge adjusts duplicate timestamps for display. In the next merge
the adjusted row falls outside its original boundary group and the
exclusive anchor then prevents it from returning on the next page.

The original test used distinct timestamps. The existing tie tests did
not exercise a subsequent merge after adjusting a same-file duplicate.

Plan and risk

- Reproduce the loss through real queries in both SDKs. Include forward
  and backward pages and check the existing display adjustment.
- Keep the original timestamps for sorting, retaining the entire boundary
  group and deciding which files to scan. Apply the existing adjustment
  once after the last merge. Preserve file filtering, cursor semantics,
  the response shape and the public API.
- Validate the Go suite, query race tests, Rust SDK, cross-language page
  walks, anchor scenarios, formatting, duplication and audit. Use synthetic
  data only. Review the paging spec and ledgers. Delayed source timestamps
  beyond the learned slack are independent of this regression.

Fix and validation

- Go and Rust now adjust same-file display timestamps once when the file
  loop ends. The merge and file eligibility checks use the original row
  times. This removes a pass over retained rows at each intermediate
  merge without changing reader lifetime or adding storage.
- The new on-disk tests in both SDKs use four files with three rows tied
  at 10 seconds, two in the same file. Before the fix each test returned
  six of seven rows. Both now pass, including the one-microsecond
  display adjustment in each direction.
- The two Function wrappers returned all seven distinct messages exactly
  once for forward pages of two and backward pages of three in full,
  `data_only` and delta queries. Across eight page walks the SDKs agreed
  on all 23 pages, including the original long-file case. Both passed
  all four scenarios in `tests/netdata_function/run_anchor_regression.py`.
- From `go/`, `go test -count=1 ./...`, `go vet ./journal` and
  `go test -race -count=1 -run 'Test(Netdata|QueryCloses|Explorer)' ./journal`
  passed. On Linux arm64, `cargo test --locked --offline -p systemd-journal-sdk`
  passed all 271 tests. Formatting, whitespace and duplication checks passed.
- Self-review found one production adjustment call per language after all
  merges. File eligibility, anchor comparisons and payload reads keep
  their existing owners. No process or host access was added. The tests
  use synthetic entries and the evidence contains no private data.
- Clarified the final adjustment in `systemd-journal-plugin-facets.md`
  and updated both ledgers. The existing public paging contract and
  workflow are unchanged, so the README, guide, help, project skills and
  `AGENTS.md` need no change. The SOW audit reported
  `SOW initialization complete and clean`. No open findings remain for
  this regression.

## Regression - 2026-12-25

The user requested two separate fixes in Go and Rust, with regression
tests and benchmarks. Keep delayed source-time selection in issue #42
independent. Pre-implementation gate ready.

1. At f3a3f6d7 a file with two entries at T fills a forward page of two.
   Another file holds T+1 microsecond. The final display adjustment sends
   T+1 as the exclusive anchor, hiding the other entry. The backward mirror
   hides T-1. Both wrappers lost a row at page sizes 2 and 200 in full,
   data-only and delta queries. The base dab5e035 returned all rows. Earlier
   tests left a gap or had another file supply the unadjusted anchor.
   Keep the raw merge order. Use the existing page window to bound display
   adjustments before the nearest excluded timestamp. Preserve safe gaps.
2. With a full backward page, a file outside the five-second slack can
   precede a still older file with a learned delay of 120 seconds. Using
   the same loop in both directions made both SDKs examine 100,200 rows
   instead of 200. Prior tests had uniform slack. Restore the backward
   stop on descending file tails and keep the per-file forward decision.

Verify red then green public queries, both directions, gap and displacement
cases, stable counters and repeated pages, a stateful backward workload,
the overlap tests, shared anchor comparisons, suites, formatting, docs,
duplication and audit. Use generated journals only. No new public types,
dependencies, cursor fields, file format or stored indexes. Update the
paging spec and both ledgers. No outstanding design decisions.

### Anchor fix and evidence

- The existing page heap tracks one inclusive display limit. A rejected
  match can tighten it. When a replacement moves the raw boundary, the
  previous boundary is now the closest excluded timestamp. Equal heap
  replacements do no work. The final display pass stops at the limit.
  Incomplete or subsampled pages use the raw edge. No extra scan, sort,
  per-row metadata or public field is needed.
- The adjacent and displaced public page walks failed before the fix.
  Both SDKs now pass those walks, the wider gaps and cross-file boundary
  expansion. The two wrappers returned all distinct messages once in
  24 walks covering both directions, sizes 2 and 200, full, data-only
  and delta requests. Each 200-row first page examined 201 rows.
- The forward benchmark at 200 rows took 0.80 ms/request in Go and a
  median of 1.06 ms in release Rust on arm64. These are local timings.
  The workload checks the returned anchor on every request.
- Linux passed 272 Rust tests. The three macOS failures also reproduce on
  f3a3f6d7 (group 0 resolves to wheel and a non-UTF-8 filename is rejected).
  Focused Go and Rust tests, documentation examples, wiki and duplication
  checks passed. The final suite will include the backward scan fix.
- The same-failure check found a separate per-file batch limit on the
  base and the PR. SOW-0196 tracks it. Expanding one file beyond the page
  size requires a separate resource decision.

### Backward scan fix and final validation

- At b16b4a62 both SDKs opened a second file on a full backward page.
  The tests now verify one file and 200 rows examined. The full request
  still examines all 329 rows of the three files and returns the same
  page. Both language benchmarks also check that the 100,000 older
  rows stay outside the scan.
- With a full query first to learn a 120-second delay, a subsequent
  backward data-only query examined 100,200 rows at f3a3f6d7 and 200
  after the fix, matching dab5e035. The responses had 200 rows with
  identical first and last times and no partial flag. Local arm64
  medians in milliseconds, six alternating runs of nine timed requests
  after warm-up, were 13.09 to 0.76 in Go and 16.03 to 0.98 in Rust.
  The corresponding base medians were 0.75 and 0.99.
- For the 200-row forward benchmark, eight alternating runs comparing
  f3a3f6d7 with the fixes gave medians of 0.70 to 0.70 ms in Go and
  1.05 to 1.06 ms in Rust. Go reported 16,806 allocations in both
  builds. The timings overlap. Only the expected anchor differed in
  the benchmark assertions.
- Go passed `go vet ./journal`, `go test -count=1 ./...` and
  `go test -race -count=1 -run 'Test(Netdata|QueryCloses|Explorer)' ./journal`.
  Linux arm64 passed 273 tests in `cargo test --locked --offline
  -p systemd-journal-sdk`. Both manual Rust benchmarks passed in release
  mode. All four shared anchor scenarios passed with both wrappers.
- The final wrappers passed the 24 adjacent walks and 18 walks of the
  original overlap and cross-file tie fixtures. Another 48 walks on
  dense four-file inputs agreed on messages and timestamps per page
  and matched independent page sizes under the existing per-file cap.
  A tie can also straddle that cap after a distinct row. This is the
  SOW-0196 limit, present on the base as well.
- Review traced both file comparators, Explorer callbacks, raw retention,
  the final display pass, counters and the other stop conditions. Descending
  file end times justify the backward stop. The forward loop must continue.
  Full, delta and tail requests bypass this file shortcut. Source-time
  selection, sampling policy and per-file limits are unchanged. Issue #42
  remains independent.
- Formatting, whitespace, duplication, 16 wiki pages, all 39 documentation
  examples and the SOW audit passed. Synthetic fixtures only. No private
  paths, credentials, host access or process launches were introduced.
- Updated the paging spec, query guide, benchmark instructions and status
  ledgers. Existing instructions, skills, README and CLI help need no
  changes because workflows and public interfaces are unchanged.

## Regression - 2026-12-25

At 44c42084, the user requested two Go and Rust fixes with tests and
benchmarks in separate commits. Pre-implementation gate ready. The user
approved leaving duplicate timestamps equal when an adjustment is unsafe
and using commit bounds for observed-time file pruning.

1. The final display pass only knew about excluded matches it had seen.
   A file starting five seconds and one microsecond beyond T can contain
   T+1 within the allowed delay. Skipping it and shifting a duplicate T
   onto T+1 lost the row. At the lower window bound a duplicate T became
   T-1, which reset the next anchor and repeated the page. A continuation
   at T itself sent an inverted range to Explorer. Cross-file ties could
   also display as 107, 106, 107 on a backward page. Earlier tests used
   interior bounds, omitted the slack edge and expected the inversion.
   Bound adjustments by the query window, skipped files and adjacent
   retained rows. Preserve raw merge order, safe display gaps and valid
   empty continuations without extra journal reads.
2. Observed-time pages use unique commit times as cursors. The file loop
   still applied source-time slack. A learned delay of 120 seconds admitted
   a later archive after the middle file was skipped. Both SDKs examined
   100,200 rows instead of 200. Previous benchmarks covered backward
   paging and default timestamps. Use commit bounds on full observed-time
   data pages and preserve the incident filter, full, delta and tail scans.

Verify failing and passing public requests, page walks with distinct
messages, file and row counts, timings, Go and Linux Rust suites, query race
tests, anchor scenarios, docs, duplication, formatting and SOW audit.
Update the paging spec, query guide, benchmark instructions and status
ledgers. Synthetic journals only. No public API change, new dependency,
per-file expansion (SOW-0196) or change to delayed row selection (#42).
The previously observed counter discrepancy also occurs on the base and
is outside these two fixes. No open decisions.

### Display and anchor validation

- At 44c42084 both SDKs failed the three public tests for ordered ties,
  the window edges and the first skipped file. The tests now pass. The
  previously inverted test expectation now requires equal timestamps
  when moving a duplicate would place it past another file's row.
- The page window bounds the displayed anchor by the requested interval,
  rejected matches, displaced boundaries and the closest possible timestamp
  of each skipped file. A linear pass over consecutive rows from each file
  respects the next file's timestamp. No extra sort, I/O or per-row storage.
  A continuation with no remaining time range avoids an invalid file query.
- Both wrappers passed 36 walks of the review cases, including page sizes
  2 and 200 at exactly five seconds of delay. The first page skipped the
  second file and the next page returned its row. At the lower window
  edge the 201-row page terminated without file errors. Another 42 walks
  covered adjacent times, overlap and ties. All 48 dense four-file walks
  matched the independent per-file batch counts, maintained display order
  and agreed across SDKs.
- On local arm64 the new 201-row cross-file benchmark took 1.00 ms per
  Go request and a median of 1.23 ms in release Rust. The 200-row adjacent
  benchmark used 16,806 Go allocations, unchanged. Both checked output
  during measurement. Focused tests, Go vet and duplication checks passed.

### Observed-time pruning and final validation

- At 8d756efd the two new public request tests examined 328 entries on
  the first observed-time page after a full query learned a 120-second
  delay. Both now examine only the 200 entries in the first file. Page two
  reaches the delayed match in the third file. Full and delta queries each
  count 201 matches.
- Compared identical synthetic journals on local arm64 with a 100,000-entry
  later file outside the incident. Six alternating runs per build each
  measured nine warm requests after learning the delay. The median of those
  medians was 0.68 ms Go and 0.98 ms Rust at dab5e035, 26.65 ms and 28.44 ms
  at 44c42084, and 0.71 ms and 0.97 ms with the fixes. Rows examined fell
  from 100,200 to 200, matching the base. Page length and first and last
  commit cursors agreed on all three builds.
- All four paging benchmarks passed per SDK. The checked-in observed-time
  case includes a delayed match. It took 0.78 ms in Go and a median of
  1.12 ms in release Rust. The cross-file tie case took 0.92 ms in Go
  and a median of 1.27 ms in release Rust.
- The full Go suite and query race tests passed. Linux arm64 passed 276
  Rust SDK tests with four manual benchmarks run separately. Both final
  wrappers passed all four shared anchor scenarios and the 126 page walks
  above. Formatting, whitespace, 16 wiki pages, 39 documentation examples
  and the SOW audit passed. The duplication check flagged repeated Rust
  fixture setup. Reusing the test file constructor cleared the check
  without changing its baseline.
- Final review traced selection, merge, timestamp adjustment, exclusive
  anchors and both directions of file pruning in each SDK. The file loop
  now uses the same commit clock as observed-time Explorer queries. The
  incident filter still uses source time. Full, delta and tail requests
  bypass the file shortcut. Default source-time selection (#42) and the
  per-file limit (SOW-0196) remain separate. No new blocking findings.
- Updated the paging spec, query guide, benchmark instructions and status
  ledgers. Instructions, skills, top-level README and CLI help remain
  accurate because the workflow and public interfaces are unchanged.
  Only synthetic test data was added. No secrets, host access, external
  processes or new dependencies were introduced.

## Regression - 2026-12-25

At fc7b4f5f the user approved decisions 1A and 2A for both SDKs. Keep PR
40 in draft. Commit the changes separately. Pre-implementation gate ready.

1. Adjusting the displayed edge required predicting the next timestamp.
   The same three ties in x.journal and x/a.journal gave Go and Rust
   different anchors because path ordering determined which file came
   last. Previous tests used flat paths. D1A keeps the raw edge, including
   when a gap would allow a shift. Adjust only interior single-file ties,
   strictly inside the next gap. Sort paths consistently in both languages.
   Keep the existing API, observed-time cursors and per-file batch limit.
2. Returning early for an empty continuation bypassed FIELD enumeration,
   zero-count options and cancellation. The prior check covered rows and
   file errors only. Skip the exhausted row scan inside the file lifecycle.
3. On a full forward page the scanner admitted a later overlapping file
   but kept reading far beyond its fixed batch. With 200 rows in the
   first file it examined 100,201 rows in the three-file example. Previous
   benchmarks used later files that were entirely excluded. D2A stops at
   the actual retained batch limit for subsequent files on a full forward
   non-tail data-only page without delta. Test with and without full-text
   search (FTS), including an all-miss tail. Measure time, rows and
   allocations. Evaluate metadata-only lookahead separately. No new input
   guarantee. A clock rollback makes a single late timestamp insufficient
   evidence to stop, and source-time slack cannot prove an unseen delay.

Verify the reproductions before and after each change. Exercise both SDKs
with on-disk files, nested paths, adjacent and mixed ties, control callbacks,
overlaps, filters and increasing tail sizes. Recheck full, delta, tail and
observed-time behavior. Run the SDK and race tests, shared anchor and page
walks, benchmarks, duplication, formatting, docs and audit. Update the
paging spec, guide, benchmark instructions and status ledgers. Delayed
source selection (#42) and per-file tie expansion (SOW-0196) stay
independent. No open decisions.

### D1A validation

- At fc7b4f5f both languages shifted the boundary across a safe gap and
  shifted an interior row onto the next timestamp. Rust also shifted a
  mixed group in the nested-path fixture. The new and updated tests now
  pass. Go and Rust order ties by whole path and cursor. The linear
  display pass visits only retained rows, with no lookahead beyond them.
- Focused Go and Rust tests and the duplication check passed. Linux
  arm64 passed 277 SDK tests. The three known macOS failures for group
  names and non-UTF-8 paths also occurred in the native run.
- Local arm64 benchmarks for adjacent timestamps and mixed ties passed.
  Go took 0.90 and 0.97 ms per request with 16,806 and 18,057 allocations.
  Release Rust medians were 1.11 and 1.22 ms. These are local samples.

### Exhausted window validation

- At 77b08661 both SDKs returned 200 for a pre-cancelled empty page.
  The public tests now verify 499, a partial timeout response, one
  file-end progress report, zero rows examined, FIELD-based columns,
  histogram and a zero-count priority option.
- Both wrappers retained the _COMM column, zero-count PRIORITY options
  and no file errors on the three-file shared anchor case. The nested
  path and tail fixtures agree on original page edges. Go Netdata tests,
  83 native Rust Netdata tests and the duplication gate passed.

### D2A validation and final review

- At 0564a066 both SDKs examined 713 rows for two 200-row batches
  with a 512-entry tail. Now they examine 400 without a filter or with
  all hits, and 401 after one initial miss. A rollback after a high
  timestamp still contributes an earlier row after the anchor. The stop
  check counts retained rows, including in the combined Explorer scan.
- A first version missed a 42-second delay after the second retained
  row in a stateful request. Both public regression tests reproduced it.
  Keep the old scan when the caller can still learn a larger delay.
  With state below the cap, use the existing FIELD lookup on complete
  snapshots only. Missing indexes, errors, live readers, incomplete
  recovery and source-bearing files keep the normal scan. Both tests
  now report 42 seconds. Selection by source time remains unchanged.
- Local arm64 results with 100,000 later entries and caller-owned state.
  Compared 0564a066 against this change with identical benchmarks, relaxing
  only the work limit on the old build. Five alternating runs per build,
  median milliseconds per request. Go used 300 ms samples. Release Rust
  used the median of 21 requests per run. Separate binaries were used
  after discarding a comparison that reused a Cargo target.

  | Search | Go before | Go after | Rust before | Rust after | Rows before | Rows after |
  | --- | ---: | ---: | ---: | ---: | ---: | ---: |
  | None | 19.75 | 2.31 | 23.43 | 1.11 | 100201 | 400 |
  | All hits | 21.40 | 2.29 | 24.40 | 1.13 | 100201 | 400 |
  | First miss | 19.58 | 2.29 | 25.87 | 1.11 | 100201 | 401 |
  | No hits in last file | 18.87 | 18.79 | 25.21 | 25.34 | 100201 | 100201 |

- Go used 5.18 MB and 18,924 allocations per unfiltered request,
  down from 13.56 MB and 18,940. No-hit requests still used 13.42 MB
  and 17,322 allocations. The small no-hit timing differences overlap
  run-to-run variation. All five paging benchmarks passed per SDK,
  including the 1,000-entry overlap variant.
- Rejected an experimental lookahead in a scratch build. On a known
  source-free fixture a scan of all remaining ENTRY headers after 200
  candidates reduced no-hit time to 3.58 ms in Go and 7.91 ms in Rust.
  With just one miss it still read the entire suffix, taking 3.63 ms and
  8.00 ms. A single high timestamp cannot prove there is no rollback.
  SOW-0197 tracks sparse search costs separately. Per-file ties that
  exceed the existing limit remain in SOW-0196.
- Checked ordering, anchor exclusion, metadata, cancellation and both
  Explorer scan paths. The original boundary never shifts. Full, tail
  and delta requests and public Explorer controls keep their traversal
  rules. Reusing the common Rust stop predicate removed a new duplicated
  block. The duplication check passed without changing the baseline.
- Both wrappers passed four shared anchor scenarios and 126 page walks.
  Checked nested paths, clock rollback, filtered pages, cancellation and
  zero-count options. On the real no-RTC journal, default paging returned
  the same identities as dab5e035 in both SDKs, 1,881 forward and 1,600
  backward against a 1,922-row single query. That discrepancy remains #42.
- Go vet for journal, the full Go suite and query race tests passed.
  Linux arm64 passed all 281 Rust SDK tests. On macOS, 115 focused Rust
  tests passed excluding the three known platform failures listed above.
  Formatting, whitespace, 16 wiki pages, 39 documentation examples and
  the pre-close SOW audit passed.
- Updated the query guide, compatibility spec, benchmark instructions and
  both status indexes. No changes to the top-level README, CLI help,
  AGENTS.md or skills were needed. Public interfaces and development
  procedures are unchanged. Only synthetic fixtures and aggregate results
  were added. Checked both languages for process launches, host reads,
  sensitive data and new dependencies. None were added.

## Regression - 2026-12-26

### Pre-Implementation Gate

Status: ready

Decision 1A. The user chose explicit ordered-journal paging for Go and
Rust on draft PR #40. Keep the existing timestamp presentation and API
defaults from dab5e035. Leave Netdata integration for a follow-up.
Delayed source ordering (#42) stays separate.

The files are sorted by last entry. The start of the next file cannot
exclude a later long file. The four-file case loses entries 4 and 50
after forward anchor 102. The generic redesign at f39b498e changed the
display of same-file ties, could skip a file after a clock rollback and
examined 100,201 rows in the sparse search. The earlier walks missed
row identity in the table, a rollback near the slack boundary and the
cost of a suffix without hits. Neither header endpoint proves ordering.

1. Back out the superseded query, Explorer, test and documentation changes
   in a follow-up commit. Keep the investigation and pending work.
2. Add WithOrderedJournalPaging and with_ordered_journal_paging, following
   the existing opt-in query pattern. Each selected file must have strictly
   increasing commit times and page by commit time without a source override.
   Files can overlap or tie. For forward data-only pages without delta or
   tail, check each file against the full page's inclusive upper edge and
   reuse Explorer's time bound with zero slack. A wrong caller guarantee
   can lose rows. Leave the merge, presentation and other modes alone.
3. Test public requests in both SDKs with on-disk files, page walks,
   ties, anchors, filters and state. Benchmark dense and sparse searches,
   increasing tail sizes and row work. Check unchanged modes, the shared
   anchor suite, SDK tests, race tests, docs, duplication and audit. Use
   synthetic journals and aggregate evidence only. Self-review the entire
   diff and record findings. Update the query guide, spec, benchmark
   instructions and both ledgers. No workflow or file format changes.

No open decisions. The implementation uses SDK sources and fixtures.

### Ordered paging validation

- At 0ef5c3c1 the SDK code matched dab5e035. Both public regression
  cases failed in both languages before opting in. The second page
  returned 102, 101, 100 instead of 100, 50, 4 and the exact-filter
  case lost a row at the boundary. Both now pass. All 11 messages are
  reachable in four pages. Only the first file is scanned on page one.
  The filtered tie expands the page and the entry one microsecond later
  remains reachable. The control queries match the default function for
  backward, full, delta and tail requests.
- Go Netdata and query cleanup tests passed. Linux arm64 passed all 272
  Rust SDK tests after 269 at the base. Both unmodified wrappers passed
  all four shared anchor scenarios. Temporary wrappers selecting the public
  option passed 180 forward walks (2,074 responses) over 50 synthetic
  regular and compact Go journals. Compared each page with the written
  messages sorted by timestamp and file path, including ties. An initial
  reference check used message text to order ties. Correcting it to the
  specified path order resolved that discrepancy. Used limits 2, 5 and
  11, unfiltered, full-text and exact selections. Duplication check passed.

### Scan counts, performance and review

The scan tests check a filtered cross-file tie, including the first
excluded entry one microsecond later, and a 512-entry suffix with caller
state. Go and Rust examine three rows in the tie case and 201 for each
200-row overlap query, even with no full-text hits in the last file.

Local macOS arm64 medians in milliseconds per request. Compared the
previous draft f39b498e and the ordered option at fa1f2c8f using the same
fixtures and benchmark code in separate builds. On the old build only,
omitted the new method and relaxed the row-work assertion. Both checked
page size, first and last timestamps and partial status. Ran three pairs
with alternating order, 300 ms Go samples and 21 timed release Rust
queries per sample. Fixture writes are outside timing.

| Later rows | Filter | Go draft | Go ordered | Rust draft | Rust ordered | Rows draft | Rows ordered |
| ---: | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 1,000 | None | 0.82 | 0.72 | 0.93 | 0.87 | 400 | 201 |
| 1,000 | All hits | 0.81 | 0.72 | 0.88 | 0.81 | 400 | 201 |
| 1,000 | No hits in last file | 0.84 | 0.70 | 0.90 | 0.80 | 1,201 | 201 |
| 100,000 | None | 2.31 | 2.19 | 0.87 | 0.78 | 400 | 201 |
| 100,000 | All hits | 2.33 | 2.19 | 0.89 | 0.80 | 400 | 201 |
| 100,000 | No hits in last file | 18.91 | 2.15 | 13.43 | 0.79 | 100,201 | 201 |

On the large sparse query, Go allocated 5.03 MB in 17,291 allocations
per request, down from 13.42 MB in 17,315. The small Rust measurements
overlap in some runs. Examined rows exclude the first header past the
edge, file opening and index setup. Go still loads the offset array on
open (SOW-0167). Sparse matches inside the time bound can require reading
many rows. The measurements compare two drafts on these fixtures only.

- Go vet for journal, the full Go suite and query race tests passed.
  Linux arm64 passed all 273 Rust SDK tests. The ignored manual benchmark
  passed separately. The focused native Rust run passed 78 and reproduced
  exactly the three base failures (two group-name expectations and one
  non-UTF-8 path test). The final exact-filter count assertion passed on
  both native SDKs. Formatting, diff checks, duplication and the pre-close
  audit passed. The wiki validator passed 16 pages. All 39 examples passed
  using the cached docs dependencies after the initial offline SDK cache
  offered only a yanked serde version to the unlocked examples.
- Compared 36 public default responses to dab5e035 across synthetic files
  and the systemd no-RTC system journal. Both directions and full, delta
  and row-only queries kept the same data, paging, counts and file status.
  An initial relative time argument excluded the fixtures. Used an
  absolute window covering their recorded times for the comparison.
- Self-review traced file selection, inclusive bounds, exclusive anchors,
  filters, cancellation, state and display. Only the two Netdata file loops
  make this early-stop decision. Per-file commit checks in Explorer already
  run before payload search. The edge can only stay equal or decrease. The
  ordered inputs need no same-file timestamp adjustment. Default queries,
  observed time and the other control modes retain the previous traversal.
  The generic Explorer, merge and timestamp adjustment match dab5e035.
- Updated the query guide, compatibility spec, benchmark instructions and
  both status indexes. No changes to CLI help, README, AGENTS.md or skills
  are needed because the method belongs to the existing SDK query layer
  and no development workflow changed. No runtime host reads, process
  launches or dependencies were added. Only synthetic tests and aggregate
  evidence are recorded. Checked for sensitive and identifying data.
- The approved scope supersedes the initial general guarantee. Callers must
  select the option. Netdata adoption remains separate by user decision.
  SOW-0197 tracks the general overlapping-file search problem, SOW-0196
  tracks within-file ties and #42 tracks delayed source timestamps.

## Regression - 2026-12-26

### Pre-Implementation Gate

Status: ready

The user requested the ordered per-file stop in both SDKs, regression
coverage, benchmarks and clarification of caller metadata. Keep PR #40
in draft. No changes to delayed source timestamps (#42), generic paging
or Netdata integration. No decisions remain open.

At e732d55e an overlapping file supplies 200 earlier hits followed by
100,000 misses before the previous file's page edge. Both SDKs examine
100,400 rows for 400 useful hits. The redesign kept the inclusive upper
bound but lost the immediate batch stop. Explorer normally checks only
every 128 matches and requires a timestamp past the retained rows plus
slack. The earlier sparse benchmark put the misses beyond the time bound,
so it never exercised this failure.

1. Reproduce with real journals. In the main and combined Explorer scans
   check retained rows after applying the anchor. Only ordered forward
   data-only requests without delta or tail can use the immediate stop.
   Later rows in that file must be strictly newer. Continue checking
   other files for earlier rows and ties at the inclusive edge.
2. Benchmark both designs with identical helpers and compare page output,
   work counters, elapsed time and Go allocations at both suffix sizes.
3. Clarify that file start overrides must be lower bounds or unset.
   Validate both SDKs, query races, public page walks, documentation,
   duplication and the SOW audit. Review the complete diff, including
   opt-in isolation, metadata and cancellation. Record aggregate evidence.

### Batch stop validation

- At e732d55e the regression examined ten rows in each SDK. With the
  fix in 79eda558 the same unfiltered and full-text requests examine six.
  The first file supplies two rows. The third file examines the anchor
  and retains two earlier hits. The fourth file adds the tie at the new
  boundary. Both responses are complete. An initial test also tried
  indexed Explorer, which rejects Netdata's first-value mode and full-text
  search. The final regression uses the public traversal path.
- Replayed the review fixture with 1,000 and 100,000 misses. Both public
  wrappers return the same 200 messages, row data and pagination as before.
  The full-text query now examines 400 rows, scans 400 values and loads
  400 payloads at either size. Without the search, work fell from 456 to
  400 rows. The automated 512-miss case guards all three search counters.
- Both SDKs passed the four shared anchor scenarios. Checked 180 ordered
  walks across 50 regular and compact files, comparing 2,074 responses
  to the written timestamps and messages for limits 2, 5 and 11. Covered
  unfiltered queries, full-text searches and exact selections. Compared
  36 default responses with dab5e035 across both directions and row-only,
  delta and full requests, including the systemd no-RTC fixture. Row data,
  pagination, file status and item counters agreed.
- Separate caller-state probes in both languages preserved a boundary tie
  when the file start was unset, one microsecond earlier or exact. A start
  one microsecond late hid the tie. This is invalid input. Documented the
  lower bound and how to let the SDK read the header.

### Paired benchmarks

Compared e732d55e and 79eda558 on macOS arm64 with the same benchmark
sources from 429a7148. Three paired runs alternated order. Go used 300 ms
samples and Rust used the median of 21 release queries after a warm-up.
The table reports median milliseconds per request. Fixture generation
was outside timing. Both builds checked all 200 timestamps and partial
status. Row counts are the same in Go and Rust.

| Misses after a full batch | Rows before | Rows after | Go before | Go after | Rust before | Rust after |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 1,000 | 1,400 | 400 | 1.128 | 0.876 | 1.044 | 0.912 |
| 100,000 | 100,400 | 400 | 19.973 | 2.827 | 13.376 | 0.914 |

Go allocated 5.18 MB per request in 19,715 allocations on the larger
case, down from 13.56 MB in 19,731 allocations. The six controls with a
suffix beyond the previous edge still examined 201 rows. Timings varied
in both directions. The large no-tail-hit Go control measured 2.401 to
2.586 ms with overlapping samples and the same allocation count. The
large unfiltered Rust control measured 0.831 to 0.855 ms. Six additional
alternating pairs did not reproduce those slowdowns. The same Go control
measured 2.213 to 2.170 ms with 400 ms samples and the Rust control
measured 0.793 to 0.788 ms. These timings include file opens and index
preparation. Go still loads the entry array on open (SOW-0167). The
batch stop only applies once a file supplies enough eligible rows. A
sparse search can still scan until the time bound.

### Validation and self-review

- Both native ordered suites, Go vet for journal, the full Go suite,
  Go race tests for Netdata, Explorer and query cleanup, and all 274
  Linux arm64 Rust SDK tests passed. The ignored Rust benchmark passed
  separately. All 16 wiki pages and 39 examples passed. Formatting, diff
  and duplication checks passed.
- Reviewed both per-file loops, both Explorer stop sites in each language,
  the row insertion and anchor tests, page window, cancellation checks,
  cursor expansion, merge and timestamp presentation. The private control
  defaults to false. Only the ordered forward row-only predicate enables
  it. Stop after insertion so excluded matches cannot shorten a page.
  This ends one scan normally without setting a partial or cancellation
  flag. The outer loop still checks the remaining files and keeps the
  inclusive time bound. No other batch-stop owners were found.
- No new dependencies, runtime host access, subprocesses or public
  request fields. The standard SOW audit reported SOW initialization
  complete and clean. An additional changed-file scan flagged four
  unchanged lines in Rust. Verified against dab5e035 that one initializes
  a libc passwd structure and three are synthetic journal filenames.
  None contains a credential or email address. Checked the diff for
  sensitive data. Only synthetic tests and aggregate evidence are recorded.
- Updated the API comments, query guide, compatibility spec, benchmark
  notes and both status ledgers. No changes to AGENTS.md, project skills,
  operator skills, CLI help or the root README are needed. The workflow,
  tool contracts and entry points are unchanged. No file format, index
  or cache changes. The per-file regression is resolved. Existing generic
  follow-ups SOW-0196 and SOW-0197, #42 and Netdata adoption remain separate.
