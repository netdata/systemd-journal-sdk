# SOW-0196 - Equal timestamps beyond the per-file page limit

## Status

Status: open

Sub-state: follow-up from SOW-0193. Pending a decision on batch size.

## Requirements

Keep equal-time rows reachable through the default Go and Rust Netdata
functions. Check both directions with distinct messages and no source
timestamps. Preserve the existing generic Explorer limit.

## Analysis

At dab5e035 and f3a3f6d7, a single synthetic journal with offsets
100, 100, 100, 102 microseconds from a fixed epoch and `last=2` returned
messages 2, 1, 4 over successive forward pages. The backward mirror with
98, 100, 100, 100 returned 3, 4, 1. Both SDKs missed one tied message.

Go `pushExplorerRowIfWanted` and Rust `push_explorer_row_if_wanted` cap
each batch before the cross-file merge. The strict timestamp anchor
cannot recover the other rows at the same time on the next page.

## Pre-Implementation Gate

Status: needs-user-decision

Determine the response and memory budget for a single large tie group
before changing the per-file limit. Measure ordinary and large groups
in both SDKs. Validate page identities, counters, cancellation and memory
use across full, data-only and delta queries.
