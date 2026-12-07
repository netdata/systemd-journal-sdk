# SOW-0185 - Exact observed time with stable Logs paging

## Status

Status: completed

## Requirements

A single SDK Log stream may contain distinct entries with identical source microseconds. An opt-in Logs reader must keep the original incident window and return all of those entries exactly once across forward and backward pages. Existing callers retain the default response and paging behavior.

## Analysis

The default writer assigns strictly increasing journal times. The default Logs reader uses effective source time for window membership and for row anchors. Assigning display timestamps to ties after collecting a page cannot yield stable continuation keys.

## Pre-Implementation Gate

Status: ready

Problem / root-cause model: Source time can repeat. The physical journal time is a stable, strictly increasing key for a single SDK Log chain.
Evidence reviewed: Go and Rust Netdata request parsing, Explorer, writer and Logs response construction, plus the synthetic boundary replay.
Affected contracts and surfaces: Opt-in Go and Rust Logs API, response column metadata and row values. Existing reader defaults, file format and writer contracts remain valid.
Existing patterns to reuse: Current SDK directory queries, row materialization, source-time rules and exclusive directional anchors.
Risk and blast radius: Multiple independent streams can reuse physical times and are outside this mode. Exact source-time selection must account for delayed commits and page anchors outside incident time.
Sensitive data handling plan:

Only synthetic messages and times in tests and evidence.
Implementation plan: Add public Logs regressions, separate row cursors from source time in both implementations, document the producer contract and verify default behavior.
Validation plan: Run Go and Rust tests against on-disk files, check inclusive end-of-second selection, neighboring rows, both page directions and rotated files, review unchanged default output.
Artifact impact plan: Update the SDK query contract, consumer docs and SOW index.
Open decisions: The user approved the opt-in shared fix before integration with DNS.

## Implications And Decisions

The registered default keeps the existing systemd compatibility behavior. The exact mode is intended for a single writer whose physical times are unique across rotations.

## Plan

1. Reproduce the tied-time incident through the public Logs interface.
2. Implement opt-in time and cursor separation in both bindings.
3. Validate complete pages, source-window membership and unchanged compatibility behavior.

## Implementation And Review Plan

The implementation owner performs the whole-SOW review after testing. Record concrete failures and correct their cause before closing.

## Execution Log

Reproduced differences between the selection clock and the continuation key at a second boundary.

## Validation

Sensitive data gate:

The tests contain only synthetic message names, fields and timestamps. No captured journal data is included.

Full Go suite passed. The Rust SDK library passed on Linux arm64 (252 tests). Four existing macOS cases require non-UTF-8 filenames or the Linux root group.

## Outcome

Go and Rust expose opt-in observed-time Logs queries with a numeric journal cursor, independent incident bounds, unchanged compatibility defaults and documented single-chain requirements. Source times can arrive out of order or a later file can contain only delayed events.

Whole-change self-review checked admission by source time, both directions, physical anchors outside a second boundary, hidden cursor identity, histogram and facet counts, tail polling, default behavior, skipped sampling and timeout behavior. The Go suite and all 252 Linux Rust library tests passed. The reproduction checks a one-microsecond window and entries from three files. The wider macOS Rust workspace reached the library and failed four platform-dependent baseline tests involving non-UTF-8 filenames and the name of group zero. The same cases passed on Linux.

Artifact maintenance gate: The query spec and consumer documentation now describe both clocks. Existing compatibility and documentation skills still prescribe the applicable validation and source-ownership rules. No project policy or CLI contract changed.

## Lessons Extracted

An event timestamp and a unique continuation key serve separate purposes.

## Followup

The downstream DNS recorder consumes the opt-in mode after SDK validation.

## Regression Log

No regressions recorded.
