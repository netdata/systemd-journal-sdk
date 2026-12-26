# Explorer And Netdata Queries

The Explorer API is for log-explorer workloads:

- exact indexed filters;
- selected facet counters;
- optional histogram;
- optional full-text search;
- optional returned rows;
- progress and cancellation control in Netdata-oriented wrappers.

It exists because the generic row enumeration APIs cannot be optimal for every
log-explorer shape.

## Query Flow

```text
files selected by directory/time/source
  -> indexed filters create candidate ENTRY offsets
  -> candidate rows are scanned only when facets, histogram, FTS, or returned
     rows require row data
  -> reusable DATA offsets are classified once per traversal pass
  -> selected facets and histogram values are counted
  -> returned rows are expanded only for rows that will be returned
```

## Default Strategy

`Traversal` is the default Explorer strategy.

It is the production default because it supports:

- first-value accounting;
- source-realtime-bounded queries;
- FTS;
- selected returned rows;
- selective filters.

It uses indexes to slice candidates, then scans only the candidate rows needed
for the requested outputs.

`ExplorerAnchor::Auto` is the default scan-start policy. Forward queries start
near `after_realtime_usec` when present, otherwise at the head. Backward queries
start near `before_realtime_usec` when present, otherwise at the tail. Explicit
head, tail, or realtime anchors are for callers that need a specific cursor
behavior.

## Index Strategy

`Index` derives all-values facet and histogram counts from FIELD/DATA chains
and DATA entry posting lists.

It is exact only for a narrower query shape:

- all-values accounting;
- commit-realtime time semantics;
- no FTS;
- supported facets/histogram only.

It can be much faster for narrow unfiltered all-values queries and
histogram-only queries. It can be slower for many facets or selective filters.
Use it only after measuring the target query shape, or use `Compare` to verify
logical equality and timing.

## Compare Strategy

`Compare` runs traversal and index, verifies logical equality, and returns
timing/counter diagnostics. Use it for testing and query-shape validation, not
normal production serving.

## FirstValue Versus AllValues

`FirstValue` is the default:

- one selected field contributes at most one value per row;
- duplicate values for the same field in the same row are ignored;
- traversal may stop after all selected fields are found.

`AllValues` is exact for rows that intentionally contain repeated values for
the same field. It scans more DATA and is slower.

## FTS

FTS requires inspecting searchable payloads. It disables many shortcuts because
the query asks about content, not only indexed field/value membership.

Use FTS only when the request needs text search. Do not enable FTS to implement
exact field filters; field filters should use journal indexes.

## Facets And Histogram

Facet and histogram fields are the fields that must be expanded during
candidate-row traversal.

Filter fields do not need expansion for exact filtering; filters use indexes.
Returned rows are expanded only after the selected rows are known.

After selecting a page, both SDKs open each file on that page once to read
the selected entries at their recorded offsets. This also avoids decompressing
a whole `.journal.zst` file for every row.

If rotation, retention or damage makes a selected entry unavailable, the row
keeps its place, timestamp and file path. Its journal fields are empty. The
response sets `partial` to `true` and lists the file and cursor in
`_journal_files.errors`.

The file ID and cursor identify the selected entry. A query can still read
incorrect fields if a damaged entry points to another valid DATA object.
To check those links, exclude writers and run `VerifyIndex` in Go or
`verify_index` in Rust. See [[Indexed-Snapshots|Index verification]].

## Debug Row Traversal Is Not Production

Do not enable `debug_collect_column_fields_by_row_traversal` in production.

This flag exists only to debug Explorer discrepancies. If setting it changes
the result from wrong to right, the Explorer has a bug or an incomplete column
catalog path. Benchmark or compatibility success with this flag enabled is
invalid evidence.

## Netdata Function Boundary

The Rust and Go product SDKs expose Netdata-shaped logs function APIs over
Explorer.

That layer handles:

- Netdata request parsing;
- default facets, view columns, and histogram field;
- field presentation transforms;
- progress callbacks;
- cancellation callbacks;
- timeout behavior;
- plugin-compatible response envelopes.

Histogram responses include the libnetdata-style chart envelope used by the
Netdata UI: `summary`, `totals`, `result`, `db`, `view`, and `agents`.
`view.dimensions.names` and sibling dimension arrays are present even when the
selected time window has no values for the histogram field.

The generic SDK Explorer stays separate from Netdata-specific response shaping.

### Paging overlapping application logs

Use Go `WithOrderedJournalPaging()` or Rust `with_ordered_journal_paging()`
on the Netdata Logs function when several writers share a query directory.
For example, one job can rotate files while another keeps a single file
open. Default forward paging can miss rows in the long file because it
stops when the next file starts beyond the page.

Use this option only if the following conditions hold for every selected
file, including archives.

- Journal realtime strictly increases within the file. The SDK's high-level
  Log writers enforce this. Different files can share timestamps.
- Each entry pages by journal realtime. An earlier
  `_SOURCE_REALTIME_TIMESTAMP` would change the effective time.
- If caller state supplies a file start time, it must be at or before
  the first entry's journal timestamp. When unsure, leave Go
  `MsgFirstRealtimeUsec` as `nil` or Rust `msg_first_realtime_usec` as
  `None` to use the journal header.

The SDK trusts these guarantees. A clock rollback, duplicate times within a
file or an earlier source time can cause missing rows. A cached start time
even one microsecond too late can hide a tie at the page boundary.

For forward `data_only` pages without `delta` or `tail`, the SDK stops
scanning each file once it has retained `last` eligible rows from that
file. It still checks other files for earlier rows and ties at the page
boundary. Keep all returned rows, even if there are more than `last`.
Pass the first returned `timestamp` as the next exclusive `anchor` and keep
the time window unchanged. Other query modes and timestamp presentation
stay the same.

### Paging a single application journal by observed time

Use Go `WithObservedTimePaging()` or Rust `with_observed_time_paging()` on the
Netdata Logs function for a directory containing a single SDK Log chain. Its
entry realtime must be unique across the active file and all archives. Supply
the observed microsecond as `_SOURCE_REALTIME_TIMESTAMP` when writing. The
SDK uses that value when it is positive and precedes commit time. Otherwise it
uses commit time. In Go, keep the query returned by `WithObservedTimePaging()`.
Replacing its `Profile` changes the display formatting and preserves the selected paging mode.

The incident window, displayed `timestamp`, facets and histogram use observed
time. For `after` and `before`, values of 1,000,000,000,000 or greater are Unix
microseconds. The earliest exact microsecond bound is January 12, 1970 at
13:46:40 UTC. Smaller values use the existing seconds rules, including relative
times. Absolute second bounds include the whole boundary second. Microsecond
bounds include the specified instant.

With only a microsecond `after`, the window ends at the end of the current
second. With only a microsecond `before`, the window covers the 600 seconds
ending at that instant. Zero has the same effect as omitting that endpoint.
When both bounds are omitted or zero, the default window is one hour. The
normalized request reports both bounds as `after_usec` and `before_usec`.

Page order and row identity use the hidden `journal_timestamp` column. Read
the column name from `pagination.column` and pass its value back unchanged as
the exclusive `anchor`. Cursors are always in microseconds, including values
below the bound threshold. Keep the same incident bounds when the cursor falls
beyond the end of the selected second. Both page directions can return
several rows with the same displayed timestamp.

Full responses count facets and histogram values across the entire incident
window even when an anchor limits the rows and page counters. Row-only pages
use `data_only`. When `delta` is also enabled, counts are scoped to the cursor
range so a tail poll can add them to the previous result. For example, a
completed tail poll with 600 matches and a two-row page returns two rows and
counts all 600. In either paging direction, the SDK continues scanning for
matches after the page fills.

Exact counts disable sampling. A later file can contain delayed entries for
an older incident, so a full query may read newer files until it reaches the
deadline or the end of the journal. Keep the journal retention
bounded. The default systemd-compatible function continues to page by
`timestamp` and uses its existing source-time slack and sampling.
