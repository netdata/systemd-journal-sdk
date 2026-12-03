# SOW-0181 - Preserve boot-relative clocks in directory writers

## Status

Status: completed

## Requirements

Correct boot-relative timestamps after active-file crash recovery in both SDKs. Netdata PR #25137 must preserve its ownership handoff, journal layout and SNMP retention. Change BootID selection at the directory-writer boundary and keep sequence identity and realtime ordering. Test omitted and explicit entry overrides, same-boot clamping, rotation, and stock journalctl readback.

## Analysis

Go Log replaces the configured boot on attach, unsupported-file replacement and rotation, and clamps using a scalar from the recovered file. Rust startup adopts a recovered boot; the directory writer similarly uses a scalar and the structured entry override can differ from indexed _BOOT_ID. Cleanly closed cross-boot tests miss recovery of a still-active segment. A Netdata-only rotation bypass can restart sequence identity or cause premature history loss during startup retention.

## Pre-Implementation Gate

Status: ready

Problem / root-cause model: The configured default and actual tail boot are distinct. The high-level writer must select one effective entry boot, clamp against the persisted tail only for that boot, and use that identity for storage and indexed metadata.

Evidence reviewed: Existing Go and Rust cross-boot tests, SDK source through append and rotation, and public Go probes comparing normal startup to two-pass rotation.

Affected contracts and surfaces: SDK directory recovery, high-level append options, indexed metadata and per-boot timestamps. Low-level writer options and journal structure, names, lifecycle, path ownership, eviction and realtime remain as documented.

Existing patterns to reuse: Existing chain selection and sequence recovery, timestamp options and index readback. Preserve precomputed metadata for the configured boot.

Risk and blast radius: Netdata SNMP and DEM consume the Go SDK. Runtime callers with explicit boot overrides must retain those overrides. Avoid extra filesystem reads or heap allocation on append for ordinary configured-boot entries.

Sensitive data handling plan:
Use synthetic identities, timestamps and temporary files. Use no live journals or identifying values.

Implementation plan: Add public writer regressions. Separate the configured boot, tail clock and actual entry boot in both languages. Verify README/spec descriptions and backport the fix to the Netdata pin lineage.

Validation plan: Verify Go/Rust recovery and rotation, same-boot restart, real entry and field readback, Rust structured override, Go and Rust directory writer suites, interoperability and stock journalctl, followed by Netdata SNMP/DEM validation.

Artifact impact plan: Update affected writer READMEs and product-scope text. No instructions, skill or framework changes. Complete this SOW and record its ledger result after validation.

Open-source reference evidence: netdata/systemd-journal-sdk @ 83eabc588bf10ac21a71a3004f8c335ee595ce9f, go/journal/log.go and rust/src/crates/journal-log-writer/src/log; Netdata PR #25137.

Open decisions: None. The user approved the shared SDK fix and narrow pin.

## Implications And Decisions

1. Approved D07-6 option A. Fix Go and Rust boot identity at the SDK boundary and prepare a narrow revision for Netdata.

## Plan

1. Prove the active recovery defect and metadata mismatch.
2. Implement effective-boot selection and clock scoping while preserving file management.
3. Validate, review and prepare the consumer pin.

## Implementation And Review Plan

Self-review both writer paths and their tests after validation. If validation fails, record the failure and fix or isolate it before publication.

## Execution Log

### 2026-12-02

- Recorded approval and verified SDK master and the Netdata PR baseline.
- Reproduced the previous-boot default on both languages. Go additionally read 86,400,000,003 microseconds for an explicit new-boot entry that supplied 42.
- Repaired configured identity and boot-clock recovery, rotation, and structured boot override metadata. Added synthetic child-process crash regressions.
- Prepared narrow backport commit `5eea9cd06f336bced8addfc9d041d136ec4595c1` on top of the constructor-fix pin.

## Validation

Acceptance criteria evidence: Both regressions read the actual ENTRY boot, indexed _BOOT_ID, clock and continuous sequence across an abruptly exited writer, rotation and a same-boot restart. Go checks the index in both naming and retention modes. Existing realtime and retention tests pass.

Tests or equivalent validation: Full Go journal race suite on macOS, focused Go backport race and vet, and all 107 Rust writer tests plus the doctest on Linux. The backport's Rust recovery regression passes. Stock journalctl 261.3 accepts the synthetic Go and Rust boot recovery files. This is format verification and does not claim journalctl rewrite parity.

Real-use evidence: Netdata PR #25137 is the downstream validation gate for SNMP and DEM on the pinned Go revision. The SDK test writes and reads real journal files using public writer APIs.

Reviewer findings: Whole-change self-review checked every changed identity/clock assignment, lifecycle boundary and override path. Kept the standard Rust metadata field cached. The alternate boot field is formatted in stack storage.

Same-failure scan: Searched the Go directory writer and Rust directory writer for boot assignments, clamp floors and _BOOT_ID injection. Low-level writers already select the effective boot before their same-boot check. No low-level or file format change.

Artifact maintenance gate: Updated the Go and Rust writer READMEs and product-scope text. No instructions, skills, or generated artifacts changed. Recorded the completed SOW in both ledgers.

Follow-up mapping: PR #25137 tracks consumer integration and validation.

Sensitive data gate:
Validated using synthetic data only.

## Outcome

Both SDK directory writers preserve configured boot identity and use the latest retained entry for the effective boot as the monotonic floor, including when another boot intervenes.

## Lessons Extracted

Clock ordering must be scoped to the boot associated with the emitted entry.

## Followup

Netdata PR #25137 consumes the verified pin and validates SNMP and DEM.

## Regression Log

## Regression - 2026-12-02

PR #30 review reproduced an A/B/A failure with directory-writer timestamps
100, 1, and 20. The second A entry keeps 20 because the previous physical entry
is from B. A's indexed posting is no longer chronological and a monotonic seek
for 20 returns 100. The indexed seek regression failed on the original code in
both languages. The original recovery tests covered a fresh boot and a
same-boot resume without switching back to a previously indexed boot.

Pre-implementation gate: ready. User requested fixes for production-reachable
GitHub findings. Restore a floor for the effective boot using the DATA posting
for that boot in the active file and the latest matching same-sequence retained
segment on a miss. Preserve the adjacent-tail fast path and the file layout,
retention, sequence handling, and low-level exact-writing options. Keep Go/Rust
parity and document the per-boot floor. The approved Netdata #25137 pin
`5eea9cd06f336bced8addfc9d041d136ec4595c1` remains unchanged. Use synthetic
boot identifiers and temporary journals. Validate indexed seeking, rotation and
reopen readback in both languages, then run writer regressions, stock verification
where available, and the SOW audit before publication.

Both implementations use the adjacent same-boot tail directly during ordinary
appends. Boot switches look up the requested boot's indexed posting in the
active segment, then retained archives in the same machine and sequence chain
on a miss. New tests seek boot A at 101 after the A/B/A append in active,
rotated and reopened journals. The API reference, writer guides and product
spec describe the per-boot floor and distinguish the low-level writer contract.

Validation passed: the Go journal race suite and vet, the final focused Go
race tests, all 108 Rust log-writer tests and the doctest, and stock journalctl
261.3 verification of Go and Rust interleaved-boot files. The SDK SOW audit
passed. Codacy's linked analyzer findings on the original PR head were limited
to test code. This SDK PR follow-up leaves the verified Netdata pin unchanged.


## Regression - 2026-12-03

User approved SDK PR #30's three open review fixes, Go/Rust parity validation,
push, and individual replies and resolutions. The verified Netdata PR #25137
backport must stay at `5eea9cd06f336bced8addfc9d041d136ec4595c1`. No new broad
review rounds.

Pre-implementation gate: ready. At netdata/systemd-journal-sdk @
3f66bcb26d2d9699bfeac420bcf4e8638dbdda30, go/journal/log_boot.go:9 skips indexed
history when the saved boot ID is zero. A synthetic retained journal with this
header condition is readable and has a boot A posting at 100. The normal Go
reopen appends 20, and a scratch probe allowing the lookup appends 101. Rust
already models a recovered tail separately from its boot ID in
rust/src/crates/journal-log-writer/src/log/chain.rs:240 and uses mmap in
rust/src/crates/journal-log-writer/src/log/boot.rs:29. Go explicitly chooses the
positioned-read reader at go/journal/log_boot.go:30 and :63. A cold read-only
lookup can copy a 32 MiB window. The interleaved Go regression at
go/journal/log_interleaved_boot_test.go:39 also runs any installed journalctl
against a compact file, including releases that cannot read that format.

Implement an explicit Go tail-entry presence marker and keep the adjacent
same-boot fast path. Open both Go posting lookup paths with the existing
mmap-first fallback mode. Exercise missing tail boot metadata and indexed floor
for both languages, then run Go and Rust writer tests, real old and current
stock journalctl where available, and mapped-access evidence on the boot-switch
path. Keep the Go SDK assertions independent from the optional compatible
stock journalctl check. Preserve format, sequence, realtime, retention, writer
exclusion, low-level paths, and the backport. The synthetic fixture changes only
the archive's tail boot ID and does not model a specific native failure mode.
Update the product spec and SOW ledgers, then audit and close the SOW. The
existing public writer docs already describe the latest retained per-boot entry
as the floor. No new dependency, skill or project rule is needed.


Validation and self-review:

- The new Go subcase fails when the original zero-boot guard is restored
  because the third entry is absent from the monotonic seek at 101. The same
  indexed test passes in Go and Rust with a cleared tail boot ID, with actual
  ENTRY clock, identity and sequence asserted. The active, rotated and
  normal reopened controls also pass. Rust runtime code already falls back
  from a recovered nil boot ID and uses mmap, so only its regression changed.
- Both Go posting lookups now use the SDK default mmap-first mode. An identical
  benchmark helper on a synthetic 64 MiB active segment used approximately
  32 MiB/op with forced positioned reads and 1,496 B/op with mmap. The paired
  samples ran about 2.4–2.9 ms/op and 0.33–0.47 ms/op on macOS/arm64. The
  allocation evidence applies to that workload size and the active lookup.
  The same-boot and empty-history checks still avoid indexed I/O.
- The full Go journal race suite and Go vet passed on macOS. Pure-Go Linux
  arm64 and Windows amd64 journal test binaries built. The unprivileged
  Linux Rust 1.91 writer suite passed 108 tests and one doctest. Target reuse
  first surfaced stale local artifacts, and the fresh build used an
  unprivileged account for the remove-permission test.
- Native journalctl 249.11 rejected the baseline compact test files with
  `Protocol not supported`. The updated test passed all SDK assertions and
  skipped only the four external verifier subtests with 249.11. With stock
  journalctl 261.3, the Go and Rust interleaving regressions verified each
  unmodified file. The deliberately altered archive is used for SDK recovery
  coverage. No journalctl rewrite parity is claimed.
- Reference audit: searched `git grep -n -E 'tailBootID|last_boot_clock|indexedBootMonotonic|boot_monotonic_floor|requireCompactJournalctl' -- go/journal/log*.go rust/src/crates/journal-log-writer/src`.
  Verified Go's chain recovery, replacement, attachment and committed append
  update the clock together. Rust already carries tail presence independently.
  Retained the existing archive scope and adjacent-tail shortcut. The package
  test helper gates the new compact verifier without changing other tests.
- Traceable source: systemd/systemd @ v251,
  src/libsystemd/sd-journal/journal-def.h:136 and
  src/libsystemd/sd-journal/journal-file.c:386, and systemd/systemd @ v252,
  src/libsystemd/sd-journal/journal-def.h:150.
- Artifact maintenance: the product spec now names missing-tail recovery.
  Existing public writer docs already describe the effective-boot floor.
  The SOW ledgers record this follow-up. Instructions, skills and generated
  artifacts have no changes. Codacy's four prior annotations at this head
  affected test code only. Three are size or complexity thresholds. The
  fourth flags `current_exe()` used only to launch a synthetic test process.
  No further changes are needed for those annotations in this SOW.
- Sensitive data gate: used only temporary journals with synthetic boot IDs
  and payloads. The verified Netdata backport stays at
  `5eea9cd06f336bced8addfc9d041d136ec4595c1`.

Project audit: the active SOW validation reported SOW initialization complete and clean.

## Master integration - 2026-12-03

The user requested resolving SDK PR #30 against master after SDK PR #29
merged. The merge preview between SDK PR #30 at `d3783df` and master at
`9d08e16` identified two conflicts in the SOW status indexes. Each branch
added a distinct completed SOW at the same position. Keep both records and
the newer date. The automatic merge of the Go constructor, Rust test
registration, API reference and product spec must preserve both features.
Verify the combined SDK with the Linux constructor-cleanup and boot-recovery
regressions, the Rust writer suite, and the SOW audit. Use synthetic journals
only. Publish as a merge commit and keep the verified Netdata backport ref.

Both indexes retain SOW-0180 and SOW-0181. The source and spec match the
automatic merge. Linux Go race tests for failed constructor cleanup,
recovered active clocks and interleaved boots passed, as did Go vet. The
unprivileged Linux Rust writer suite passed 109 tests and one doctest. Stock
journalctl 261.3 verified the Go and Rust regression output. The SOW audit
reported a clean result. No dependency or consumer pin changed.


## Regression - 2026-12-03

The user requested the Go test cleanup after reviewing Codacy on SDK PR #30.
At netdata/systemd-journal-sdk @ a10d45af0d1271e1146b6277a11ebc83c0a0086a,
go/journal/log_boot_test.go:45 places fixture startup, three writing phases,
file readback and output assertions in one closure. Codacy measured 110 lines
and complexity 30 against limits of 100 and 20. The same test already ran
stock journalctl six times on systemd 261.3. On 249.11 the existence-only
check invoked an incompatible verifier and failed both modes.

Pre-implementation gate: ready. Separate fixture setup, write/reopen phases
and readback assertions into small Go test helpers. Keep both machine and
owner modes, abrupt exit, structured and raw options, same-boot restart,
sequence, monotonic and _BOOT_ID assertions, and index plus stock validation.
Reuse the existing compact-tool gate in a stock-only subtest. No new test
scenario, product behavior, Rust code or Netdata pin change is in scope.
Only synthetic temporary journals are used. Compare the same Lizard analysis
before and after, run focused Go and stock-tool regressions, and audit the
completed SOW. Existing public docs and product spec already describe the
tested behavior.


Validation and disposition:

- Lizard 1.26.1 reproduced Codacy's 110 lines and complexity 30 on the
  original Go test. The rewritten file has a highest routine length of 33
  and a highest complexity of 9, below both Codacy limits.
- Focused Go boot recovery and interleaving race tests and journal vet passed.
  Linux systemd 249.11 ran both SDK crash-recovery cases and skipped only
  the two stock verification subtests. Systemd 261.3 ran and passed all
  six stock file verification calls after the change.
- Reviewed the original and new append sequences and checked all old test
  requirements against the new helpers. Kept the same failure and readback
  assertions, compact layout, fixture identities and stock-tool coverage.
  No product, Rust, specification, dependency or Netdata pin change. Updated
  the completion indexes and used only synthetic journals and scratch data.
  The active SOW audit reported SOW initialization complete and clean.
