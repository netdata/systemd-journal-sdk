# SOW-0181 - Preserve boot-relative clocks in directory writers

## Status

Status: completed

Sub-state: Both SDK writers and the narrow Netdata backport validated.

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

Sensitive data handling plan: Synthetic identities, timestamps and temp files. No live journal or identifying values.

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

Sensitive data gate: Synthetic data only.

## Outcome

Both SDK directory writers preserve configured boot identity and scope the persisted monotonic floor to the effective entry boot.

## Lessons Extracted

Clock ordering must be scoped to the boot associated with the emitted entry.

## Followup

Netdata PR #25137 consumes the verified pin and validates SNMP and DEM.

## Regression Log

None.
