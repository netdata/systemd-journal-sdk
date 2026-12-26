# SOW-0197 - Sparse forward searches in overlapping files

## Status

Status: open

Sub-state: generic journals only. Ordered-journal paging is covered by
SOW-0193. A general solution needs a design that also handles clock rollback.

## Requirements

Reduce full-text search work in Go and Rust when a forward row-only page
is full but a later overlapping file has too few hits to fill its batch.
Preserve the public API, row selection and per-file batch semantics. Use
ordinary journals without source timestamps to isolate this problem.

## Analysis

In the superseded draft at f39b498e, a 200-row request with no hits in the
last file examined 100,201 rows. The default loop can skip that file
entirely, losing rows when it does have hits. The ordered-journal opt-in
examines 201 rows in the fixture, using an input guarantee that arbitrary
journals cannot supply. Checking every remaining ENTRY
header after the first 200 candidates helped that case, but one early
miss followed by dense hits then cost a full scan instead of 401 rows.
A single high commit time cannot prove the rest of the file is outside
the page. Skipping individual matches can also change which rows fill
the per-file batch before the clock moves backward.

## Pre-Implementation Gate

Status: needs-design

Compare designs with the forward overlap benchmarks in both languages.
Include a late first hit, a rollback, indexed filters, large payloads and
cancellation. Measure headers visited as well as payload work, allocations
and elapsed time. Reject unbounded extra work on dense or indexed hits.
