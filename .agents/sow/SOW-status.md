# SOW Status

Last updated: 2026-12-26

## Completed SDK query work

SOW-0185 delivered opt-in exact observed time and stable Logs pagination in Go and Rust. In observed-time mode, completed delta queries count every match in their cursor range, including rows beyond the returned page. A one-sided observed-time query preserves the supplied absolute microsecond endpoint.

## Backlog Order

The user decided on 2026-10-31 to fix all open SOWs rather than close
valid-but-low-impact leads. Execution is one SOW at a time in this proposed
order; the user may reorder it.

1. SOW-0161 - File indexer source posting membership (completed 2026-11-01).
2. SOW-0160 - Go XZ reader dictionary allocation (completed 2026-11-04: Go
   writer declares 256 KiB).
3. SOW-0122 - journalctl performance follow-ups (completed 2026-11-01; gaps
   tracked by SOW-0166, SOW-0167, SOW-0168).
4. SOW-0097 - Single ownership of journal behavior, CLI and SDK, Go and Rust
   (completed 2026-11-08; follow-ups in SOW-0176).
5. SOW-0098 - Rust legacy core / `jf` duplication debt (feeds SOW-0162).
6. SOW-0153 - Consumer docs release clarity (completed 2026-11-01).
7. SOW-0125 - Netdata filter operators (needs design decisions first).
8. SOW-0162 - Publishable C reader crate.
9. SOW-0169 - Pin the stock journalctl oracle in interoperability matrices
   (decided 2026-11-03: required `--journalctl PATH`).
10. SOW-0163 - v0.11.0 release (preparation completed 2026-12-10; the user
    released master as-is, so items 5, 7, 8 and 9 are not prerequisites;
    published 2026-12-22 in SOW-0187).
11. SOW-0164 - Netdata SDK-exclusive adoption and vendored journal removal.
12. SOW-0165 - Fresh-chain realtime default parity (decided 2026-11-03: Rust
    adopts Go's zero floor after a Netdata caller check).
13. SOW-0066 - v1.0.0 API freeze and release (not scheduled; user decision
    2026-11-03).
14. SOW-0166 - Directory realtime seek cost.
15. SOW-0167 - Go reader eager entry-array load.
16. SOW-0168 - journalctl follow wait and error parity (decided 2026-11-03:
    cheap polling first).
17. SOW-0177 - Report the validated sealed range from verification (tracked
    2026-11-08 from SOW-0176; needs a public API decision).
18. SOW-0183 - Rust derived rotation size single owner (tracked 2026-12-02;
    after the stacked PRs merge).
19. SOW-0182 - Rust last visible entry without collecting all offsets (tracked
    2026-12-02; after the stacked PRs merge).
20. SOW-0186 - Registry watch loss in notify (tracked 2026-12-05 from
    SOW-0184; needs a fix-choice decision at activation).
21. SOW-0170 - Rust rewrite of Netdata systemd-journal.plugin (tracked; not
    now, by user decision 2026-11-03).
22. SOW-0171 - Continue sealing when reopening a sealed file (tracked; SOW-0156
    decision N1, 2026-11-03).
23. SOW-0172 - Rust Log fails late on a relative directory (completed
    2026-11-04, option A).
24. SOW-0173 - Rust Registry skips files under a relative directory (completed
    2026-11-05, option A).
25. SOW-0174 - Rust Registry unwatch leaves files when the directory key
    differs (completed 2026-11-06, options A and 2B).
26. SOW-0175 - Split the journalctl rewrites by responsibility (tracked by user
    decision 2026-11-07; after SOW-0097).
27. SOW-0192 - Rust query rows with one open per file (completed 2026-12-25).
28. SOW-0193 - Ordered-journal paging over overlapping files (completed 2026-12-26).
29. SOW-0196 - Equal timestamps beyond the per-file page limit.
30. SOW-0197 - Sparse forward searches in overlapping files.

## Current

None.

## Pending

- SOW-0197 - Sparse forward searches in overlapping generic journals, from SOW-0193.
- SOW-0196 - Equal timestamps beyond the per-file page limit, from SOW-0193.
- SOW-0066 - V1 Release: v1.0.0 API freeze and release; not scheduled (user
  decision 2026-11-03). Netdata gate is SOW-0164.
- SOW-0098 - Rust Legacy Core Duplication Debt: real `jf` duplication; feeds
  SOW-0162.
- SOW-0166 - Directory Realtime Seek Cost: directory `--since` 17x slower than
  stock (SOW-0122 measurement).
- SOW-0167 - Go Reader Eager Entry Array Load: every Go open loads the full
  entry array.
- SOW-0168 - Journalctl Follow Wait And Error Parity: decided 2026-11-03
  (cheap polling first).
- SOW-0125 - Netdata Filter Operators Gap Analysis: feature analysis; needs
  semantic decisions before implementation.
- SOW-0162 - Publishable C Reader Crate: new, 2026-10-31.
- SOW-0190 - v0.12.0 Publication: open; activates after the SOW-0189
  preparation PR merges. Publishes the crates, pushes the paired tags and
  covers the Netdata update, including netflow `Archived` handling.
- SOW-0164 - Netdata SDK-Exclusive Adoption And Vendored Journal Removal:
  supersedes SOW-0049 and SOW-0050. libsystemd stays where available; the SDK
  replaces the vendored reader, with verified feature parity (2026-11-03).
- SOW-0165 - Fresh-Chain Realtime Default Parity: decided 2026-11-03 (Rust
  adopts Go's zero floor after a Netdata caller check).
- SOW-0169 - Pin The Stock journalctl Oracle In Interoperability Matrices:
  decided 2026-11-03 (required `--journalctl PATH`); not a release
  prerequisite (user, 2026-12-10).
- SOW-0170 - Rust systemd-journal.plugin Rewrite: tracked 2026-11-03; not now,
  by user decision.
- SOW-0171 - Continue Sealing When Reopening A Sealed File: tracked
  2026-11-03 (SOW-0156 decision N1); not scheduled.
- SOW-0177 - Report The Validated Sealed Range From Verification: tracked from
  SOW-0176 item I7; needs a public API decision.
- SOW-0175 - Split The journalctl Rewrites By Responsibility: tracked
  2026-11-07 (SOW-0097 decision 7); after SOW-0097.
- SOW-0183 - Rust Derived Rotation Size Single Owner: tracked 2026-12-02 from
  the SOW-0156 regression; after the stacked PRs merge. Needs a user decision
  on the core API shape at activation.
- SOW-0182 - Rust Last Visible Entry Without Collecting All Offsets: tracked
  2026-12-02 from the SOW-0176 regression; after the stacked PRs merge.
  Blocked on the Go counterpart analysis at activation.
- SOW-0186 - Registry Watch Loss In notify: tracked 2026-12-05 from SOW-0184
  (decision 12A): a notify-initiated removal can disarm a watch sharing its
  inode, and notify's recursive watch fails on an unreadable subdirectory.
  Needs a fix-choice decision at activation.

## Recently Closed Or Completed

- SOW-0193 - Ordered-journal paging, completed 2026-12-26. Go and Rust
  can page forward over overlapping files with strictly increasing
  journal times per file and no earlier source time. This is opt-in.
  Each ordered row-only scan stops when its batch fills. File start
  overrides must be lower bounds. Default traversal and displayed
  timestamps are unchanged.

- SOW-0192 - Rust Query Rows With One Open Per File, completed 2026-12-25.
  Rust reads selected entries at recorded offsets, opening each path once
  during expansion. Unavailable rows retain their positions as in Go.

- SOW-0191 - Read The Rows Of A Page With One Open Per File: completed
  2026-12-25. Go opens each file once during page expansion. Keeping row
  locations private restores three-value `ExplorerRow` literals. SOW-0192
  completed the Rust follow-up.

- SOW-0189 - v0.12.0 Release Preparation: completed 2026-12-24 in the release
  PR. Versions, install examples and upgrade notes for the SOW-0188 full-disk
  work; publication is SOW-0190.

- SOW-0188 - Reserve Disk Space Before A Writer Changes A File: completed
  2026-12-23. Both writers reserve storage before publication. Go also
  survives a mapped fault and uses less heap for strict verification.
  Pre-merge corrections cover array sizing, existing sparse files, rotation
  event order, Rust field prevalidation and Go query reader cleanup on a
  mapped fault during FIELD enumeration. Two related Windows items wait
  for a user decision.

- SOW-0187 - v0.11.0 Publication: completed 2026-12-22. Release run
  51168333679 published all eight crates; annotated `v0.11.0` and
  `go/v0.11.0` peel to `8b121f5f017f`; `verify-go` and the Netdata consumer
  check ran against the published versions.

- SOW-0163 - v0.11.0 Release Preparation: completed 2026-12-10 in the release
  PR. Bumps Rust metadata and install examples to `0.11.0`, replaces
  "unreleased" wording with versioned wording, adds Rust and Go `0.10.x`
  upgrade notes, and adds the Netdata consumer check to `RELEASING.md` and
  `project-release`. Netdata's Go consumers pass unchanged; `netflow-plugin`
  needs one `LogLifecycleEvent::Archived` arm and three test-helper changes.
  Publication is SOW-0187.

- SOW-0184 - Review Follow-Ups After The Stack Merge: completed 2026-12-04.
  Every follow-up from the PR #14-#30 reviews is implemented or recorded:
  reader past-end, live-seek and end-of-data fixes, bounded ENTRY_ARRAY
  walks, chain clocks from the newest file with entries, registry symlink
  and vanished-directory handling, the log-writer test race. Regression
  notes are in SOW-0045, 0123, 0156, 0174, 0176 and 0178. Reopened
  2026-12-05 for the PR #31 review round (decisions 8-12) and completed again
  2026-12-06: live readers re-read the file size before rejecting a grown
  chain, backward array links that overlap are rejected in both languages,
  the registry re-arms recreated and vanished watches, dedups journal files
  by resolved path, matches removals under any route (decision 13) and
  keeps files it cannot inspect; notify limits are
  tracked by SOW-0186.

- SOW-0174 - Rust Registry Unwatch Leaves Files When The Directory Key
  Differs: completed 2026-11-06. Unwatch forgets exactly the files no
  remaining watch covers, overlapping watches work in any order, failures
  leave the registry unchanged, and the notify 8.2 stale-entry bug is
  handled by rebuilding the watcher.

- SOW-0173 - Rust Registry Skips Files Under A Relative Directory: completed
  2026-11-05. `watch_directory` and `unwatch_directory` resolve a relative
  directory once at call time. Follow-up: SOW-0174.

- SOW-0160 - Go XZ Reader Dictionary Allocation: completed 2026-11-04. The Go
  writer declares a 256 KiB XZ dictionary like Rust; Go and Rust reads of new
  Go-written XZ files use about 4.7-5.9x (Go) and 10.7-12.8x (Rust) less user
  CPU. Stock journalctl is unaffected.

- SOW-0172 - Rust Log Fails Late On A Relative Directory: completed
  2026-11-04. Rust `Log` resolves a relative directory once at construction,
  in default and root modes, and refuses an empty one, matching Go.
  Follow-up: SOW-0173.

- SOW-0178 - Undecompressible DATA Costs One Field, Not The Entry: completed
  2026-11-09. Readers drop only the damaged field, as systemd does for zstd and
  lz4; for corrupt xz the SDK intentionally keeps the entry where systemd fails
  the read. Regression repaired 2026-11-25 (PR review): Rust source-timestamp
  and regex queries now skip the field too, and forged lz4 size prefixes are
  rejected before allocating.
- SOW-0176 - Single Ownership Follow-ups: completed 2026-11-08; follow-up
  SOW-0177.

- SOW-0176 - Single Ownership Follow-ups: completed 2026-11-08; follow-up
  SOW-0177.

- SOW-0097 - Single Ownership Of Journal Behavior: completed 2026-11-08. CLI
  copies of journal behavior moved into public SDK owners in both languages;
  export/JSON and `--list-boots` became systemd-faithful and faster; a CI
  duplication gate guards production code. Follow-ups: SOW-0176, SOW-0175,
  SOW-0098.

- SOW-0156 - Fixed-Header Consistency Audit: completed 2026-11-03. Both SDKs
  apply systemd v260.1's writable-open header rules and timestamp ranges, keep
  new files below 4 GiB (`Log` rotates on the new file-full error), refuse
  sealed append targets, archive unextendable root-mode actives, and still
  read and continue every file earlier releases wrote. Follow-ups: SOW-0171,
  SOW-0172.

- SOW-0153 - Consumer Documentation Release Clarity: completed 2026-11-01.
- SOW-0122 - Journalctl Performance Followups: completed 2026-11-01;
  `--list-invocations` 8-120x faster and IDX alignment matches stock.
- SOW-0161 - File Indexer Source Posting Membership: completed 2026-11-01;
  source histograms count the captured ENTRY population once per entry.
- SOW-0137 - Rust Writer Residual Array-Open Performance: completed 2026-11-01.
  One fewer offset-array open per entry and per regular DATA link; regular
  writes run 3.9-5.1% fewer instructions with byte-identical output.

- SOW-0123 - Event-Time Lane Fresh Clock Seed: completed 2026-11-01. Rust
  `Config::with_fresh_realtime_seed_usec` and Go `LogConfig.FreshRealtimeSeedUsec`
  set a fresh-chain realtime floor; an existing tail wins and seeds at or above
  2^55 - 1 are rejected. Default difference tracked by SOW-0165.

- SOW-0071 - Runtime Purity And Optional Platform Services: regression
  resolved 2026-11-01. By user decision the partial static purity scan was
  removed; `AGENTS.md` now makes review the enforcement, with the forms to
  search for and the in-package writer-lock helper files. The SDK core was
  verified clean.
- SOW-0181 - Boot-relative directory writer clocks: Go and Rust preserve the
  configured boot after recovery and scope monotonic clamping to the effective
  entry boot. The PR #30 follow-up recovered the boot floor when tail
  metadata is missing, enabled Go's mmap-first lookup, and gated compact
  verification on tool support. The Go crash regression also keeps the
  stock check separate and meets the Codacy test metric limits.

- SOW-0180 - Journal writer failed-constructor cleanup: completed.
  Ports the Go fix to the SDK default-branch base and verifies both SDKs release resources.
- SOW-0045 - Go Reader Alignment Optimization: 2026-12-01 regression
  (PR #14 review) repaired 2026-12-02: cursor seeks past the end follow later
  appends in Go and Rust, the Go explorer reports backward realtime seek
  errors, and sequential directory reads merge all files after EOF
  (SOW-0184).
  Earlier: regression repair completed
  2026-11-01. Go and Rust file, directory and facade readers follow the
  libsystemd position table, observe live appends exactly once (including under
  installed filters), keep the last entry after a failed move and return
  realtime-search errors. Go mmap live checks read a dedicated header mapping
  with no system call. The contract matrices, interoperability matrices and the
  v262 journalctl query matrix (3,587/3,587) pass.

- SOW-0048 - Netdata OTEL Writer SDK Integration: closed 2026-10-31 as obsolete;
  Netdata's OTel backend no longer writes journal files.
- SOW-0049 / SOW-0050 - Netdata reader integration and vendored removal: closed
  2026-10-31, superseded by SOW-0164.
- SOW-0155 - Writer Tail Offset Representability: closed 2026-10-31, merged into
  SOW-0156.

- SOW-0121 - File-Backed Journalctl Full Parity And Ship Decision: completed.
  Directional cursor integration and PR12 fixes pass three internal reviews,
  3,514 native comparisons and 146 portable controls.
  The vacuum regression is repaired under approved deterministic history-head
  ordering. Both languages pass independent 10,000-set models; native CI passes
  Linux/macOS/Windows/FreeBSD with 130 portable controls. Existing 78 utility
  oracle observations pass. Final internal review passes the repair; lifecycle
  impact review and normal final-commit CI complete publication. Upstream
  Codacy configuration retry and coverage upload fail remotely; native tests,
  coverage generation and CodeQL pass. These CI limitations stay explicit.
  Broader scalability remains SOW-0122. PR #12 merged on 2026-10-27 (00d33d4);
  unreleased until SOW-0163.

- SOW-0159 - Rust/Go SDK Hardening And Reader Compatibility: completed.
  SDK directional cursor APIs pass three independent reviews; CLI integration is
  completed in SOW-0121. Latest SDK validation is in its closure record.
  Both SDKs provide default intact-prefix recovery/status, complete streams,
  native filtering and approved position/time/error retry behavior. Go floor
  amd64/386/race checks pass 1,995/1,996/1,995 events, excluding only the unchanged
  live-stock stress test with a retained isolated pass and earlier deadline
  failure. Rust floor workspace/allocative checks pass, including 200 SDK tests.
  Final tools pass 552 shared observations and 63/34/42 v262 verifier/directory/
  mixed checks; 35 documentation examples and 16 pages pass. Performance is
  accepted under representative evidence and careful review, with uncertain
  intervals and adverse history retained. The fresh whole-SOW review has one
  positive verdict, five coverage gaps and no verified unresolved blocker.
  The complete-and-clean closing audit passes; signed commit 25accee keeps
  implementation and completed lifecycle together. Journalctl SOW-0121 later reopened for CLI review findings; its vacuum repair remains accepted.
- SOW-0108 - Cross-Language Reader Window Accessor Architecture: completed
  again with the approved Go indexed aggregation lifetime/header/opener repair.
  Full/race/386/integrated/floor and cross-platform checks pass. The current
  118-case timing matrix records 79 improvements, 39 inconclusive results and
  no regression flag; inconclusive results do not establish equivalence. All
  1,176 measured allocation pairs avoid increases. External review is
  adjudicated with no verified blocker; Mimo's P2 is disproven and Qwen/Kimi
  coverage gaps remain explicit. Independent findings are owned by paused
  SOW-0045/SOW-0071 and pending SOW-0160. Signed prerequisite commit `4c49205` precedes completed SDK
  SOW-0159 and reopened CLI SOW-0121.

- SOW-0158 - v0.10.0 Publication: completed. Release run 38123573886 passed
  both language suites and published/verified all eight Rust `0.10.0` crates.
  Annotated `v0.10.0` and `go/v0.10.0` peel to `288efe015c45`; fresh exact
  Rust/Go consumers pass.

- SOW-0157 - v0.10.0 Release Preparation: completed in the release PR. Bumps
  Rust metadata and install examples to `0.10.0`, versions the root retention
  notes and adds the Rust `0.9.x` migration note. Publication completed in SOW-0158.

- SOW-0152-20261008 - Root History Retention: completed. Review 5475871638
  is repaired locally in both SDKs; Go race, Rust suites and all 18 retention
  parity groups pass. Earlier repairs were published through 907389e. Broader
  header auditing is separate pending SOW-0156; writer-offset lead is SOW-0155.

- SOW-0154 - Project Release Skill: completed. Adds the full-process team
  skill to PR #8, including language parity, CI publication, maintainer tags,
  consumer verification and recovery. Local/independent checks pass; one
  positive external report and five coverage gaps are recorded.

- SOW-0151 - v0.9.0 Publication: completed. Release CI 37607475693 passed both
  language suites and published/verified all eight Rust crates. Signed annotated
  `v0.9.0` and `go/v0.9.0` both peel to `fba9d45d...`; fresh exact Rust/Go
  consumers pass. Preparation review gap is resolved, two external timeouts
  are disclosed, and consumer prose follow-up is tracked in SOW-0153.

- SOW-0152 - Paired CI Release: completed. Manual Rust Trusted Publishing CI
  validates both languages and records the selected source for maintainers
  to push paired repository/Go tags with existing access. Exact artifact and
  consumer checks, controlled recovery tests, minimum-toolchain suites and
  independent review pass; four external reports are positive and two report
  gaps are disclosed. Owner setup and actual `0.9.0` publication are verified
  in completed SOW-0151.

- SOW-0150 - v0.9.0 Release Preparation: completed in release PR #6. Rust and
  Go versions, install examples, release notes and a Rust migration note for
  the new `SdkError::Cancelled` and `JournalError::WriterPoisoned` variants;
  PR CI passes. Post-merge preparation review and actual publication are
  verified in completed SOW-0151.

- SOW-0147 - Indexed Snapshots For Domain History: completed again. Commit 7c82941 addresses all 19 Codacy findings with behavior-preserving decomposition, formatting and narrow audited annotations. Both CodeQL collection-operation alerts are documented false positives, still open remotely. Tests, analyzers, bounded benchmarks and independent review pass; no push or remote mutation.

- SOW-0149 - Snapshot Payload Header Cost: completed. Commit 0d365e2 removes unnecessary Go DATA parsing in payload traversal; SDK broad fixture improves 23 percent and current DEM broad queries improve 18-20 percent. Contract tests, race checks, controlled benchmarks and independent review pass.

- SOW-0148 - Indexed Snapshot Archive State: completed. Go IsArchived and Rust is_archived expose frozen metadata for approved recovery; real archive-transition tests, focused suites, published examples and bounded independent review pass. Local-only follow-up.

- SOW-0145 - Rust Close Without Retention And v0.8.2: completed and published.
  All eight Rust `0.8.2` crates are indexed and non-yanked from merged PR #3
  commit `8ad648a7b4d36bf2d75ee6ee98b42446ff64a276`; checksums/VCS metadata
  and a fresh Rust `1.91.0` registry consumer pass in both naming modes.
  Existing root/Go tags retain the already published Go release commit.
- SOW-0144 - Go v0.8.2 Publication: completed in PR #2 under the user's
  explicit close-out instruction. Paired tag publication and downloaded-module
  verification execute after merge using the procedure in the completed SOW.
- SOW-0143 - Go v0.8.2 Release Preparation: completed. Go install guidance and
  close semantics are updated, full Go race tests and a CGO-disabled consumer
  pass on Go `1.26.2`, and all 17 Go doc examples plus wiki/SOW checks pass.
  Post-merge publication follows the procedure in completed SOW-0144.
- SOW-0142 - Go Close Without Retention: completed and merged through PR #1
  at `777ca98f40eeb3289673ae6d069aba6c372c50b7`. Additive
  `CloseWithoutRetention()` API, full Go race/vet, documentation validation,
  and independent review passed. Release preparation is completed in
  SOW-0143; post-merge publication remains tracked by SOW-0144.

- SOW-0093 - Netdata Function Boundary Reader Comparison: completed again
  after correcting the synthetic timestamp filter metadata in Rust and Go.
  Coordinated `0.8.1` is released from
  `9d5e3e19cf53179aaec3af67ac409d844a44c15f`; all eight Rust crates are public
  and non-yanked, paired annotated `v0.8.1` and `go/v0.8.1` tags peel to that
  commit, and clean Rust `1.91.0` plus Go `1.26.2` registry consumption passes.
  Five warning-level Codacy duplicate headings confined to the historical SOW
  are explicitly accepted by user disposition.
- SOW-0141 - v0.8.0 Dependency Refresh: completed. Released coordinated Rust
  and Go `0.8.0` from commit
  `4619776b74311338b1689b2ab1fb0936b7746e49`; both release tags resolve to that
  commit, all eight Rust crates are published and non-yanked, and clean Go
  `1.26.2` and Rust `1.91.0` registry-consumer verification passes.
- SOW-0136 - Rust Directory Harness Explicit Identity: closed without
  implementation. Its evidence is merged into the user-approved regression
  reopening of originating SOW-0115.
- SOW-0140 - v0.7.9 Rust Crates Release: completed. Release-prep commit
  `453148e512b7312f3f1481a5d82a1ed58950e370` is pushed, all required GitHub
  workflows are green, and all eight Rust `0.7.9` crates passed sequential
  dry-runs, publication, and registry verification. Rust and Go writer
  optimizations remain byte/file-format compatible; no Git or Go module tag
  was created.
- SOW-0139 - Go Live Journalctl Boot-Selector Compatibility: completed.
  Stock follow invocations now combine explicit `--boot=all` with `--merge`
  across the low-level live harness and all equivalent query-matrix cases.
  The full Go suite passes; stock, Go, and Rust follow slices pass 21/21 on
  both systemd 255 and tagged 260.1; no production SDK behavior changed.
- SOW-0138 - Go Writer Entry-Link State Reuse: completed. The Go writer now
  carries current-entry DATA link metadata already resolved during lookup and
  validates/mutates a non-full compact tail through one mapped span when
  available. The focused alternating benchmark improved 10.705% at the median
  with byte-identical output, identical inverted indexes, passing
  compact/regular/compression/sealing/live/portability validation, and six
  valid `PRODUCTION GRADE` external reviews; one additional reviewer had a
  documented local-sandbox coverage failure.
- SOW-0135 - Rust Writer Entry-Link State Reuse: completed. The canonical Rust
  writer now carries current-entry DATA link metadata already resolved during
  lookup and opens a non-full compact tail once. The focused alternating
  release benchmark improved 21.656% at the median with byte-identical output,
  profiles reduced the targeted publication/mmap path, correctness and
  interoperability gates passed, and all seven authorized external reviewers
  returned `PRODUCTION GRADE`.
- SOW-0134 - Rust Writer Repeating-DATA Diagnostics: completed. Added an exact
  Rust-only 29-application-field/30-ENTRY-item repeating-256 writer workload,
  preserved the historical default and compact/regular raw/structured bytes,
  and reproduced the DATA lookup, hashing, object-validation, mmap, and link
  publication cluster. Whole-file mmap did not materially separate throughput;
  SOW-0135 carries the selected entry-local state-reuse design.
- SOW-0133 - v0.7.8 Host-Prefix Boot-ID Release: completed. Linux optional
  journalhost helpers now apply explicit host filesystem prefixes to boot-id as
  well as machine-id. Rust crates were published to crates.io at `0.7.8`,
  release-prep commit `6705aee5c0fa22f58deacc0b33a5ee60f2b7bac6` was pushed to
  `master`, and annotated tags `v0.7.8` plus `go/v0.7.8` were pushed; both peel
  to the same release commit. Go module lookup resolved
  `github.com/netdata/systemd-journal-sdk/go v0.7.8`, crates.io `cargo info`
  showed all eight Rust packages at `0.7.8`, SDK validation passed Rust
  workspace tests, Go module tests, docs checks, verified examples, whitespace
  checks, SOW audit, and Rust publish dry-runs, and Netdata PR #23033 was
  updated to consume `0.7.8` for NetFlow and SNMP traps.
- SOW-0132 - v0.7.7 Release: completed. Rust crates were published to
  crates.io at `0.7.7`, release-prep commit
  `735ff04072f783c0c9ca8f1cadc688ccf7edb239` was pushed to `master`, and
  annotated tags `v0.7.7` plus `go/v0.7.7` were pushed; both peel to the same
  release commit. Go module lookup resolved
  `github.com/netdata/systemd-journal-sdk/go v0.7.7`, crates.io `cargo info`
  showed all eight Rust packages at `0.7.7`, and validation passed Rust
  workspace tests, Go module tests, docs checks, verified examples, whitespace
  checks, SOW audit, and Rust publish dry-runs.
- SOW-0131 - Directory Unique Cache And Go Parity: completed. Rust and Go
  directory readers now keep an exact 8-entry per-open-reader LRU cache of
  directory-wide unique payloads built from per-file FIELD/DATA chains. Go
  stateful unique facade enumeration delegates to reader state, live-append
  invalidation is tested, Go unique refresh preserves entry iteration
  invariants, docs/specs record the cache memory model, and repeat reviewers
  found the implementation production-grade.
- SOW-0130 - Log-Writer Sync-On-Archive Opt-Out: completed. Rust
  `Config::with_sync_on_archive(false)` and Go
  `LogConfig.SyncOnArchive: journal.SyncOnArchive(false)` now let
  latency-sensitive directory-writer consumers skip caller-path archive-file
  sync while preserving default sync behavior. Repeat-review repair added Rust
  Drop/startup coverage, Go strict-startup coverage, and release semver
  workflow notes. The durability ownership shift is documented in product scope
  and consumer docs. Validation passed the Rust workspace, full Go tests, wiki
  docs validation, and verified examples.
- SOW-0129 - Facade Unique-Values Streaming Enumeration: completed. Rust
  sd-journal-style stateful unique enumeration now streams over FIELD/DATA
  chains one returned payload at a time, fixes FIELD/DATA restart semantics,
  deduplicates directory results without pre-materializing all payloads, and
  repairs the legacy `jf` FIELD/DATA restart path. Repeat-review repair added
  compressed stateful unique and direct DirectoryReader seek/state coverage.
  Validation passed the Rust workspace, full Go tests, wiki docs validation, and
  verified examples.
- SOW-0128 - Engine Index Cache Version Discipline: completed. Rust
  `journal-engine` cache version moved from 2 to 3 and `FileIndexKey` now
  carries an optional consumer namespace exposed through
  `FileIndexCacheBuilder::with_cache_namespace()`. Product scope records the
  cache invalidation rule, and repeat-review repair added the project skill rule
  for future `CACHE_VERSION` decisions. Validation passed the Rust workspace,
  full Go tests, wiki docs validation, and verified examples.
- SOW-0127 - Journal-Host Container-Aware Machine-ID Resolution: completed.
  Rust `journal_host::LoadOptions::with_host_filesystem_prefix()` and Go
  `journalhost.LoadOptions.HostFilesystemPrefix` now explicitly prefer
  host-prefixed Linux machine-id files while preserving container-local
  defaults. Repeat-review repair tightened invalid host-file precedence,
  empty-prefix behavior, and all-zero Go machine-id rejection. Product scope and
  consumer docs document the opt-in behavior. Validation passed the Rust
  workspace, full Go tests, wiki docs validation, and verified examples.
- SOW-0126 - v0.7.6 Release: completed. Rust crates were published to
  crates.io at `0.7.6`, release-prep commit
  `59e3467fe7b9c1dce61389aae8232c80711921e4` was pushed to `master`, and
  annotated tags `v0.7.6` plus `go/v0.7.6` were pushed; both peel to the same
  release commit. Go module lookup resolved
  `github.com/netdata/systemd-journal-sdk/go v0.7.6`, crates.io search showed
  all eight Rust packages at `0.7.6`, and validation passed Rust workspace
  tests, Go module tests, docs checks, verified examples, rebuilt Rust/Go
  Netdata wrappers, shared Rust/Go anchor regression scenarios, whitespace
  checks, SOW audit, Rust publish dry-runs, and five read-only reviewer
  `READY TO PUBLISH: YES` votes; minimax was recorded unavailable after two
  runs without a final verdict.
- SOW-0124 - Netdata Query-Wide Anchor Regression: completed. Rust and Go
  Netdata SDK wrappers now preserve the current scalar `anchor` plus
  `pagination.column = "timestamp"` wire contract while applying anchors
  query-wide across selected journal files. The repair removes early
  display-time timestamp mutation, makes non-tail backward anchors exclusive
  for data-only and non-data-only requests, preserves per-file batched
  retrieval plus global merge, retains the full equal-timestamp boundary group,
  and fixes `items.after` / `items.before` reporting for boundary expansion.
  Option 1B is documented as future reference only, not implemented. Validation
  passed Rust library tests, full Go module tests, Python Netdata helper tests,
  rebuilt Rust and Go wrappers, the shared anchor regression runner across
  Rust/Go and four scenarios, whitespace checks, SOW audit, and second-round
  read-only reviewer votes from glm, kimi, mimo, deepseek, and qwen all voting
  `READY TO COMPLETE: YES`.
- SOW-0094 - Rust Explorer Lazy Compressed Field Inference Experiment: closed
  without implementation by user decision on 2026-06-21. The optimization is not
  important enough to keep in the active backlog. No SDK behavior, source,
  tests, specs, public docs, or runtime skills changed.
- SOW-0009 - Benchmark Profile Optimize: completed. The performance umbrella
  was closed after all linked Rust/Go writer and reader child SOWs completed or
  closed: SOW-0042, SOW-0043, SOW-0044, SOW-0045, SOW-0052, SOW-0056,
  SOW-0060, SOW-0061, and SOW-0062. This closeout changed only SOW lifecycle and
  mapping records; SDK behavior, specs, source, and public docs were unchanged.
  Remaining Netdata component integration/release work stays tracked by pending
  SOW-0048, SOW-0049, SOW-0050, and SOW-0066.
- SOW-0120 - v0.7.4 Release And Netdata SOW Update: completed. Rust crates
  were published to crates.io at `0.7.4`, `master` was pushed through release
  commit `536224b531655d1f5ed80723b1e9de7882e01431`, and annotated tags
  `v0.7.4` plus `go/v0.7.4` were pushed; both peel to the same release
  commit. Go module lookup resolved
  `github.com/netdata/systemd-journal-sdk/go v0.7.4`, all eight Rust crates
  were visible through `cargo info`, and the Netdata host-helper SOW was
  updated to point at `0.7.4` / `go/v0.7.4` and the release commit. Validation
  passed Go tests, Rust workspace tests, wiki validation, verified examples,
  whitespace checks, SOW audit, Rust publish dry-runs, and the user-requested
  read-only Rust/Go reviewer gate with Claude, Codex, glm, minimax, kimi, mimo,
  deepseek, and qwen all voting `PRODUCTION GRADE: YES`.
- SOW-0119 - Codacy Severe Findings Except Go Version: completed after
  regression repair. Codacy reanalysis after the repair reports 23 issue rows,
  all in `go/go.mod`; the 14 Critical/High rows are also all in `go/go.mod`.
  These are the user-approved SCA cluster previously tied to the `go 1.26`
  directive; SOW-0141 refreshes that directive to `go 1.26.2` and requires
  the rewritten module graph to pass the current security/release gates. No
  non-Go Codacy issues remained in the recorded analysis. Validation passed
  targeted Lizard, Bandit, Pylint, markdownlint, docs checks, verified
  examples, Python retired-experiment suites, full Go tests, full Rust
  workspace tests, whitespace checks, and SOW audit. The 2026-06-19 regression
  repair changed no
  Rust or Go source files, so no new Rust/Go external review was required beyond
  the original SOW reviewer gate.
- SOW-0118 - Host Helper Release And Netdata Integration Planning: completed.
  Rust crates were published to crates.io at `0.7.3`, `master` was pushed
  through release commit `165a7a60e59ccbfa24315fa52c1cdebd2bae534e`, and
  annotated tags `v0.7.3` plus `go/v0.7.3` were pushed; both peel to the same
  release commit. Go module lookup resolved
  `github.com/netdata/systemd-journal-sdk/go v0.7.3`, crates.io search showed
  all eight Rust packages at `0.7.3`, and read-only Netdata inspection of
  `ktsaou/netdata @ d2d17893342f` recorded the required Rust NetFlow and Go
  SNMP traps integration plan. No Netdata files were modified in this SDK SOW.
- SOW-0115 - Portable writer identity & monotonic helpers: completed after the
  2026-07-27 internal-harness regression repair. Fixed synthetic identity now
  reaches the Rust directory livewriter and conformance adapter; affected
  closed-file, binary, compression, compact, complete live-feature, adapter,
  runtime-purity, and audit gates pass. Rust and
  Go now enforce a strict OS-agnostic writer contract where `_MACHINE_ID`,
  `_BOOT_ID`, and generated-entry `__MONOTONIC_TIMESTAMP` are caller-provided
  anchors, with separate optional helper packages (`go/journalhost` and
  `systemd-journal-sdk-host` / `journal_host`) for local-host Linux, FreeBSD,
  macOS, and Windows values. Validation included Go full suite, Go
  FreeBSD/macOS/Windows helper compile checks, native Go helper plus
  writer/readback smoke on Windows 11/macOS/FreeBSD 14.1, native C probes for
  the Rust helper OS APIs on Windows 11/macOS/FreeBSD 14.1, Rust host/log/core
  tests, native Rust host-helper and log-writer tests on Windows
  11/macOS/FreeBSD 14.1, native Rust helper plus writer/readback smoke on
  Windows 11/macOS/FreeBSD 14.1, Rust Windows host-helper compile, docs
  validation, 31/31 verified examples, runtime purity, `git diff --check`, and
  SOW audit. Windows Rust testing required forcing C compilation/linking to
  `/mingw64/bin/gcc.exe`; the earlier MSYS/Cygwin GCC path failed in `zstd-sys`.
  Completed-implementation reviews ran three rounds: real blockers were fixed,
  five final reviewers
  voted READY TO IMPLEMENT, and the remaining minimax run timed out after a
  partial no-blocker/READY transcript. SOW-0118 tracks release and Netdata
  integration planning.
- SOW-0117 - v0.7.2 Release: completed. Rust crates were published to
  crates.io at `0.7.2`, `master` was pushed through release commit
  `400bddde36d1e41a2b17943076752567a0826407`, and annotated tags `v0.7.2`
  plus `go/v0.7.2` were pushed; both peel to the same release commit. Full
  Rust/Go tests, wiki validation, verified examples, `git diff --check`, SOW
  audit, six read-only reviewer votes, crates.io search, and Go module lookup
  passed.
- SOW-0116 - Retire Python and Node.js product targets: completed. Python and
  Node.js tracked implementations were moved under `experiments/` as
  non-product retired experiments; active product docs, specs, CI, validation
  defaults, project skills, and pending/current SOW scope now target Rust and Go
  only. Validation included docs checks, verified examples, runtime purity,
  Netdata function tests, coverage script checks, SOW audit, `git diff
  --check`, and end-to-end interoperability matrices for query, compact,
  compression, mixed-directory, lock, verify, directory, binary, live, and byte
  identity paths. Final external review returned 6/7 `READY TO COMPLETE`; the
  remaining reviewer finding was explicit staging of new files, resolved during
  close.
- SOW-0113 - Node.js Optional Native Mmap Reader: closed without
  implementation on 2026-06-16. Superseded by SOW-0116, which retired the
  Node.js implementation to `experiments/` and removed it from product SDK
  scope.
- SOW-0114 - v0.7.1 Release: completed. Rust crates were published to crates.io
  at `0.7.1`, `master` was pushed through release commit
  `1df0eae1a31f80459453e0ca6a696282372b609c`, and annotated tags `v0.7.1`
  plus `go/v0.7.1` were pushed; both peel to the same release commit. Full
  Rust/Go tests, reader/writer benchmark comparison against `v0.7.0`, wiki
  validation, verified examples, Rust package dry-runs, `git diff --check`,
  SOW audit, crates.io search, and Go module lookup passed.
- SOW-0106 - Python And Node.js Docs With Verified Examples: completed.
  Added Python-API and Node-API wiki pages with 17 verified examples each,
  updated shared wiki pages and navigation for all four languages, extended
  the verified-examples harness/CI to Python and JavaScript, corrected Node
  package entry-point/type gaps found by verified docs and reviewers, and
  passed local validation plus two production-grade whole-SOW reviewer batches.
- SOW-0111 - Cross-Language Reader API And Memory-Access Parity: completed.
  Rust whole-file mmap is hidden from normal public reader APIs; Go and Python
  read-at paths are retained only for internal/test/diagnostic or controlled
  fallback evidence with non-production wording; Node.js default package no
  longer advertises or exports mmap selection; the optional native Node.js mmap
  follow-up was later closed by SOW-0116. Local validation and repeat reviewers
  that returned final verdicts passed production-grade review.
- SOW-0112 - Netdata Sampling Contract Clarification: completed. Recorded the
  SDK sampling and slice contract: data-only non-delta requests stay exact and
  unsampled, data-only delta analysis may use sampling while returned rows remain
  exact, `slice:false` fallback semantics are outside the SDK contract, and the
  current Rust/Go implementation needs no change.
- SOW-0047 - Netdata NetFlow SDK Integration: completed. Read-only
  verification of `ktsaou/netdata @ 36050079cfa9` showed the NetFlow plugin is
  wired to the published `systemd-journal-sdk-*` crates at `0.7.0`, with writer
  paths using SDK `journal_log_writer::Log` for raw and materialized tiers and
  reader/query/facet paths using SDK `JournalFile<Mmap>`, `JournalReader`,
  `JournalFileMap`, `data_ref`, and field DATA object iteration. No Netdata
  build/test was run in this SDK closeout because that would write outside this
  repository; remaining non-NetFlow component work stays tracked by SOW-0048,
  SOW-0049, and SOW-0050.
- SOW-0110 - v0.7.0 Release: completed. Rust crates were published to crates.io
  at `0.7.0`, `master` was pushed through release commit
  `556e79e1e9eabab84becb5f6d0658b6f39ba7075`, and annotated tags `v0.7.0`
  plus `go/v0.7.0` were pushed; both peel to the same release commit. Go tests,
  wiki validation, verified examples, Rust package dry-runs, `git diff --check`,
  and SOW audit passed.
- SOW-0109 - Python And Node Netdata Edge Parity Closure: completed. Python and
  Node now match the Rust reference for the remaining scoped Netdata edge
  parity gaps discovered after SOW-0107: Python `data_only && delta` keeps
  analysis enabled, Python/Node expose and wire candidate-row callbacks, and
  Node no longer drops Explorer rows only because `commitRealtime` is zero.
  Focused tests, full Python/Node suites, Netdata function comparators,
  `git diff --check`, SOW audit, and all six reviewer votes passed.
- SOW-0105 - Node.js Explorer And Netdata Parity To Rust: completed after
  reconciliation. The Node Explorer API, Netdata function API, stdin wrapper,
  source selector labels, facade unique-values visitor, and TypeScript
  definitions landed in SOW-0105; the remaining review-discovered parity gaps
  were completed by SOW-0107 and SOW-0109 before closure.
- SOW-0107 - Python And Node Explorer Engine Parity Gaps: completed. Python
  and Node now match the Rust Explorer/Netdata behavior for the scoped parity
  gaps: row-level sampling decision/estimation, Python Netdata FTS,
  Python `PRIORITY` facet sorting, Python/Node Index Compare validation, and
  O(1) indexed row collection. Local validation, four-peer high-row comparator
  evidence, `git diff --check`, and six production-grade reviewer votes passed.
  Remaining reviewer-discovered edge parity items are tracked by SOW-0109.
- SOW-0104 - Python Explorer And Netdata Parity To Rust: completed. The
  Python SDK now carries the full Rust feature surface: Explorer
  (filters, facets, histogram, FTS, Traversal/Index/Compare strategies,
  control callbacks), the Netdata logs function API (profiles, SOW-0102
  source selector labels, the complete request/response contract
  including verbatim window normalization, delta keys, the SOW-0093
  tail contract, and sampling), the stdin function wrapper,
  `python/pyproject.toml` (metadata only), and the facade unique-values
  visitor. Parity proven by three-peer content comparison against the
  Rust wrapper and the installed Netdata plugin: 10/10 one-shot
  fixtures on the live journal (read-only) and 5/5 stateful sequences
  on a frozen fresh-data fixture; the comparators gained two documented
  bounded tolerances for invocation-time content and a frozen-fixture
  protocol for slow third peers. All five pool reviewers returned
  `PRODUCTION GRADE: YES` in a single round; audit clean. SOW-0105
  (Node parity) activates next.
- SOW-0103 - Docs API Perception Restructure And Verified Examples:
  completed. The consumer wiki is restructured around API-perception
  decision paths with the journalctl rewrite CLI documented as the fifth
  consumption surface (new `Journalctl-CLI` page), and every Rust and Go
  wiki example is now machine-verified: 31 examples compile against the
  local workspace/module and run against synthetic fixtures via
  `tests/docs/verify_examples.py`, enforced by the extended wiki validator
  and the new `docs-examples.yml` CI workflow. A new
  `project-docs-authoring` skill records the authoring rules. Reviewer
  round 3 returned 5/5 `PRODUCTION GRADE: YES` (glm, kimi, mimo, qwen,
  deepseek); audit clean. First SOW of the 2026-06-11 docs-and-parity
  program; SOW-0104 (Python parity) activates next.
- SOW-0065 - Parallel Language Parity Closure: closed without implementation
  on 2026-06-11, superseded by the user-approved docs-and-parity program
  SOW-0103 through SOW-0106. All prerequisites had completed and Go parity was
  already delivered by SOW-0095/SOW-0102, so the remaining Python and Node.js
  scope moved into focused sequential child SOWs. The user resolved the open
  execution-topology decision: sequential SOWs, no worktrees, external
  implementer `llm-netdata-cloud/minimax-m3-coder`, all other
  `llm-netdata-cloud` pool models as read-only reviewers.
- SOW-0102 - Netdata Function Source Selector Labels: completed. Rust and Go
  Netdata function configs now expose source selector name/help metadata for
  the stable `__logs_sources` wire id, preserving `Journal Sources` defaults
  while allowing consumers such as SNMP traps to show domain wording like
  `Trap Jobs`. Focused Rust and Go tests passed, docs/specs were updated, and
  all six approved reviewers returned `PRODUCTION GRADE`. Rust crates were
  published to crates.io at `0.6.4`, and release tags are `v0.6.4` plus
  `go/v0.6.4`.
- SOW-0101 - Netdata Function Stateful Equivalence: completed. Added stateful
  SDK-wrapper versus installed Netdata `systemd-journal.plugin` side-by-side
  tests for anchors, forward/backward paging, tail 304 behavior, filtered tail
  empty-200 behavior, and delta facets/histograms. Final validation passed 10/10
  one-shot request fixtures plus all five stateful sequences; Rust and Go also
  have focused boundary tests for the repaired wrapper behavior. Rust crates
  were published to crates.io at `0.6.3`, and release tags are `v0.6.3` plus
  `go/v0.6.3`.
- SOW-0100 - Consumer Docs And GitHub Wiki Publication: completed after
  regression repair. GitHub wiki navigation now uses `[[Target|Label]]` wiki
  links, the wiki has professional API overview plus Rust and Go language
  guides with examples, and the docs validator rejects production `*.md` wiki
  links while allowing fenced anti-pattern examples.
- SOW-0099 - Rust crates.io Publication: completed. Rust SDK packages were
  published to crates.io at `0.6.0` under `systemd-journal-sdk` and
  project-prefixed internal package names; release tags are created on the SOW
  close commit.
- SOW-0096 - Codacy Metrics And Coverage Hygiene: completed. Go and Rust
  coverage reports now remove test/test-harness paths before Codacy upload;
  Python and Node.js coverage were verified source-scoped. The Rust/Go
  file-by-file Codacy metrics audit is committed, GitHub code scanning has zero
  open alerts on final implementation commit `7e3d3e5d`, Codacy reports
  `issuesCount = 0`, coverage `73%`, complexity `46%`, and duplication `30%`.
  Remaining production metric debt is tracked by SOW-0097 and SOW-0098.
- SOW-0084 - Code Scanning And Codacy Gate: completed after regression repair.
  GitHub CodeQL alert `3341` is closed on head `1d7006ae`; GitHub code
  scanning has zero open alerts; Codacy Cloud reports `issuesCount = 0` and
  `codacy issues` returns zero issues on the same head.
- SOW-0095 - Go Explorer And Netdata Function Parity: completed. Go now
  exposes Explorer, generic Netdata logs function, and stdin-based Netdata
  function wrapper APIs as Rust peers. The committed 10-request comparator
  matrix passes 10/10 SDK-first Go-wrapper vs Rust-wrapper cases, the larger
  SOW-0093 `/var/log/journal` request passes 3/3 content comparisons with Go
  averaging `3.534s` and Rust averaging `2.929s`, focused Go Netdata parity
  tests cover 14 request/source/profile/progress/timeout/sampling/time
  behavior clusters, and all approved reviewers returned
  `PRODUCTION GRADE: YES`.
- SOW-0082 - Rust Optimized Journal Explorer API: completed after regression
  repair. Normal Netdata-shaped Explorer queries now use one candidate-row
  traversal for rows, facets, and histogram; the Netdata function wrapper keeps
  cursor-only row candidates, truncates to the final global row limit, and then
  expands only selected rows. The 4 GiB journal-window request now matches the
  installed `systemd-journal.plugin` semantically, has `returned_row_expansions`
  200, and measured 83,876 KiB maximum RSS on the final cold-I/O run. Five
  final reviewers voted `PRODUCTION GRADE`.
- SOW-0083 - Index-Derived Facet And Histogram Optimization: completed. Rust
  now exposes explicit `ExplorerStrategy::{Traversal, Index, Compare}` controls
  for the explorer API. `Traversal` remains the default, `Index` is exact only
  for all-values, no-FTS, commit-realtime query shapes, and `Compare` returns
  traversal/index timing and counter diagnostics after logical equality
  verification. Benchmarks show large wins for narrow unfiltered all-values
  facets and histogram-only queries, but regressions for many facets and
  selective filters, so no auto planner was added. Five final reviewers voted
  `PRODUCTION GRADE`.
- SOW-0081 - systemd-journal Plugin And Facets Specification: completed.
  Added an evidence-backed specification for Netdata `systemd-journal.plugin`
  and facets behavior, documented the code-vs-README default timeframe
  discrepancy, separated generic SDK explorer semantics from Netdata-specific
  adapter policy, mapped SOW-0082 and SOW-0083 follow-up, and completed final
  reviewer closeout with no remaining content blockers.
- SOW-0092 - Rust Row Pin Hostile File Bound: completed. Rust row-pinned
  mmap windows are now capped at the normal rolling-window budget; hostile
  overflow DATA falls back to row-scoped boxed storage, normal uncompressed
  rows remain zero-copy, low-limit and hostile pressure tests pass, and five
  final reviewers voted `PRODUCTION GRADE`.
- SOW-0091 - Rust Row View Adoption: completed. Rust `CurrentRowView` now
  serves remaining SDK visitor, owned-entry, engine projection, and index query
  row-oriented DATA paths; `sdk-payloads` improved on every large-file
  candidate with +8.9% median, `sdk-entry` improved on every candidate with
  +8.6% median, and five final reviewers voted `PRODUCTION GRADE`.
- SOW-0090 - Rust Reader Header Snapshot Cache: completed. Rust `FileReader`
  now captures read-only header snapshot metadata at open, uses it for snapshot
  headers, directory ordering, boot metadata, facade boot listing, and fallback
  cursor/key construction, while live `header()` refreshes from the mapped
  header and `journal-core` writer-visible header behavior is unchanged; five
  reviewers voted `PRODUCTION GRADE`.
- SOW-0089 - Rust Compressed DATA Reuse: completed. Added an internal Rust
  benchmark mode that measures compressed DATA reuse by offset and algorithm,
  proved the available large-file corpus has too little repeated compressed
  DATA to justify a production decompressed-DATA cache or reusable Zstandard
  context, and left production Rust reader paths unchanged; five reviewers
  voted `PRODUCTION GRADE`.
- SOW-0088 - Rust Offset Array Cursor Cache: completed. Rust offset-array
  cursor movement now caches scalar node metadata/current values, avoids
  same-node node rebuilds, avoids repeated reverse head-to-current walks through
  lazy node-chain reuse, fixes a `collect_offsets()` remaining-items bug, and
  adds forward/backward multi-node traversal coverage. Final large-file
  benchmark evidence shows forward `core-next` improved on 5/6 candidates and
  forward `core-offsets` improved on 5/6 candidates; five reviewers voted
  `PRODUCTION GRADE`.
- SOW-0087 - Rust Core Row View Primitive: completed. Rust current-row reader
  ownership now lives in a `journal-core` `CurrentRowView` primitive used by
  `FileReader` and facade DATA enumeration; public Rust API shape is
  unchanged, unused internal row-view surface was removed, large-file
  `facade/sdk` ratios improved from 0.751-0.884 to 0.874-0.933, and five final
  closeout reviewers voted `PRODUCTION GRADE`. Remaining callback/owned-entry
  row-view adoption is tracked by SOW-0091, and hostile row-pin bounds are
  tracked by SOW-0092.
- SOW-0086 - Rust Reader Performance Contract And Gap Analysis: completed.
  Established the Rust reader performance contract, added the Rust reader
  performance spec, implemented row-level mmap-backed payload lifetime for
  uncompressed DATA, added the compressed current-row arena path, improved
  facade metadata/data hot paths, added native zstd decompression with pure
  fallback, and mapped remaining Rust reader performance work to SOW-0087
  through SOW-0092. Final benchmark evidence shows Rust facade DATA enumeration
  faster than systemd DATA enumeration on every measured candidate, from 1.56x
  to 3.61x. Five read-only reviewers voted `PRODUCTION GRADE`.
- SOW-0085 - Codacy Coverage Reporting: completed. GitHub Actions now
  generates Rust, Go, Python, and Node.js coverage reports, uploads partial
  reports to Codacy with the selected account-token environment, and finalizes
  the Codacy coverage report. Final validation: GitHub Coverage run
  `26941281896` succeeded, Codacy analyzed commit `a822d23d`, coverage is
  62.0%, issues are 0, and security findings are 0.
- SOW-0075 - VM Historical systemd Validation: completed. Ubuntu
  18.04/systemd 237, Ubuntu 22.04/systemd 249, and Ubuntu 24.04/systemd 255
  VM-generated journals passed 18/18 cases with stock, Rust, Go, Python using
  repo-local `lz4==4.4.5`, and Node matching. RHEL 8.10/systemd 239 archived
  read-only validation also passed. Debian 11 is an accepted recorded blocker
  after SSH refused connections, QEMU guest agent was unavailable, no raw
  journals were generated, and the four-new-VM cap was exhausted. Five
  second-round read-only reviewers voted `PRODUCTION GRADE`.
- SOW-0076 - Independent Selective Real Corpus Verification: completed. The
  selective real-corpus runner now discovers real journal files read-only,
  selects representative sanitized feature classes, snapshots active files,
  compares systemd/Rust/Go reader digests, regenerates Rust/Go outputs in
  regular, compact, compact-zstd, and compact-fss modes, verifies generated
  files with stock journalctl, and writes sanitized JSON/Markdown reports. The
  recorded run selected 7 files from 7,195 discovered files and produced 77/77
  `ok` result rows with 0 discrepancies; five read-only reviewers voted
  `PRODUCTION GRADE`.
- SOW-0078 - Legacy jf Writer Unkeyed Rejection: completed. The legacy Rust
  `jf` writer remains public but now returns `UnsupportedJournalFile` before
  mutation when asked to append to historical unkeyed journal files. The same
  failure class found during review in the current `journal-core` append path
  was also fixed; five second-round read-only reviewers voted
  `PRODUCTION GRADE`.
- SOW-0079 - Directory Writer Reliable Active Replacement: completed. Rust,
  Go, Python, and Node.js high-level directory writers now treat
  append-incompatible or outdated active files like journald reliable-open:
  move the old active file to a collision-safe disposed `*.journal~` name and
  create a fresh active file. Low-level direct writer opens still return
  controlled unsupported-file errors; stock directory and cross-language
  matrices passed; five read-only reviewers voted `PRODUCTION GRADE` in the
  second whole-SOW review batch.
- SOW-0077 - Rust Historical Unkeyed Writer Rejection: completed. The current
  Rust writer stack now rejects historical unkeyed append-open and direct
  writer construction with `UnsupportedJournalFile` before entry mutation or
  assertion panic. Go, Python, and Node.js already had controlled writer
  rejection; historical reader support from SOW-0073 remains intact. Five
  read-only reviewers voted `PRODUCTION GRADE`; the related legacy `jf` writer
  assertion path is tracked by SOW-0078.
- SOW-0073 - Historical Unkeyed Journal Reader Parity: completed. A RHEL
  8.10/systemd 239 check found an unkeyed LZ4 journal that stock systemd
  verifies and reads. Go, Python, and Node.js reader-only keyed-hash gates were
  removed; Rust already selected keyed versus unkeyed hash by header flag. The
  v239 synthetic unkeyed/LZ4 offline and online matrices pass with current
  stock journalctl plus Rust, Go, Python, and Node.js matching 7 entries, 39
  payloads, and the same logical digest. Five read-only reviewers voted
  `PRODUCTION GRADE`; the Rust writer assertion follow-up is tracked by
  SOW-0077.
- SOW-0064 - Real World Journal Corpus Evaluation: completed after regression
  repair. The corpus harness, single-file repair work, focused 100-file
  real-corpus checks, raw reader/spool-writer experiments, systemd-version
  matrix, and sealed/FSS systemd-generated supplement are merged. Sealed/FSS
  historical coverage passed v252, v254, v258.8, v260.1, and v260.2 in regular
  and compact forms with 10/10 files passing and 0 discrepancies; durable
  reports store only sanitized counts, digests, command hashes, and FSS
  verification-key hashes.
- SOW-0027 - Netdata Reader API And jf Facade: completed after reopening two
  regressions. Field-name and unique-value enumeration use journal-native
  FIELD/DATA index traversal; Rust and Go now provide streaming unique-value
  visitor APIs used by file-backed `journalctl -F`; list-return APIs reuse the
  streaming path; Python and Node.js no longer do redundant same-file unique
  de-duplication; Rust's public default reader window is 32 MiB to avoid mmap
  churn; real-corpus high-cardinality benchmarks now match or beat libsystemd,
  and second-pass reviewers voted production-grade after the Go directory
  error-propagation fix.
- SOW-0055 - Rust Seek Cursor Systemd Parity: completed. Rust, Go, Python, and
  Node.js cursor conformance now covers found cursors, malformed cursor
  rejection, valid-missing cursor seek behavior, missing-cursor post-seek
  position, and Rust multi-file directory cursor positioning.
- SOW-0026 - Netdata SDK Integration Inventory And Cut Plan: completed. Netdata
  journal SDK integration inventory and cut plan are merged; no Netdata source
  edits were made. Component integrations remain mapped to SOW-0047 through
  SOW-0050.
- SOW-0063 - Cross Platform Portability: completed. Native Linux/macOS/Windows
  and repo-local QEMU FreeBSD validation passed for Rust, Go, Python, and
  Node.js; FreeBSD no-stock single-file and directory matrices passed; files
  generated on macOS, Windows, and FreeBSD passed Linux stock
  `journalctl --verify --file`; SOW-0071/SOW-0072 runtime dependencies were
  resolved for that validation. SOW-0071's later guard-coverage regression was
  resolved on 2026-11-01 by removing the static scan.
- SOW-0067 - Go Cross Platform Portability: completed. Go SDK portability
  implementation, whole-SOW reviews, Linux/Windows tests, FreeBSD/macOS compile
  checks, and parent native macOS/Windows generated-file validation passed.
- SOW-0068 - Rust Cross Platform Portability: completed. Rust SDK portability
  implementation, whole-SOW reviews, Linux tests, Windows target checks, native
  macOS/Windows validation, and Linux stock verification of non-Linux generated
  journal files passed.
- SOW-0069 - Python Cross Platform Portability: completed. Python SDK
  portability implementation, whole-SOW reviews, Linux tests, import-safety
  checks, native macOS/Windows validation, and Linux stock verification of
  non-Linux generated journal files passed.
- SOW-0070 - Node Cross Platform Portability: completed. Node.js SDK
  portability implementation, whole-SOW reviews, Linux package tests, native
  macOS/Windows validation, Node.js `>=22.15.0` runtime-floor repair, and Linux
  stock verification of non-Linux generated journal files passed.
- SOW-0072 - Dependency And Package Hygiene: completed. Removed the hidden
  Node native-install dependency risk by vendoring only the XZ WASM runtime
  files with license and hash provenance, added package tarball hygiene and
  tests, strengthened Rust serde flattener parity/provenance, and updated
  reviewer-pool instructions.
- SOW-0059 - Standard Benchmark Reporting: completed. Added a stdlib-only
  benchmark report generator for reader-core and writer-core JSON artifacts,
  documented the canonical report shape, added 15 report-shape/unit tests, and
  validated output against existing SOW-0058 reader and writer-core artifacts.
- SOW-0058 - Rust DATA Header Fast Path: completed. Rust DATA payload hot paths
  now parse only the 16-byte object header before validation and payload
  slicing. Correctness tests passed, read-only reviewers found no blockers, and
  benchmark evidence was mixed: single-file `sdk-payloads` and `facade-data`
  improved in the clean baseline/current comparison, but low-level
  `core-payloads` and some open-files medians were flat or lower, so this
  change does not conclusively explain the Go/Rust reader gap.
- SOW-0057 - Rust Live Whole-File Mmap Reader Option: completed. Rust live
  readers can explicitly opt into whole-file mmap through the existing
  experimental mmap strategy option while default live readers remain windowed.
  The compact/offline 100k-row benchmark measured Rust single-file
  `sdk-payloads` live/windowed at 2.52M rows/s and live/whole-file at 2.52M
  rows/s, so whole-file mmap does not explain the Go/Rust reader gap on this
  corpus.
- SOW-0056 - Go Reader Hot-Path Optimization Phase 2: completed. Go reader
  hot-path internals now avoid redundant DATA header parsing, preserve
  current-entry DATA-offset slice backing storage safely, return ENTRY headers
  by value, cache immutable compact/regular layout constants, and specialize
  regular/compact offset loops. The compact 100k-row reader benchmark measured
  Go single-file `sdk-payloads` live/mmap at 2.74M rows/s and `facade-data` at
  2.33M rows/s; Go open-files `sdk-payloads` live/mmap measured 2.40M rows/s
  and `facade-data` 1.99M rows/s, versus stock systemd DATA medians of 634k
  rows/s single-file and 628k rows/s open-files. Go tests, mixed-directory,
  cross-language, live regular/compact matrices, read-only reviewers, and audit
  passed.
- SOW-0054 - Node.js Reader And Writer Rust Port: completed. Node.js now carries
  the finalized reader/writer compatibility slice where practical under the
  no-native-runtime policy: byte-preserving RAW field access, active-file
  refresh, current-entry payload scanning, libsystemd-like facade DATA fast
  paths, no-existence-proof `seekCursor()`, parser bounds hardening, reader
  benchmarks, writer benchmark evidence, and updated docs/specs. Node.js package
  tests, directory/mixed/live/journalctl matrices, writer and reader
  benchmarks, same-scope read-only reviewer rechecks, and audit passed.
- SOW-0053 - Python Reader And Writer Rust Port: completed. Python now carries
  the finalized Rust reader/writer contract where practical for pure Python:
  mmap-backed normal and decompressed `.journal.zst` reads, active-file
  refresh at tail/end, byte-preserving raw payload access, current-entry
  facade DATA enumeration without full-entry materialization, context-manager
  cleanup, and retained writer policy/compression/compact/FSS parity. Python
  package tests, directory/mixed/live/journalctl matrices, reader benchmarks,
  and audit passed; remaining writer throughput limits are documented as a
  pure-Python runtime limitation.
- SOW-0052 - Rust Reader Last-Mile Optimization: completed. Rust reader payload
  scans now avoid redundant ENTRY/DATA materialization, reuse active mmap
  windows, cache current-entry DATA offsets safely, and return mmap-backed
  uncompressed facade payloads while preserving compressed reusable-buffer
  fallback. The compact 200k-row benchmark measured Rust single-file
  `sdk-payloads` live/windowed at 2.44M rows/s and `facade-data` at 2.24M
  rows/s versus stock systemd data enumeration at 537k rows/s; full Rust,
  directory, mixed-directory, live, journalctl query, and read-only reviewer
  gates passed.
- SOW-0051 - Node.js And Python Writer Performance: closed without
  implementation. Superseded by language-specific SOW-0053 and SOW-0054 after
  the user changed priority to Rust -> Python -> Node.js full-language ports.
- SOW-0046 - Python Node Reader Alignment: closed without implementation.
  Superseded by language-specific SOW-0053 and SOW-0054 after the user changed
  priority to Rust -> Python -> Node.js full-language ports.
- SOW-0043 - Rust Reader Libsystemd/Jf Parity: completed after second
  regression repair. Rust facade current-entry DATA enumeration now matches the
  systemd/libsystemd and old Netdata `jf` model: uncompressed DATA is returned
  directly from mmap-backed journal payloads, compressed DATA uses one reusable
  reader-owned decompression buffer, and active current-DATA state is
  invalidated only when a later operation supersedes that pointer. The compact
  100k-row benchmark measured Rust single-file `facade-data` live/windowed at
  about 1.17M rows/s versus stock libsystemd data enumeration at about 645k
  rows/s.
- SOW-0044 - Rust Reader Hot-Path Optimization: completed after regression
  repair. Rust `Live` reader bounds now use systemd-style cached mutable bounds
  instead of refresh-every-slice behavior; 100k-row compact `sdk-payloads`
  live/windowed measured about 1.34M rows/s versus stock libsystemd data
  enumeration at about 660k rows/s, with 6 `statx` calls in the profiled live
  hot-path run and passing Rust, directory, mixed-directory, live matrix, and
  read-only reviewer gates.
- SOW-0042 - Writer Final Certification: completed. Rust and Go writers are
  performance-certified for the accepted compact, no-compression, FSS-off direct
  and directory writer baselines. Node.js and Python writers are
  correctness-certified for the same baselines, but their high-throughput writer
  performance remains limited and is tracked by SOW-0051.
- SOW-0041 - Node.js Writer Rust Parity: completed. Node.js direct and
  directory writers now expose raw full-payload append, high-level `Log`
  entries inject indexed `_BOOT_ID` plus optional
  `_SOURCE_REALTIME_TIMESTAMP`, Node.js docs/specs record the Buffer plus
  positioned `node:fs` no-mmap runtime path, and Node package tests plus
  stock/cross-language binary, compression, compact, lock, and live matrices
  passed. Reviewer findings were resolved, with final Minimax and GLM
  confirmation at PRODUCTION GRADE.
- SOW-0040 - Python Writer Mmap And Rust Parity: completed. Python direct and
  directory writers now expose raw append parity, high-level `_BOOT_ID` /
  `_SOURCE_REALTIME_TIMESTAMP` metadata injection, and a whole-file mapped
  arena hot path. Python package tests, binary/compression/compact/live
  interoperability, and all-language lock matrix passed; writer-core compact
  baseline improved from ~468 to ~930 append rows/s.
- SOW-0037 - Writer Reference Closure: completed. Closed the Rust/systemd and
  Go/Rust writer reference matrix, fixed Go/Rust writer drift found during the
  pass, mapped Python/Node.js writer parity to SOW-0040 and SOW-0041, and
  corrected the initial short-hold lock-matrix failure as a timing artifact
  after a longer all-language lock run passed 8/8.
- SOW-0039 - RAW Byte Field Name Reader Representation: closed. Superseded by
  SOW-0043 so byte-preserving RAW reader representation is designed with the
  full reader parity work.
- SOW-0038 - Field Name Policy Layers: completed. Rust, Go, Node.js, and
  Python now expose RAW, JOURNALD, and JOURNAL-APP writer field-name policies;
  producer-specific field-name remapping has been removed from SDK code, docs,
  and public API. This is the `v0.3.0` / `go/v0.3.0` release target.
- SOW-0036 - Live Publication Modes And Fast Consumers: completed. Rust, Go,
  Node.js, and Python expose the shared `live_publish_every_entries` writer
  option. Default `1` keeps stock-compatible publication after every entry;
  `0` and `N > 1` are narrower latency-tolerant contracts. Whole-file mmap and
  Rust recent-DATA-cache-size changes were measured and not kept.
- SOW-0035 - Derived Rotation Policy: completed.
