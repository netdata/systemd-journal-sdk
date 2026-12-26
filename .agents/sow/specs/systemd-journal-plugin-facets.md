# systemd-journal Plugin And Facets Behavior

## Scope

This specification records the current behavior of Netdata's
`systemd-journal.plugin` plus the generic facets engine, as the target behavior
for the SDK optimized explorer API.

The goal is not to clone Netdata implementation details blindly. The goal is to
preserve the query semantics Netdata users depend on while giving later SDK
work a precise target for a faster implementation.

## Evidence

Primary source:

- `ktsaou/netdata @ b695fa41f8ef`
  - `src/collectors/systemd-journal.plugin/systemd-journal.c`
  - `src/collectors/systemd-journal.plugin/systemd-journal-execute.h`
  - `src/collectors/systemd-journal.plugin/systemd-journal-function.h`
  - `src/collectors/systemd-journal.plugin/systemd-journal-sampling.h`
  - `src/collectors/systemd-journal.plugin/systemd-internals.h`
  - `src/collectors/systemd-journal.plugin/systemd-journal-files.c`
  - `src/collectors/systemd-journal.plugin/systemd-journal-annotations.c`
  - `src/collectors/systemd-journal.plugin/systemd-main.c`
  - `src/libnetdata/facets/facets.c`
  - `src/libnetdata/facets/facets.h`
  - `src/libnetdata/facets/logs_query_status.h`
  - `src/libnetdata/facets/README.md`

The core facets files are byte-identical in `netdata/netdata @ 5d611c4ce8c2`
for `facets.c`, `facets.h`, and `facets/README.md`. The systemd plugin wrapper
and `logs_query_status.h` differ between the local upstream checkout and the
fork checked here, so this spec cites the fork for integration behavior.

Timestamp-filter correction source:

- `netdata/netdata @ 3698c13071e8`
  - `src/libnetdata/facets/facets.c:2798-2813`
  - `src/plugins.d/FUNCTION_UI_REFERENCE.md:117-125`

## Glossary

- **Entry / row**: one journal event.
- **Field**: a journal field name, such as `PRIORITY` or `_SYSTEMD_UNIT`.
- **Value**: the field value after the first `=` separator in a journal DATA
  payload.
- **Facet key**: a field whose values are collected and returned as filter
  options.
- **Facet value counter**: a count for one value of one facet key under the
  query's selection semantics.
- **Histogram key**: one facet key whose values become histogram dimensions.
- **Top-N rows**: the `last` retained rows returned to the UI.
- **Anchor**: a microsecond realtime timestamp used for paging relative to a
  previous response.
- **Slice mode**: native backend filtering through journal indexes before row
  traversal.
- **Data-only mode**: fast paging mode that returns rows without full facet and
  histogram analysis unless delta output is requested.
- **Delta mode**: data-only companion mode that emits `*_delta` objects for the
  scanned incremental range.
- **Tail mode**: data-only conditional follow mode using `if_modified_since`.
- **FTS**: full-text search with Netdata `SIMPLE_PATTERN` matching.

## Query Surface

The function name is `systemd-journal`; its description is "View, search and
analyze systemd journal entries." (`systemd-journal.c:13-14`).

Accepted parameters are declared centrally:

- `help`, `info`, `after`, `before`, `anchor`, `last`, `query`, `facets`,
  `histogram`, `direction`, `if_modified_since`, `data_only`, `__logs_sources`,
  `slice`, `delta`, `tail`, and `sampling`
  (`logs_query_status.h:8-24`, `logs_query_status.h:705-728`).

Defaults:

- Direction defaults to backward/newest-first
  (`systemd-journal-function.h:13`, `systemd-journal.c:288`).
- `last` defaults to 200 rows (`systemd-journal.c:42`,
  `logs_query_status.h:781-782`).
- Sampling defaults to 1,000,000 entries (`systemd-journal.c:43`,
  `logs_query_status.h:96`).
- Slice mode defaults to enabled when `sd_journal_restart_fields()` support is
  available, otherwise disabled (`systemd-journal.c:51-55`,
  `systemd-journal.c:273-288`).
- The default histogram field is `PRIORITY` (`systemd-journal.c:300`).
- When neither `after` nor `before` is supplied, the code uses the last one
  hour. If the normalized window collapses to one second, it again uses one
  hour (`logs_query_status.h:27`, `logs_query_status.h:762-779`).

Evidence note:

- `facets/README.md:117-123` says the default time range is 15 minutes. The
  code sets one hour. The SDK target is the code behavior unless a later user
  decision changes it.

## SDK Netdata Function Boundary

Rust and Go expose the Netdata-specific boundary under their journal SDK
packages. This API is the replacement surface for Netdata's generic
`systemd-journal.plugin` logs function. The CLI wrappers exist to validate the
SDK boundary against the plugin's offline test contract; production consumers
should call the SDK package APIs directly.

Current Rust entrypoints:

- `NetdataJournalFunction::systemd_journal()`
- `NetdataJournalFunction::systemd_journal_plugin_compatible()`
- `NetdataJournalFunction::run_directory_request_json()`
- `NetdataJournalFunction::run_directory_request_bytes()`
- `NetdataJournalFunction::run_directory_request_json_with_options()`
- `NetdataJournalFunction::run_directory_request_bytes_with_options()`

Current Go entrypoints:

- `SystemdJournalNetdataFunction()`
- `SystemdJournalPluginCompatibleNetdataFunction()`
- `NetdataJournalFunction.RunDirectoryRequestJSONWithOptions()`
- `NetdataJournalFunction.RunDirectoryRequestBytesWithOptions()`

The internal test command is named `netdata_function_wrapper`, with the same
external shape as the Netdata plugin:

```bash
netdata_function_wrapper --test systemd-journal --dir <journal-dir> --timeout <seconds> < <request.json>
```

The request JSON is read from stdin in test mode. The wrapper and comparison
harness must not pass request payload filenames to compared binaries, because
test binaries may run with elevated privileges.

The comparison harness treats `ND_JOURNAL_FILE` directory roots as test-mode
diagnostics and compares only the journal filename. Netdata's hardened plugin
test path may expose selected files through transient `/proc/self/fd/<n>/...`
paths, while the SDK wrapper reports the caller-supplied directory path.

The wrapper also provides SDK-validation diagnostics:
`--progress-jsonl`, `--cancel-immediately`, and `--cancel-after-progress`.
These switches are not part of Netdata's plugin test contract. They exist so
this repository can validate the consumer-callable `journal::netdata`
progress and cancellation callbacks through the CLI adapter without mixing
progress events into normal JSON comparison stdout.

The Netdata boundary is not part of the core journal file-format layer. It owns
Netdata request parsing, default facets, default display fields, default
histogram, field presentation transforms, row options, Netdata-shaped JSON,
run-control hooks, and caller-owned state hooks. The core reader remains
responsible for journal traversal and object access.

Progress and cancellation are SDK API behavior, not wrapper behavior:

- callers pass `NetdataFunctionRunOptions`;
- `timeout` sets the request deadline;
- `progress_callback` receives selected-file progress, cumulative Explorer
  counters, skipped/matched file counts, and elapsed time;
- progress is reported after source and time-window preselection, so
  `current_file`/`total_files` match the files the query can actually scan;
- file-end progress is emitted even for small or fast files;
- `cancellation_callback` is checked before each selected file and at the
  Explorer row cadence during active scans;
- cancellation returns Netdata's compact `499` function error envelope;
- no-change returns Netdata's compact `304` function error envelope;
- timeout returns a partial table response with warning status/message.

The Netdata-specific profile currently implements the `systemd-journal.plugin`
field presentation needed by the comparison harness:

- `PRIORITY` numeric values render as syslog priority names.
- `SYSLOG_FACILITY` numeric values render as syslog facility names.
- row options derive Netdata severity from `PRIORITY`.
- `ND_JOURNAL_PROCESS` is synthesized from `CONTAINER_NAME`,
  `SYSLOG_IDENTIFIER`, or `_COMM` plus `_PID` when present; `_EXE` and
  `SYSLOG_PID` are not fallbacks in this plugin-compatible boundary.
- `ND_JOURNAL_FILE` is injected from the file path for returned rows.

The default `systemd_journal()` constructor keeps UID/GID journal values as raw
IDs and does not resolve host user or group names. The
`systemd_journal_plugin_compatible()` constructor is the explicit opt-in profile
for comparison with Netdata's installed plugin; it may resolve UID/GID display
names through the host platform when the caller chooses that compatibility mode.
Rust uses the platform user/group lookup APIs on Unix. Go preserves the
no-CGO contract and resolves display names through direct passwd/group file
lookup when available. Resolved and unresolved UID/GID display strings are
cached per query so repeated values do not repeatedly call host lookup APIs.

The standalone SDK comparison wrapper accepts requests that contain
`__logs_sources` and filters explicit-directory candidate files for the
built-in source groups. It intentionally does not own Netdata's live journal
registry/provider inventory; registry-level source discovery remains a Netdata
integration concern above the SDK API.

The SDK Netdata API exposes caller-owned run state for the parts that Netdata's
plugin keeps in its journal-file registry:

- callers may provide per-file source type and source name metadata; the SDK
  uses that metadata for `__logs_sources` matching before falling back to
  plugin-compatible filename classification;
- callers may provide per-file message first/last timestamps, file modified
  time, and learned journal-vs-source-realtime drift; the SDK uses them for
  file selection, ordering, and per-file Explorer slack before falling back to
  journal headers and filesystem metadata;
- when `_SOURCE_REALTIME_TIMESTAMP` shows a larger commit-vs-source-realtime
  gap during traversal, the SDK reports the capped learned value back through
  the state hook so Netdata can persist it in its registry.

The core journal reader does not persist this state. Persistence belongs to
the Netdata integration layer that owns the registry.

The SDK Netdata API also implements Netdata-compatible sampling for analysis
requests when sampling is enabled and bounded query timing is available. Full
queries are analysis requests. Data-only requests without `delta` are exact row
paging/tail requests and therefore skip sampling. Data-only requests with
`delta` are analysis requests too: the returned rows remain exact, while
`facets_delta`, `histogram_delta`, and `items_delta` may use sampling and
estimation because a stale dashboard refresh can make the delta span a day,
a week, or another very large range. This intentionally differs from the
current C plugin, which disables sampling for every data-only request.
The SDK uses the actual histogram bucket count as the sampling slot count,
preserves returned-row candidates as full rows, reports skipped rows as
`[unsampled]`, reports stop-and-estimate ranges as `[estimated]`, and follows
the plugin's integer bucket distribution behavior without forcing leftover
estimated rows into the final bucket.
This sampling contract is validated across the Rust and Go Netdata API
surfaces. Historical Python/Node parity work is retired from product scope by
SOW-0116.

The SDK Netdata API always executes indexed slice semantics. The normalized
request echo keeps `slice:true` because `slice` is part of the plugin request
shape and the SDK replacement intentionally does not expose the plugin's slower
non-slice fallback path. Requests for `slice:false` are not part of the SDK
behavior contract: the C plugin's brute-force fallback has different facet
counting semantics, including same-field filter exclusion behavior, and should
not be reintroduced into Rust/Go SDK parity work.

The Rust explorer now has an explicit
`ExplorerQuery::exclude_facet_field_filters` switch:

- default `true` preserves the SDK explorer's original behavior, where a
  facet's own selected values are excluded while counting that facet;
- the Netdata wrapper sets it to `false` because `systemd-journal.plugin`
  counts facets with all filters applied.

The Rust explorer histogram path counts matched rows that do not contain the
histogram field under the `"-"` value. Both traversal and explicit index
strategy produce the same missing-value histogram semantics.

Filtered Netdata wrapper requests add zero-count facet values from an
unfiltered vocabulary pass. This approximates the plugin's vocabulary-padding
behavior while keeping data rows, nonzero facet counters, histogram totals, and
stable item counters comparable.

The comparison harness in `tests/netdata_function/` compares semantic function
output. General zero-count facet values are content and must match. The only
facet-value artifact ignored as non-content is Netdata's empty-string
unavailable-field value with id `CzGfAU2z3TC`, display name
`[unavailable field]`, and count `0`.

The comparator treats `items.evaluated` as a diagnostic scan-accounting counter,
not journal content. It must still report the value and any mismatch, but
content equality is decided by stable item counters (`matched`, `returned`,
`max_to_return`, `after`, `before`, `unsampled`, and `estimated`), columns,
rows, facets, and histogram buckets.

## GET And POST Differences

The query parser supports both GET-style function strings and POST JSON payloads.

- POST works with field names, disables hash IDs, and registers selected
  facets/filters by name (`logs_query_status.h:329-467`).
- GET works with hash IDs for facets and values, enables hash IDs, and registers
  selected facets/filters by ID (`logs_query_status.h:490-660`).
- The request struct documents this split with `fields_are_ids`
  (`logs_query_status.h:41`).

POST shape:

- `facets` must be an array of field-name strings. If supplied, default facets
  are reset and only listed facets are enabled
  (`logs_query_status.h:354-383`).
- `selections` must be an object of arrays. `__logs_sources` is treated as
  source selection. All other keys register selected facet values and increment
  `filters` (`logs_query_status.h:385-461`).

GET shape:

- `facets:<id1>,<id2>` resets default facets and enables the requested facet
  IDs (`logs_query_status.h:609-630`).
- Any unrecognized `key:value1,value2` token registers selected value IDs for
  that key and increments `filters` per value (`logs_query_status.h:631-654`).

## Source Selection

The source selection parameter is `__logs_sources`, reserved so it cannot
conflict with journal fields (`logs_query_status.h:19`).

For SDK Netdata function consumers, `__logs_sources` is the stable wire id.
The displayed selector name/help are metadata, not request protocol. Rust and
Go expose source-selector name/help fields on their Netdata function config so
domain-specific backends can display wording such as `Trap Jobs` while the
systemd-journal default remains `Journal Sources`.

Built-in source names are:

- `all`
- `all-local-logs`
- `all-local-system-logs`
- `all-local-user-logs`
- `all-uncategorized`
- `all-local-namespaces`
- `all-remote-systems`

Evidence: `systemd-internals.h:76-82` and `systemd-journal.c:20-37`.

Files are classified during registry insertion:

- paths under `/remote/` become remote sources;
- local paths are classified as namespace, system, user, or other based on the
  filename/path shape;
- every file belongs to `all`.

Evidence: `systemd-journal-files.c:357-425`.

`info=true` returns available source groups with counts, size, and time coverage
through `available_journal_file_sources_to_json_array()`
(`logs_query_status.h:663-696`, `systemd-journal-files.c:537-575`).

The SDK Netdata function replacement builds the same source selector for its
explicit directory input. It reports `__logs_sources` options for `all`,
`all-local-logs`, and `all-local-system-logs`, deriving file count, total size,
coverage, and last-entry timestamp from the selected journal files. This is
directory-local source metadata.

For query execution, the SDK Netdata function boundary filters
explicit-directory candidate files by the built-in source groups:

- `all`
- `all-local-logs`
- `all-local-system-logs`
- `all-local-user-logs`
- `all-uncategorized`
- `all-local-namespaces`
- `all-remote-systems`

The explicit-directory classification mirrors the plugin's filename shape:

- paths under `/remote/` are remote;
- local paths whose parent directory component has a namespace suffix are
  local namespaces;
- local basenames beginning with `system` are local system journals;
- local basenames beginning with `user` are local user journals;
- other local files are uncategorized.

Exact source names are supported for remote filenames with the plugin's
`remote-` prefix and local namespace names with the plugin's `namespace-`
prefix. Full live registry/provider source discovery is still outside the
standalone SDK wrapper; consumers that maintain a richer registry should pass
explicit directories or add that registry layer above this API.

## Timeframe And Anchor Semantics

Input `after` and `before` are seconds; normalized query bounds are converted to
microseconds. `before_ut` is inclusive for the whole final second:

- `after_ut = after_s * 1_000_000`
- `before_ut = before_s * 1_000_000 + 999_999`

Evidence: `logs_query_status.h:762-779`.

When both `after` and `before` are missing or zero, the plugin uses a default
one-hour window ending at `now`. When either endpoint is present, the plugin
passes the pair through `rrdr_relative_window_to_absolute()`: absolute values
larger than three years in seconds stay absolute, while smaller positive and
negative values are interpreted as relative seconds. A missing `after` with a
supplied `before` uses the Netdata helper's 600-second relative default.
Evidence: `libnetdata.c:364-422` and `buffer.h:12`.

If `after > before`, values are swapped. If equal, `after` is shifted back by
the default query duration (`logs_query_status.h:769-777`).

Anchor behavior:

- `anchor` is a microsecond timestamp.
- If `tail=true` with an anchor, the query is forced backward, `anchor.start_ut`
  is cleared, and `anchor.stop_ut` is set to the supplied anchor
  (`logs_query_status.h:787-799`).
- If the anchor is outside the selected timeframe, it is ignored and direction
  resets to backward (`logs_query_status.h:801-814`).
- The facets engine stores the anchor start, stop, and direction
  (`logs_query_status.h:816`, `facets.c:1790-1801`).

The plugin compensates for journal commit timestamp versus source realtime
timestamp:

- A per-file `max_journal_vs_realtime_delta_ut` starts at five seconds and is
  capped at two minutes (`systemd-internals.h:86-87`,
  `systemd-journal-files.c:760-769`).
- When `_SOURCE_REALTIME_TIMESTAMP` is present and older than the journal
  timestamp, the row timestamp is changed to the source timestamp and the
  per-file max delta is updated atomically (`systemd-journal-execute.h:48-77`).
- Query start/stop bounds are expanded by the learned delta in the scan
  direction (`systemd-journal-execute.h:114-118`,
  `systemd-journal-execute.h:231-235`, `logs_query_status.h:154-167`).
- File selection uses a maximum two-minute delta to avoid skipping files whose
  source realtime timestamps may fall into the query (`systemd-journal-execute.h:486-503`).

Duplicate visible timestamps are made unique inside one query:

- backward scans decrement a duplicate timestamp (`systemd-journal-execute.h:173-179`);
- forward scans increment a duplicate timestamp (`systemd-journal-execute.h:282-288`).

## Query-Wide Anchor Contract (SDK Netdata Boundary)

SOW-0124 (2026-06-25) records the SDK Netdata function paging contract that
matches the Netdata UI one-anchor assumption
(`netdata/cloud-frontend @ b0f9c41cfc36`):

- `anchor` is a microsecond timestamp scalar across all selected journal files,
  not a per-file offset. The UI stores one scalar `anchorAfter` /
  `anchorBefore` for the whole merged table and sends one scalar `anchor` on
  every load-more and tail poll. Consumers must treat it as an ordered scalar;
  they must not infer a per-file cursor from it.
- The current wire shape exposes the anchor through `pagination.column =
  "timestamp"`. In the SDK this value is the Explorer row realtime, before the
  final same-file duplicate display adjustment: journal commit realtime unless
  an older `_SOURCE_REALTIME_TIMESTAMP` is present and selected as the effective
  row time. There is no separate hidden internal cursor or opaque page token in
  this contract.
- Forward paging is strict: rows must satisfy `realtime_usec > anchor` to be
  eligible for the next page.
- Non-tail backward paging is exclusive for all row queries, including
  `data_only = true` and `data_only = false`. The SDK converts a non-tail
  backward realtime anchor into an exclusive upper bound
  (`anchor - 1` microsecond) before Explorer range filtering, then clears
  the Explorer anchor slot. This prevents page 2 from re-fetching the
  boundary group that page 1 already returned.
- Tail paging is exclusive on the next microsecond (`anchor + 1`).
- When a page boundary lands inside an equal scalar-timestamp group across
  files, the SDK retains the full boundary group from the merged per-file
  batches even though that may return more than the requested `last`. Returning
  more rows in that case is preferred over making the scalar anchor skip rows
  that share the boundary value, because the current wire contract cannot
  represent a compound cursor.
- The SDK sorts combined per-file rows by pre-deduplication
  `row.realtime_usec` / `Row.RealtimeUsec` in the requested direction, with
  deterministic tie-breakers by file path and cursor. The combined retention
  uses the pre-deduplication timestamp at the `limit - 1` index as the
  boundary. Backward pages retain every row whose timestamp is greater than or
  equal to the boundary. Forward pages retain every row whose timestamp is less
  than or equal to the boundary. Any same-file duplicate timestamp adjustment
  runs only after that boundary retention, so the cross-file boundary group
  stays intact.
- Duplicate scalar timestamps across different journal files are preserved as
  equal in the response. Cross-file equal timestamps are the anchor collisions
  the scalar query-wide anchor must represent. Same-file duplicate timestamps
  still receive the existing direction-specific increment/decrement display
  adjustment as a small compatibility tweak inside one file only.
- `items.after` / `items.before` semantics continue to indicate whether more
  rows are available; a page that returns more than `last` rows because of
  boundary-group retention must still report the correct remaining count
  rather than a false "no more rows" signal.
- The implementation keeps per-file batched retrieval and a global merge.
  It does not switch to row-by-row k-way multi-file traversal. The user
  measured row-by-row k-way multi-file traversal as significantly slower
  than per-file batched query plus merge for many large sources, and the
  per-file batched shape remains the SDK performance contract.
- The implementation does not introduce a new request key or response
  cursor token. The existing scalar `anchor` request shape and the existing
  response columns remain the wire contract.

The plugin's same-file duplicate display adjustment
(`systemd-journal-execute.h:173-179`,
`systemd-journal-execute.h:282-288`) is still preserved as a small cosmetic
display tweak when the boundary group is fully retained. The change is only
that the SDK no longer mutates row timestamps before range/anchor filtering,
no longer mutates duplicate timestamps across files, and no longer relies on
per-file exclusive anchor semantics for non-tail backward queries.

### Ordered application journals

Go `WithOrderedJournalPaging()` and Rust `with_ordered_journal_paging()`
select an alternative to the default and observed-time modes. The caller
guarantees strictly increasing journal realtime in each selected file and
effective timestamps equal to journal realtime. Caller state can override
the header's first timestamp with Go `MsgFirstRealtimeUsec` or Rust
`msg_first_realtime_usec`. Supply a lower bound on the actual first entry
or leave the field unset. The SDK does no validation scan. Separate files
can overlap and have equal timestamps.

Only forward `data_only` requests without `delta` or `tail` change. The
default loop can miss rows by stopping on the next file's start even
though the files sort by end time. Ordered paging retains that sort and
checks the remaining files individually. Once the page fills, the row at
the effective limit supplies the inclusive upper bound for the next file.
This bound is inside the request window and can only move earlier. Skip a
file whose known start is strictly later. Otherwise scan through the bound
with zero slack using Explorer's commit-time check before full-text search.
In every file, including the first, stop as soon as the per-file result
retains the requested limit. A match excluded by the anchor does not count.
Strict order rules out a later tie in that file. Keep checking other files
against the merged edge. Preserve the request's lower bound, exclusive
anchor, cross-file ties, timestamp display and pagination column. File
counts and scan statistics reflect the files and rows actually examined.

## File Selection And Traversal Order

The plugin queries one journal file at a time. It never opens a multi-file
libsystemd directory reader for a query.

Selection:

- A file is eligible when the source selection matches and its known time range
  overlaps the query timeframe after delta expansion
  (`systemd-journal-execute.h:486-503`).
- The scanner accepts both `.journal` and `.journal~` files. It follows
  symlinked directories and symlinked regular journal files during recursive
  scans (`systemd-journal-files.c:610-641`, `systemd-journal-files.c:643-705`).
  The SDK replacement mirrors this with bounded recursive traversal and
  canonical directory and file de-duplication to avoid symlink cycles and
  duplicate journal-file reads.
- Files without known message timestamps are included so scanning can update
  metadata (`systemd-journal-execute.h:490-493`).
- `if_modified_since` returns HTTP 304 before scanning if no matched file has
  `msg_last_ut` newer than the supplied timestamp
  (`systemd-journal-execute.h:523-545`).

Order:

- Backward queries sort files by newest message timestamp, then file mtime, then
  first message timestamp (`systemd-journal-execute.h:547-553`,
  `systemd-journal-files.c:799-831`).
- Forward queries use the reverse comparator (`systemd-journal-files.c:829-831`).

Per-file metadata:

- Header scans read first/last realtime timestamps and seqnums when available
  (`systemd-journal-files.c:189-321`).
- If the first sequence metadata is unavailable, the scanner tries to recover
  seqnum and timestamp from archived journal filenames
  (`systemd-journal-files.c:259-290`).
- `messages_in_file` is computed only when first and last writer IDs match
  (`systemd-journal-files.c:304-315`).
- Boot-id display annotations keep the earliest realtime timestamp seen for
  each `_BOOT_ID` across all scanned files. The registry conflict callback
  replaces an existing boot timestamp only when the new timestamp is smaller
  (`systemd-journal-files.c:141-143`, `systemd-journal-files.c:857-872`).

## Native Slice Filtering

Slice mode is the current plugin's index-assisted filter path.

The `nsd_journal_*` and `NSD_JOURNAL_*` symbols are Netdata provider wrappers
over libsystemd-like journal operations. The SDK equivalent is direct journal
FIELD/DATA chain and match-index traversal, not a dependency on those wrappers.

When slice is enabled and the build has field restart support:

- The plugin enumerates journal fields (`NSD_JOURNAL_FOREACH_FIELD`).
- In `data_only` mode, it considers only keys with selected filters.
- In full analysis mode, it considers keys that are enabled facets.
- For each interesting key, it enumerates unique values with
  `nsd_journal_query_unique()` and `nsd_journal_enumerate_available_unique()`.
- Every available value is recorded as a possible facet value.
- Only selected values become native journal matches.
- The first selected value for a later key is preceded by
  `nsd_journal_add_conjunction()`, making fields an AND.
- Later selected values for the same key are preceded by
  `nsd_journal_add_disjunction()`, making values an OR.
- If setup fails, matches are flushed and the full query path is used.

Evidence: `systemd-journal-execute.h:355-431`.

If slice mode finds no selected values:

- `matches_filters` is true when there are no filters;
- otherwise the file is treated as not matched.

Evidence: `systemd-journal-execute.h:461-478`.

There is no separate negative field-filter syntax in the systemd-journal plugin
selection parser. Negative matching exists for FTS through `SIMPLE_PATTERN`
results (`facets.c:1963-1978`).

## Row Processing

For each row selected by the journal cursor:

1. The plugin injects `ND_JOURNAL_FILE=<filename>`.
2. It iterates every DATA payload returned by `NSD_JOURNAL_FOREACH_DATA`.
3. It splits the payload on the first `=`.
4. It applies `_SOURCE_REALTIME_TIMESTAMP` timestamp adjustment.
5. It adds the field/value to facets, truncating values to
   `FACET_MAX_VALUE_LENGTH` (`8192`) bytes.

Evidence: `systemd-journal-execute.h:29-88`,
`systemd-internals.h:144-168`, `systemd-journal-function.h:9`.

The current implementation therefore has three known performance costs that
SOW-0082 must avoid when the caller does not need the affected values:

- compressed DATA is expanded by the reader before the facets engine can decide
  whether the value is needed;
- all fields are traversed even after requested facet/filter data has been
  satisfied;
- reusable journal DATA objects are parsed and matched repeatedly across rows.

## FTS Semantics

`query` is compiled as a substring `SIMPLE_PATTERN` split by `|`
(`facets.c:1779-1784`).

Netdata `SIMPLE_PATTERN` supports exact, prefix, suffix, and substring modes;
the facets query uses substring mode and case-insensitive matching
(`simple_pattern.h:9-12`, `simple_pattern.h:29`,
`simple_pattern.c:47-68`, `simple_pattern.c:194-214`,
`facets.c:1783`).

The query parser uses `|` as the only separator for this call. Whitespace is
therefore part of the pattern, not trimming syntax. A leading `!` immediately
after a separator marks that term negative. Backslash escapes the next byte
while parsing separators, and a trailing backslash contributes no pattern byte.
With substring mode, `*` splits a term into ordered substring parts, so
`foo*bar` matches values containing `foo` before `bar`. Terms are evaluated in
query order; the first matching term determines whether that field value is a
positive or negative FTS match (`simple_pattern.c:76-168`,
`simple_pattern.c:285-299`).

The systemd plugin creates facets with `FACETS_OPTION_ALL_KEYS_FTS`, so all keys
are searchable unless a later implementation changes that option
(`systemd-journal.c:279-286`).

During row processing:

- each eligible field value is copied to a buffer only when FTS or non-view
  transforms require it (`facets.c:427-431`, `facets.c:1944-1967`);
- a positive match increments the row's positive FTS counter;
- a negative match increments the row's negative FTS counter.

A row is rejected if an FTS query exists and either no positive field matched or
any negative field matched (`facets.c:2277-2288`).

## Facet And Filter Counting Semantics

The facets engine stores selected values per key. Newly inserted values inherit
the key's default selected state unless explicitly selected otherwise
(`facets.c:467-514`, `facets.c:600-608`).

Registering a selected filter value makes the key non-default-selected and
stores that selected value (`facets.c:1858-1878`).

At row finish:

- every configured facet/filter key missing from the row receives the special
  unset value `-` (`facets.c:2296-2307`);
- `total_keys` is the number of keys with value indexes;
- `selected_keys` is the number of those keys whose current row value is
  selected;
- facet counters are updated when all keys except possibly the counted key are
  selected;
- the row is retained and histogram is updated only when all keys are selected.

Evidence: `facets.c:2273-2349`.

Implication:

- Facet counters are not simple counts over the already-filtered rows. They
  implement the standard faceted-search rule: for each facet key, count values
  under all other active filters while letting that key vary.

Current limits:

- up to 200 keys may be value-tracked as facets;
- up to 500 keys are tracked in one row;
- key and value hash tables start with 15 entries and resize as needed.

Evidence: `facets.c:4-9`, `facets.c:240-256`, `facets.c:397-416`,
`facets.c:618-628`.

## Top-N Row Retention

The engine keeps only up to `last` rows in memory for returned data:

- the first retained row creates the list;
- later rows are inserted by timestamp order;
- if the list is full, backward scans replace the oldest row and forward scans
  replace the newest row when the candidate belongs in the requested page;
- rows outside the requested anchor side are skipped.

Evidence: `facets.c:2101-2237`.

Rows are returned as arrays:

- timestamp in microseconds;
- row options object containing severity;
- one value per non-hidden registered key.

Evidence: `facets.c:2749-2806`.

Dynamic and transformed fields:

- `ND_JOURNAL_PROCESS` is a dynamic visible column derived from
  `CONTAINER_NAME`, `SYSLOG_IDENTIFIER`, `_COMM`, and `_PID`
  (`systemd-journal.c:170-175`, `systemd-journal-annotations.c:491-528`).
- Severity is derived from `PRIORITY` (`systemd-journal.c:166`,
  `systemd-journal-annotations.c:255-281`).
- Several fields have view-only transformations, such as `PRIORITY`,
  `SYSLOG_FACILITY`, `ERRNO`, `_BOOT_ID`, UID/GID fields, and
  `_SOURCE_REALTIME_TIMESTAMP` (`systemd-journal.c:182-257`).

## Histogram Semantics

The histogram field is configured by name for POST or default behavior and by ID
for GET behavior (`logs_query_status.h:830-837`, `facets.c:876-880`).

Histogram setup:

- swaps `after` and `before` if needed;
- enables the histogram;
- records the query timeframe;
- chooses a slot width from a fixed list of durations targeting roughly 150
  columns;
- aligns the histogram start and end to slot boundaries;
- caps slots at 1001.

Evidence: `facets.c:811-873`.

During row finish, the histogram updates only when:

- histogram is enabled;
- the histogram key has been found and value tracking is enabled;
- the row has a current value for the histogram key;
- the row timestamp is within the histogram timeframe;
- all facet/filter keys are selected.

Evidence: `facets.c:903-919`, `facets.c:2313-2344`.

Output:

- `available_histograms` lists all value-tracked, non-hidden keys;
- for explicit request facets, the list order follows the requested facet list,
  while each item's `order` metadata follows Netdata's sorted field order;
- `histogram` is emitted for full analysis;
- `histogram_delta` is emitted only for data-only plus delta mode;
- data is emitted as stacked-bar chart-compatible rows, one per histogram slot,
  with one dimension per observed value.
- histogram dimensions that occur in at least one bucket use numeric zero in
  buckets where that value is absent. Dimensions known only from the facet
  vocabulary use JSON `null` in every bucket where the value was not observed.
- histogram chart metadata must preserve the libnetdata facets chart shape:
  `chart.summary`, `chart.totals`, `chart.result`, `chart.db`, `chart.view`,
  and `chart.agents` are part of the UI-facing contract. In particular,
  `chart.view.dimensions.names` and the sibling `ids`, `colors`, `units`, and
  `sts` members must exist as arrays/objects even when the selected time window
  has no values for the histogram field. Missing these members is a Netdata
  function compatibility bug even if `chart.result.labels` and bucket counts
  are otherwise correct.

Evidence: `facets.c:2817-2868`, `facets.c:1209-1609`.

## Data-Only, Delta, Tail, And Stop-When-Full

`data_only=true` means "return rows fast" and skips normal `facets`,
`histogram`, `items`, `message`, `update_every`, and `help` output. It still
calls `facets_report()` so data rows and table scaffolding are returned
(`systemd-journal-execute.h:714-792`, `facets.c:2592-2600`,
`facets.c:2808-2884`).

Data-only without delta does not emit `facets`, `histogram`, or `items`. If a
histogram key was requested, `available_histograms` is still emitted so the UI
keeps its histogram selector metadata.

Data-only with delta emits `facets_delta`, `histogram_delta`, and `items_delta`
instead of the full-analysis names.

`delta=true` is forced off unless `data_only=true`
(`logs_query_status.h:752-753`).

`tail=true` is forced off unless both `data_only=true` and
`if_modified_since` are present (`logs_query_status.h:755-756`).

When data-only has no stop anchor, the per-file scanner can stop once enough
rows have been retained and scanning has passed the retained page by the learned
timestamp delta. This is checked every 128 processed rows
(`systemd-journal-execute.h:10-11`, `systemd-journal-execute.h:182-190`,
`systemd-journal-execute.h:291-299`).

`last_modified` is emitted for full queries and for tail queries
(`systemd-journal-execute.h:785-786`).

## Sampling And Estimation

At the SDK Netdata boundary, sampling is disabled when:

- `sampling` is zero;
- data-only mode is on and `delta` is off;
- no files matched;
- timeframe information is invalid.

`slice:false` is not a sampling disablement condition in the SDK because the
SDK Netdata boundary always executes indexed slice semantics. This intentionally
differs from the current C plugin, where `sampling_query_init()` also disables
sampling when slice mode is off and when any data-only request is active.

Evidence: `systemd-journal-sampling.h:9-73`; SOW-0112 records the SDK product
decision for data-only delta sampling and always-indexed slice semantics.

The relevant current constants are:

- `ND_SD_JOURNAL_SAMPLING_SLOTS`: `1000`;
- `ND_SD_JOURNAL_SAMPLING_RECALIBRATE`: `10000` rows;
- `ND_SD_JOURNAL_DEFAULT_TIMEOUT`: `60` seconds;
- `ND_SD_JOURNAL_PROGRESS_EVERY_UT`: `250 ms`;
- `FUNCTION_PROGRESS_EVERY_ROWS`: `8192` rows.

Evidence: `systemd-journal-function.h:6-11`,
`systemd-journal-execute.h:8-11`.

When enabled:

- histogram slots are used as sampling time slots, clamped to at least 2 and at
  most `ND_SD_JOURNAL_SAMPLING_SLOTS` (`1000`);
- global sampling starts after half the requested sampling budget;
- per-file and per-time-slot thresholds each start at one quarter of the budget,
  divided by matched files or slots respectively;
- thresholds are never below `last`.

Evidence: `systemd-journal-function.h:6`,
`systemd-journal-sampling.h:36-72`.

Sampling decisions:

- rows that may enter the retained Top-N page are always fully processed;
- otherwise rows are fully sampled until global, per-file, and per-slot minimums
  are reached;
- after that, the scanner samples one row every recalibrated `every` interval;
- skipped rows call `facets_row_finished_unsampled()`;
- if unsampled rows exceed sampled rows and at least one percent of the file's
  estimated query progress has elapsed, the file scan stops and remaining rows
  are estimated. This is the over-budget sampling path.

Per-file recalibration estimates remaining rows, divides them by
`(sampling / 2) / files_matched`, and clamps the interval to at least one row.
The recalibration cadence is `ND_SD_JOURNAL_SAMPLING_RECALIBRATE` (`10000`)
rows (`systemd-journal-function.h:7`,
`systemd-journal-sampling.h:313-333`).

Evidence: `systemd-journal-sampling.h:342-405`,
`systemd-internals.h:16`.

Estimation:

- remaining rows are estimated by seqnum when writer IDs and seqnums are usable;
- otherwise they are estimated by time progress;
- remaining estimated rows are distributed into histogram slots by overlap
  duration.

Evidence: `systemd-journal-sampling.h:208-310`,
`systemd-journal-sampling.h:408-424`, `facets.c:931-982`.

Output includes query and per-file sampling counters, and user-facing messages
when data is partial, unsampled, or estimated
(`systemd-journal-execute.h:639-647`, `systemd-journal-execute.h:740-768`,
`systemd-journal-execute.h:801-809`).

## Progress, Timeout, Cancellation, And Partial Results

Progress:

- row and byte counters are updated every 8192 processed rows and at file end
  (`systemd-journal-execute.h:8-10`, `systemd-journal-execute.h:192-210`,
  `systemd-journal-execute.h:301-319`);
- plugin progress is emitted to stdout every 250 ms of accumulated per-file
  query time (`systemd-journal-function.h:11`,
  `systemd-journal-execute.h:607-613`).
- The Rust and Go SDK Netdata function APIs expose progress as
  a caller-provided callback instead of writing to stdout. The callback receives
  the current
  query-file index, total query-selected files after source and time-window
  preselection, matched/skipped file counts, cumulative explorer stats, and
  elapsed time. The API emits file-end progress for small or fast files too, so
  consumers are not dependent on long-running scans to observe completion. The
  CLI wrapper remains a thin adapter over this API.

Timeout/cancellation:

- `check_stop()` returns cancelled when the shared cancelled flag is set;
- it returns timed out when monotonic time exceeds `stop_monotonic_ut`;
- the per-file loop checks this at the row progress cadence.
- `stop_monotonic_ut` is supplied by the Netdata function framework; the plugin
  registers `ND_SD_JOURNAL_DEFAULT_TIMEOUT` (`60` seconds) as its default
  function timeout, so timeout budget ownership is Netdata integration policy,
  not a journal file-format rule.
- The Rust and Go SDK Netdata function APIs expose timeout and
  cancellation as caller-provided run options. Cancellation is a
  callback/token-equivalent
  predicate checked before starting each query-selected file and at the
  Explorer row cadence during active scans. The SDK also re-checks the
  cancellation predicate after file-end progress callbacks so a final selected
  file can still return the compact cancellation envelope if the progress
  callback requested cancellation. Timeout uses the same run-control path and
  returns partial results with the stop reason recorded in the response
  status/message.

Evidence: `systemd-main.c:78-91`, `systemd-journal-function.h:10`,
`systemd-journal.c:263-291`, `systemd-journal-execute.h:91-104`,
`systemd-journal-execute.h:192-200`, `systemd-journal-execute.h:301-309`.

Before starting a later file, the query refuses work if the current time plus
three times the slowest prior file duration would exceed the stop time. This
marks the response partial (`systemd-journal-execute.h:572-579`).

Status mapping:

- cancellation returns HTTP 499;
- failed open/seek returns HTTP 500;
- no modification returns HTTP 304;
- timed out and no-file-matched can still return partial/empty JSON status 200
  depending on the final status handling.

Evidence: `systemd-journal-execute.h:651-712`.

The installed plugin's offline test path returns compact function error
envelopes for terminal error states instead of table responses. For example,
tail/no-change returns:

```json
{"status":304,"errorMessage":"No new data since the previous call."}
```

The Rust SDK Netdata boundary mirrors this for cancellation and no-change
responses. Timeout remains a partial table response so callers can consume the
partial data and diagnostics.

## Output Model

All successful query responses include:

- `status: 200`;
- `partial`;
- `type: "table"`;
- table configuration with pagination;
- `columns`;
- `data`;
- `_stats`;
- `_journal_files`;
- `_fstat_caching`;
- `expires`.

Evidence: `systemd-journal-execute.h:714-792`,
`systemd-journal-execute.h:794-812`, `facets.c:2578-2597`,
`facets.c:2674-2974`.

SDK column-catalog policy:

- The SDK builds the table column catalog from FIELD indexes of every selected
  journal file, independently of the visible timeframe slice and independently
  of returned rows.
- This intentionally avoids `systemd-journal.plugin`'s implementation artifact
  of discovering columns while traversing row DATA. It makes the UI field list
  stable while users page through rows in the same selected file set.
- The SDK may therefore expose columns that the plugin would not discover in a
  narrow traversal. Returned rows still contain values only for fields present
  in those rows.
- Row-traversal column discovery is not a production feature. The Rust
  `ExplorerQuery::debug_collect_column_fields_by_row_traversal` marker exists
  only to diagnose explorer discrepancies and is rejected by production
  explorer entrypoints. Any comparison that passes only with that marker enabled
  has found an SDK explorer bug, not a valid compatibility mode.
- The synthetic `timestamp` column remains visible, unique, and typed as a
  timestamp, but its filter is `none`. It is not an accepted parameter or a
  facet key, so it must not advertise a range filter. Time selection and paging
  remain available through `has_history`, the `after`/`before` parameters, and
  timestamp anchor pagination.
- An application reading one SDK Log chain can opt into observed-time paging.
  This uses source time for the inclusive window and histogram, keeps displayed
  ties and advertises the unique journal realtime as its numeric page cursor.
  For `after` and `before`, values of 1,000,000,000,000 or greater are Unix
  microseconds. Smaller values follow the seconds rules above. The returned
  cursor is always a journal microsecond value and is consumed verbatim.
  With one absolute microsecond endpoint, a missing or zero `before` ends at the
  last microsecond of the current second. A missing or zero `after` starts the
  inclusive 600-second window ending at the supplied `before`.
  A completed observed-time delta counts every match in its cursor range,
  including matches beyond the retained page in either direction and in tail mode.
  The periodic per-file early stop applies only to the compatibility mode for deltas.
  See `docs/Explorer-And-Netdata-Queries.md` for the producer contract and scan cost.

Full analysis adds:

- `message`;
- `update_every`;
- `help`;
- `accepted_params`;
- `facets`;
- `available_histograms`;
- `histogram`;
- `items`;
- `default_sort_column`;
- `default_charts`.

Evidence: `systemd-journal-execute.h:719-783`, `facets.c:2597-2672`,
`facets.c:2808-2884`.

Data-only plus delta emits `facets_delta`, `histogram_delta`, and `items_delta`
instead of the full analysis names (`facets.c:2604-2616`,
`facets.c:2846-2855`, `facets.c:2873-2884`).

Strict comparison treats data-only all-null column-catalog differences as
non-content only when those columns have no returned-row value on either side.
This preserves the Explorer production rule that column catalogs come from
FIELD indexes while still rejecting any missing non-null returned field.

The Rust and Go SDK Netdata function APIs validate and echo
`data_only`, `delta`, `tail`, `sampling`, and `if_modified_since` using the same
high-level rules:

- `delta` is effective only when `data_only=true`;
- `tail` is effective only when both `data_only=true` and
  `if_modified_since` is non-zero;
- data-only delta responses use `facets_delta`, `histogram_delta`, and
  `items_delta`, and may sample or estimate those delta analysis outputs while
  keeping returned rows exact;
- full responses and tail responses include `last_modified`, derived from the
  latest journal realtime among matched rows.

## Generic Explorer Semantics

These behaviors are generic and should be part of the SDK optimized explorer API:

- select candidate files by source and timeframe;
- use native journal indexes for filter slicing where possible;
- implement OR within selected values of one key and AND across selected keys;
- keep facet-counter semantics where each facet counts values under all other
  active filters;
- support a histogram for one selected field over the full query timeframe;
- return Top-N rows with anchor and direction;
- support data-only paging and optional delta output;
- support FTS as an opt-in path that necessarily expands searchable values;
- avoid expanding compressed or unrelated DATA unless needed by filters, facets,
  histogram, FTS, or returned-row display;
- enumerate field names through FIELD hash tables for column catalogs instead
  of discovering fields by row traversal;
- avoid repeated work for reusable DATA objects.

## Netdata-Specific Policy

These behaviors are Netdata UI/plugin policy and should be configurable or
kept outside the core SDK unless explicitly accepted later:

- exact response JSON shape and RRDF table/chart envelope;
- field lists included/excluded from default facets
  (`systemd-journal.c:59-154`);
- `ND_JOURNAL_FILE` and `ND_JOURNAL_PROCESS` synthetic fields
  (`systemd-journal-execute.h:6`, `systemd-journal.c:16`,
  `systemd-journal.c:170-175`);
- severity mapping and display transformations
  (`systemd-journal.c:166-257`, `systemd-journal-annotations.c:255-318`);
- source group names and source-class taxonomy;
- progress messages over the pluginsd stdout protocol;
- fstat-cache reporting and `_journal_files` diagnostic output;
- API hash-ID behavior for GET requests.

## Requirements For SOW-0082

The Rust optimized explorer API must:

1. Provide a low-level engine that can scan only requested facet/histogram/FTS
   fields while preserving row-level pointer guarantees from the reader.
2. Avoid decompressing compressed DATA unless the DATA is needed for one of:
   native filter validation fallback, facet counting, histogram dimension,
   FTS, or returned-row display.
3. Stop row field traversal once all required non-FTS fields have been found
   for the current row.
4. Cache per-DATA parsing and per-DATA facet/histogram/FTS classification so
   reused DATA objects are not reprocessed repeatedly.
5. Keep the existing faceted-search counting semantics, especially
   "count this facet while all other selected filters apply".
6. Keep Top-N row semantics, including anchor side filtering, direction, and
   timestamp uniqueness.
7. Keep source realtime timestamp adjustment semantics or explicitly expose a
   configurable replacement.
8. Keep slice/native filtering semantics and preserve the fallback when native
   match setup fails.
9. Expose enough metrics to compare against the current plugin: rows evaluated,
   rows matched, returned rows, bytes touched, decompressions, DATA cache hits,
   skipped compressed DATA, elapsed time, and partial/sampling counters.

## Open Risks For SOW-0082

- The current plugin uses libsystemd unique-value enumeration for slice setup.
  The SDK must implement the equivalent using journal FIELD/DATA chains without
  row scans.
- The current plugin's facet engine stores selected values by hash ID for GET.
  A generic SDK API should probably use explicit field/value bytes and expose
  stable IDs as an adapter layer, but this needs careful compatibility tests.
- Multi-value fields are noted as a TODO for `_UDEV_DEVLINK` in the plugin
  (`systemd-journal.c:3-7`). The SDK must decide whether to preserve current
  overwrite-like behavior or support multiple values per row for explorer
  semantics.
- The one-hour default timeframe differs from the existing Netdata facets
  README. Integration should not rely on that README statement without a
  product decision.
