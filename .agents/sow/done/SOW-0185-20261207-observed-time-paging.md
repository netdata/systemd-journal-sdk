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

## Regression - 2026-12-07

Review of the public Logs API found two reachable cases. Full anchored requests narrowed facet and histogram counts to the page cursor. The Go opt-in also disappeared when a caller replaced the public display profile. Validate full and incremental responses independently in both bindings. Reproduce profile replacement through the public Go API, decouple selection mode from display and retain the original default public struct layout. Review the suggested nil dereference through the public parser with missing, one-sided and relative bounds. Record the results before publishing the corrections.

The full anchored fixture returned facet and histogram counts of two backward and one forward where the incident contained four. The existing regression asserted totals only on the unanchored first page. Full queries now apply the cursor to eligible rows and retain the whole incident for aggregates. Incremental deltas retain cursor-scoped counts because the dashboard adds them. Both SDKs exercise forward, backward and tail paging. The original Go implementation hid mode in a display-profile decorator. Replacing the public profile reset pagination to the display timestamp. The Go query keeps its mode separately and preserves the original two-field default function layout. An on-disk regression replaces the profile, verifies its row formatting and reads both tied rows. The Rust query already stores mode independently. Public Go requests with omitted, one-sided and relative bounds all returned two normalized times. The original end-to-end tie regression remains intact.

The full Go suite and all 253 Linux arm64 Rust library tests passed. All 39 documentation examples passed, along with wiki and duplication validation. The downstream DNS and shared event journal race tests passed against the corrected local SDK. Whole-change review checked the default Go public surface, source-time membership, exclusive row keys, full aggregates, incremental aggregation and display formatting. The regression fixtures contain only synthetic data.

## Regression - 2026-12-08

The Codacy gate flagged complexity 23 in the Go observed-time regression. Extracted the directional page walk and retained the fixture, exact-window and tail cases, facet and histogram checks, row identities, and both anchor directions. Lizard 1.17.31 reproduced 23 on the parent and reported 8 for the revised test and 16 for the helper against a limit of 20. The focused test and full Go suite passed. No public API or runtime behavior changed. The unrelated Rust archive-sync test observes a process-wide counter. SDK PR #31 adds the missing guard around another test that drops a journal, and Rust coverage passed on that PR.

## Regression - 2026-12-08 (delta counts after a full page)

The public Logs replay returned two correct rows but counted only 128 of 600 matches. It reported a complete tail response and advanced the watermark. Earlier tests used fewer entries than the periodic per-file stop check. Go and Rust share this stop condition. The user approved preserving exact cursor-scoped counts in all observed-time delta requests and retaining default compatibility behavior.

Plan and acceptance: exercise the public Go and Rust APIs with a 30-second burst and a two-row page. Prove the existing failure for tail, forward and backward deltas. Disable the compatibility early stop for observed-time deltas, preserving bounded row retention, deadlines and cancellation. Verify item, facet and histogram counts, cursor identities, and an unchanged next tail poll using the returned watermark. Run the SDK suites and review the other stop conditions before publication.

The new Go and Rust tests failed on the previous revision. Each direction stopped at 128 matches and reported a complete result. With the opt-in guard, the 30-second tail replay returns rows 600 and 599. The matched count, summed facets and summed histogram each equal 600. Polling again with the returned row cursor and last-modified value gives 304. With interior anchors the forward delta counts 499 and the backward delta counts 400. Each test checks the two returned row identities and both service totals. A separate replay of the original single-service fixture also matched the full-query baseline of 600.

The complete Go suite, all 256 Rust SDK library tests on Linux arm64, wiki validation, all 39 documentation examples using the workspace lockfile, and the production duplication check passed. The SOW audit reported a clean initialization. Review confirmed that both SDKs already disable the separate per-file row budget and between-file page stop for delta queries. The change keeps bounded row retention, existing cancellation and deadline reporting, and the default compatibility shortcut. The public guide and query spec describe the full-range cost for exact deltas. Only synthetic journal data was used. No new follow-up or project policy change is needed.

## Regression - 2026-12-08 (one-sided absolute microseconds)

A four-entry replay through both public SDKs showed that an after-only absolute microsecond cutoff admitted an earlier row and a before-only cutoff selected a recent row outside the incident. The relative-seconds normalizer treated the single microsecond value as seconds before applying its time shift. The previous missing-bounds fixture only checked the ordering of the normalized bounds for relative inputs.

The user approved a Go and Rust fix and public regression tests for the rows returned. Preserve the supplied endpoint exactly. For after-only queries derive the upper endpoint from the current second. For before-only queries use the 600-second lookback for a missing after bound, ending at the supplied microsecond. Zero represents an omitted endpoint under the existing API. Keep the compatibility mode and existing two-absolute-bound behavior. Reproduce the failure before editing the parsers, run the focused and wider SDK tests, and rerun the original four-row cross-language replay before publishing.

Both SDK regressions failed on the previous parser and passed after the repair. The fixtures check the rows at the cutoff and one microsecond on either side, the two sides of the inclusive lookback start, and a future row. Both omitted and explicit-zero counterparts produced the expected rows. The original four-row replay selected rows 3, 2 and 1 for after-only, and rows 1 and 0 for before-only, in both languages. Row 1 was exactly at the cutoff. The one-sided seconds controls, the exact point query and the default-window control also passed.

The full Go suite, all 257 Linux arm64 Rust SDK library tests, wiki validation, all 39 documentation examples with locked dependencies, the production duplication check and the SOW audit passed. Self-review checked both unit thresholds against the existing timestamp conversion, inclusive window arithmetic, row identities, and dispatch to the compatibility parser. The public guide and query spec describe the new behavior. The tests and replay used only synthetic data. The previous PR head's Rust coverage failure was in the archive-sync test already tracked in SDK PR #31.

## Regression - 2026-12-08 (observed-time cursor units)

Both public Logs APIs reinterpret a returned microsecond cursor below 1,000,000,000,000 as seconds. A four-row replay crossing that boundary repeated the first page when the oldest returned cursor was passed back. The previous fixtures used larger cursors.

The user approved consuming returned observed-time cursors verbatim, keeping seconds support for incident bounds, documenting the numeric threshold, and distinguishing the missing-after fallback from the ordinary default window. Add public tests for forward and backward continuation, verify that they fail before changing the parser, rerun the replay and the SDK suites, and reply in both review threads after publication.

New Go and Rust public paging regressions failed on the previous revision. The backward query repeated its first page in both SDKs, and the forward Go query skipped the second page. After the parser correction, each SDK returned all four cursor values once across two pages in both directions. The third page was empty. On the original shared-file replay, passing back 999999999999 returned 999999999998 and 999999999997. Exact point bounds at the threshold and in 2000 selected their rows. A bound one microsecond below the threshold still followed the seconds rule.

The full Go suite, all 258 Linux arm64 Rust SDK library tests, 39 documentation examples, wiki validation, the production duplication check and the SOW audit passed. Review traced both anchor parsers, the compatibility window check, tail direction and the separate bound normalizers. The public guide and query spec describe the numeric unit rule. The fallback wording now distinguishes a missing lower bound from the one-hour default when both bounds are omitted. Only synthetic journal data was used.
