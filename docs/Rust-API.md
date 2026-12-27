# Rust API

Every example on this page is compiled and executed by repository CI against
synthetic fixtures, except blocks marked illustrative-only.

The normal Rust dependency is the public SDK package:

<!-- illustrative-only: crates.io dependency declaration -->
```toml
[dependencies]
journal = { package = "systemd-journal-sdk", version = "0.12.1" }
```

Upgrading from Rust `0.12.0`: `0.12.1` changes no public API. In the Netdata
function layer:

- Reading the rows of a page opens each journal file once instead of once per
  row, and decompresses each `.journal.zst` file once.
- A selected row that rotation, retention or damage made unavailable keeps its
  place, timestamp and file path, without journal fields. The response sets
  `partial` to `true` and names the file and cursor in `_journal_files.errors`.
  With observed-time paging, the `timestamp` of such a row is its journal time,
  because its source time is one of the missing fields.
  `0.12.0` left such rows out of the page.

Upgrading from Rust `0.11.x`: `0.12.0` adds and removes no public types, enum
variants or struct fields, so code that builds against `0.11.x` still builds.
It changes behavior:

- Writers reserve disk space before they change a file. On a full disk an
  append, creation or append-open returns the I/O error of the operating system
  (`JournalError::Io`, which `Log` wraps as `WriterError::Journal`) instead of
  ending the process with SIGBUS, and the same writer works again once there is
  space. Copy-on-write file systems and failing disks can still fault; Rust does
  not catch that. See [[Writer-APIs|Writer APIs]], Full Disks.
- An active file occupies its whole size on disk instead of being sparse; a
  newly created file takes at least 8 MiB. On Linux, archiving a file that the
  same writer created returns its unused end.
- `LogLifecycleEvent::Archived` is no longer limited to root retention. If the
  first attempt to create the next file fails during rotation, `Log` reports
  `Archived` for the outgoing file, and a successful retry reports `Created`,
  both with `LogLifecycleReason::Rotation`, in place of `Rotated`. Observers
  that track files must handle `Archived` in every retention mode.

Upgrading from Rust `0.10.x`: `0.11.0` makes the following source-breaking
changes. None of the affected types is `#[non_exhaustive]`, so exhaustive enum
matches and struct literals must handle them:

- `JournalError` gains `CyclicObjectChain` (a detected cycle in a traversed
  hash, FIELD DATA or ENTRY-array chain), `TimestampOutOfRange` (returned before
  mutation for entry timestamps systemd would refuse) and `JournalFileFull`
  (the file writer returns it before mutating the file when an entry could
  take the file past the `2^32 - 8 MiB` append ceiling; writers keep an 8 MiB
  growth step below 4 GiB). When the active file already has entries, `Log`
  retries such an entry once in a new file, so an entry too large for any file
  returns `JournalFileFull` after `Log` has already rotated; on an empty active
  file it returns the error without rotating.
- `IndexError` gains `FileReplaced`, returned when the journal file is replaced
  while it is being indexed.
- The writer `Config` gains the public field `fresh_realtime_seed_usec`;
  `Config::new` leaves it `None`.
- `DirectoryReader::list_boots` returns `Result<Vec<BootInfo>>` (the SDK
  `Result` alias) and `SdJournal::list_boots` returns
  `std::result::Result<Vec<BootInfo>, Error>` with the facade `Error`, instead
  of `Vec<BootInfo>`.
- `JournalCursor` gains private fields, so code outside `journal-core` can no
  longer build it with a struct literal; use `JournalCursor::new()`.
- `FileIndex::new` takes a new second argument,
  `source: Option<FileIdentity>`, the identity of the file the index was built
  from, and `Registry::update_time_range` takes
  `source: Option<&FileIdentity>` after `file`. `None` skips the replaced-file
  checks that use it.

`0.11.0` also changes behavior:

- `JournalFile::open_for_append` refuses, before any mutation, targets that
  systemd's writer refuses: archived and sealed files, unknown header layouts,
  and files whose tail timestamps or size systemd would not continue. `Log`
  sets such an active file aside and continues the sequence in a new file, as
  systemd does. With root retention it archives the file instead, and it
  reports an error without touching a file whose header every open refuses,
  or a compact file larger than 4 GiB. `open_for_archive` still opens other
  refused append targets to close or archive.
- Ordinary readers recover the intact entry prefix by default when an
  interrupted append leaves the tail unavailable; see
  [[Reader-APIs|Reader APIs]].
- The `journal-engine` persisted index cache is generation 6 (generation 3 in
  `0.10.0`). Older entries miss, so valid files rebuild once on demand after
  upgrade. Encountered required native-chain or posting failures now fail
  indexing; existing value-tolerance policies remain. A cache hit is now used
  only while the identity (device, inode, creation time) the registry recorded
  for that path matches the one the index was built from; otherwise the index
  is rebuilt. The check uses the registry's recorded identity, not a fresh look
  at the path, and is skipped when the platform reports neither inode nor
  creation time. Consumer namespaces are unchanged. Known limit: after a file is
  moved into a watched tree from outside, the registry does not see the
  replacement, and the old file's cached index can be served until a rescan or
  cache eviction.
- The minimum dependency versions rise to `ruzstd` `0.9.1`, `zstd` `0.13.4` and
  `serde_json` `1.0.157`, which fix RustSec advisories. Projects that pin older
  versions must raise their pins.

Upgrading from Rust `0.9.x`: `0.10.0` adds the public `Config.root_retention`
field and the `LogLifecycleEvent::Archived` and `WriterError::RootRetention`
variants. None of these types is `#[non_exhaustive]`, so exhaustive `Config`
struct literals and enum matches without a wildcard arm must handle the
additions. `Config::new` keeps root retention disabled.

Upgrading from Rust `0.8.x`: `0.9.0` adds the `SdkError::Cancelled` and
`JournalError::WriterPoisoned` variants. Neither enum is `#[non_exhaustive]`,
so code that matches every variant without a wildcard arm must handle the new
variants.

Use the lower-level packages only when the public package does not expose the
type you need. For example, structured directory writes currently use
`StructuredField` from `systemd-journal-sdk-log-writer`:

<!-- illustrative-only: crates.io dependency declaration -->
```toml
[dependencies]
journal = { package = "systemd-journal-sdk", version = "0.12.1" }
journal_log_writer = { package = "systemd-journal-sdk-log-writer", version = "0.12.1" }
```

Callers that intentionally want local-host identity can also depend on
`systemd-journal-sdk-host` and import its `journal_host` lib. Core writers never
import or call that helper automatically; callers pass helper-returned values to
the writer explicitly.

<!-- illustrative-only: crates.io dependency declaration -->
```toml
[dependencies]
journal_host = { package = "systemd-journal-sdk-host", version = "0.12.1" }
```

## Read One File

Use `FileReader` when the caller owns ordering and reads one journal file.

Recovery diagnostics in this example are available since `0.11.0`.

<!-- verify-example: lang=rust id=rust-read-one-file -->
```rust
use journal::FileReader;

let mut reader = FileReader::open("/var/log/journal/example/system.journal")?;
reader.add_match(b"PRIORITY=6");
reader.seek_head();

while reader.next()? {
    let entry = reader.get_entry()?;
    if let Some(message) = entry.get_str("MESSAGE") {
        println!("{message}");
    }
}
let status = reader.recovery_status();
if status.incomplete() {
    println!("Observed tail loss at offset {}: recovered {}/{} entries",
        status.first_lost_offset, status.recovered_entries, status.declared_entries);
}
# Ok::<(), Box<dyn std::error::Error>>(())
```

`get_entry()` materializes maps and owned payloads. It is convenient, but it is
not the lowest-cost scan path.

Since `0.11.0`, ordinary readers return an intact prefix and normal EOF
after observed tail loss.
`RecoveryStatus` describes that observation; it is not an integrity certificate.
File readers, directory readers and `SdJournal` expose `recovery_statuses()` for
per-file diagnostics. See [[Reader-APIs|Reader APIs]] for error and
strict-validation boundaries.

Filtered movement returns the nearest match in the requested direction,
including after reversing at EOF. A selected ENTRY load error preserves the
last successful position, including directory and facade iteration. This does
not promise to follow external reconstruction of damaged entries.
Explicit filtered realtime seeks validate the posting slots they
visit; see [[Reader-APIs|Reader APIs]] for the verification boundary.

## Scan Payloads With Minimal Work

Use `visit_entry_payloads()` when the consumer can work with `FIELD=value`
bytes directly.

<!-- verify-example: lang=rust id=rust-visit-entry-payloads -->
```rust
use journal::FileReader;

let mut reader = FileReader::open("/var/log/journal/example/system.journal")?;
reader.seek_head();

while reader.next()? {
    reader.visit_entry_payloads(|payload| {
        if payload.starts_with(b"MESSAGE=") {
            let value = &payload[b"MESSAGE=".len()..];
            println!("{}", String::from_utf8_lossy(value));
        }
        Ok(())
    })?;
}
# Ok::<(), Box<dyn std::error::Error>>(())
```

Uncompressed payloads are borrowed from mmap-backed journal data. Compressed
payloads are decompressed into row-owned storage. The payload is valid only
inside the callback for this visitor shape.

## Enumerate Current-Row DATA With Row Lifetime

Use `entry_data_restart()` and `enumerate_entry_payload()` when a facade-like
caller needs current-row payloads that stay valid until the row changes.

<!-- verify-example: lang=rust id=rust-entry-data-enumeration -->
```rust
use journal::FileReader;

let mut reader = FileReader::open("/var/log/journal/example/system.journal")?;
reader.seek_head();

if reader.next()? {
    reader.entry_data_restart()?;
    while let Some(payload) = reader.enumerate_entry_payload()? {
        println!("{}", String::from_utf8_lossy(payload));
    }
}
# Ok::<(), Box<dyn std::error::Error>>(())
```

Do not keep the returned slice after advancing, seeking, restarting DATA
enumeration, remapping, or closing the reader. Copy if longer ownership is
required.

## Read A Directory

Use `DirectoryReader` for stock-like ordering across active and archived files.

<!-- verify-example: lang=rust id=rust-read-directory -->
```rust
use journal::DirectoryReader;

let mut reader = DirectoryReader::open("/var/log/journal")?;
reader.seek_tail();

while reader.previous()? {
    let realtime = reader.get_realtime_usec()?;
    let entry = reader.get_entry()?;
    println!("{realtime} {:?}", entry.get_str("MESSAGE"));
}
# Ok::<(), Box<dyn std::error::Error>>(())
```

Directory reading merges journal files in journal order. It is the right API
for `journalctl --directory` style behavior.

## Render Entries As Export Or JSON

`EntryEncoder` renders entries as `journalctl -o export`, `-o json` and
`-o json-pretty` do in systemd v262, including `--output-fields` and `--all`:
export byte for byte, JSON with the same values and sorted keys. It appends to a caller buffer, so one buffer serves many entries.

<!-- verify-example: lang=rust id=rust-entry-encoder -->
```rust
use journal::{EntryEncoder, EntryOutputOptions, FileReader};
use std::io::Write;

let mut reader = FileReader::open("/var/log/journal/example/system.journal")?;
let mut encoder = EntryEncoder::new(EntryOutputOptions {
    fields: Some(vec!["MESSAGE".to_string()]),
    ..Default::default()
});
let mut out = Vec::new();
while reader.next()? {
    let entry = reader.get_entry()?;
    out.clear();
    encoder.append_json(&mut out, &entry);
    std::io::stdout().write_all(&out)?;
}
# Ok::<(), Box<dyn std::error::Error>>(())
```

The metadata fields (`__CURSOR`, timestamps, `__SEQNUM`, `__SEQNUM_ID`,
`_BOOT_ID`) are always printed. JSON keys are sorted; systemd's order is hash
order. `is_printable_text` is systemd's text-versus-binary rule used by these
formats. `export_entry_bytes` and `json_entry` keep their older, lossless
contract.

## List Boots

`list_boots` lists every boot as `journalctl --list-boots` does, from the
`_BOOT_ID` indexes, without changing matches or the read position. A journal
with no `_BOOT_ID` DATA lists no boots. Pass
`BootListOptions { header_fallback: true }` to `list_boots_with_options` to
list the boot IDs from entry headers instead; a directory does so only when no
file has `_BOOT_ID` DATA.

<!-- verify-example: lang=rust id=rust-list-boots -->
```rust
use journal::DirectoryReader;

let reader = DirectoryReader::open("/var/log/journal")?;
for boot in reader.list_boots()? {
    println!("{} {} {} {}", boot.index, boot.boot_id, boot.first_entry, boot.last_entry);
}
# Ok::<(), Box<dyn std::error::Error>>(())
```

`FileReader::list_boots`, `DirectoryReader::list_boots` and
`SdJournalListBoots` return an error when an open file cannot be read. Opening
a directory skips files that cannot be opened, so those are not reported here.

## Use Snapshot Bounds For Query Workloads

The default reader is live. Use snapshot bounds when a query may ignore entries
appended after it starts.

<!-- verify-example: lang=rust id=rust-snapshot-bounds -->
```rust
use journal::{FileReader, ReaderOptions};

let options = ReaderOptions::snapshot();
let mut reader = FileReader::open_with_options("/var/log/journal/example/system.journal", options)?;
reader.seek_head();
# Ok::<(), Box<dyn std::error::Error>>(())
```

Snapshot bounds avoid live-file refresh work during long scans.

## Query Unique Values Through Indexes

Unique values for one field should use the FIELD object's DATA chain, not a row
scan.

<!-- verify-example: lang=rust id=rust-unique-values -->
```rust
use journal::FileReader;

let mut reader = FileReader::open("/var/log/journal/example/system.journal")?;
reader.visit_unique_values("SYSLOG_IDENTIFIER", |value| {
    println!("{}", String::from_utf8_lossy(value));
    Ok(())
})?;
# Ok::<(), Box<dyn std::error::Error>>(())
```

Use `query_unique()` only when the caller needs an owned vector of all values.
For facade-style stateful enumeration, `FileReader` exposes
`query_unique_state()`, `restart_unique_state()`, `clear_unique_state()`, and
`enumerate_unique_payload(field_name)`. `DirectoryReader` exposes the same
state controls and `enumerate_unique_payload()` for multi-file de-duplicated
payloads. These methods keep the same indexed FIELD/DATA-chain contract, so
query setup and each enumeration step can fail independently if the journal
contains damaged chains or undecompressible DATA. Discard incomplete aggregates
after a failure; see [[Reader-APIs|Reader APIs]] for native-index and compressed
input behavior. Directory-level unique enumeration
builds an exact 8-entry per-open-reader LRU cache from per-file FIELD/DATA
chains and reuses it for repeated queries or restarts while the already-open
file set's header signatures stay unchanged. The entry count is bounded, but
each cache entry keeps the full exact unique set for one field.

## Explorer Query

Explorer is the API for filters, facets, histogram, FTS, and selected returned
rows.

<!-- verify-example: lang=rust id=rust-explorer-query -->
```rust
use journal::{ExplorerQuery, FileReader};

let mut reader = FileReader::open("/var/log/journal/example/system.journal")?;
let query = ExplorerQuery::default()
    .with_filter("PRIORITY", ["3", "4"])
    .with_facet("SYSLOG_IDENTIFIER")
    .with_histogram("PRIORITY");

let result = reader.explore(&query)?;
println!("matched rows: {}", result.stats.rows_matched);
# Ok::<(), Box<dyn std::error::Error>>(())
```

Default Explorer behavior:

- `ExplorerStrategy::Traversal`;
- `ExplorerFieldMode::FirstValue`;
- source realtime enabled;
- indexed filters;
- all-field expansion only for returned rows.

Do not enable `debug_collect_column_fields_by_row_traversal` in production.

## Compare Explorer Strategies

Use `ExplorerStrategy::Compare` to validate a query shape before using the
index strategy.

<!-- verify-example: lang=rust id=rust-explorer-compare -->
```rust
use journal::{ExplorerFieldMode, ExplorerQuery, ExplorerStrategy, FileReader};

let mut reader = FileReader::open("/var/log/journal/example/system.journal")?;
let query = ExplorerQuery {
    facets: vec![b"PRIORITY".to_vec()],
    field_mode: ExplorerFieldMode::AllValues,
    use_source_realtime: false,
    limit: 0,
    ..ExplorerQuery::default()
};

let result = reader.explore_with_strategy(&query, ExplorerStrategy::Compare)?;
if let Some(comparison) = result.comparison {
    println!("traversal: {:?}", comparison.traversal_duration);
    println!("index: {:?}", comparison.index_duration);
}
# Ok::<(), Box<dyn std::error::Error>>(())
```

The index strategy is exact only for its supported subset. It is not a
universal faster mode.

## Write A Directory With Rotation And Retention

Use `Log` for production ingestion directories.

<!-- verify-example: lang=rust id=rust-write-directory -->
```rust
use journal::{Config, EntryTimestamps, Log, Origin, RetentionPolicy, RotationPolicy, Source};
use std::path::Path;
use std::time::Duration;

let origin = Origin {
    machine_id: Some("00112233445566778899aabbccddeeff".parse()?),
    namespace: None,
    source: Source::System,
};

let config = Config::new(
    origin,
    RotationPolicy::default()
        .with_number_of_entries(100_000)
        .with_duration_of_journal_file(Duration::from_secs(3600)),
    RetentionPolicy::default()
        .with_number_of_journal_files(8)
        .with_duration_of_journal_files(Duration::from_secs(7 * 24 * 3600)),
)
.with_boot_id("ffeeddccbbaa99887766554433221100".parse()?)
.with_compact(true)
.with_live_publish_every_entries(64);

let mut log = Log::new(Path::new("/var/log/journal-sdk"), config)?;
let timestamps = EntryTimestamps::default()
    .with_entry_realtime_usec(1_700_000_000_000_000)
    .with_entry_monotonic_usec(1);
log.write_entry_with_timestamps(
    &[
        b"MESSAGE=plugin started".as_slice(),
        b"PRIORITY=6".as_slice(),
        b"SYSLOG_IDENTIFIER=example-plugin".as_slice(),
    ],
    timestamps,
)?;
log.sync()?;
log.close()?;
# Ok::<(), Box<dyn std::error::Error>>(())
```

`Log` stores files below `<directory>/<machine-id>/`. By default it uses
Netdata-compatible chain active names. Use
`Config::with_strict_systemd_naming(true)` only when the consumer needs
`<source>.journal` active naming.

By default, `Log` syncs each archived journal file on the caller path during
rotation, explicit close, and stale-active startup archive. Latency-sensitive
callers may set `Config::with_sync_on_archive(false)` to skip that archive-file
sync. With the opt-out, the caller owns archived-file durability before relying
on side indexes or allowing retention to delete archived files.

`Log` keeps `__REALTIME_TIMESTAMP` strictly increasing: a realtime that is not
above the previous one becomes previous `+ 1` microsecond. Without a seed, a
fresh chain starts that floor at the current wall-clock time, so past event
times are clamped forward. Event-time writers that append past, increasing
timestamps set `Config::with_fresh_realtime_seed_usec(0)`, or any floor
strictly below their first event time, to keep them verbatim. An existing chain
tail wins over the seed: its realtime comes from the newest chain file with
entries. If that value is outside systemd's realtime range, the seed applies
instead (wall-clock time when unset); older files are not consulted. Seeds at
or above `2^55 - 1` are rejected: systemd accepts only realtime values below
`2^55`, and the first entry may be placed at the seed plus one microsecond, so
callers keep their
timestamps in that range. Use lazy open when the active filename must carry the first event
time; eager open names the file before any event exists.

Rust `0.8.2` adds `Log::close_without_retention()` for closing before a
retention-policy change. It follows `close()`'s archive and sync path while
skipping retention. Both methods consume the writer; construct a new writer
with the new policy to reopen. An unopened lazy writer stays unopened, and an
empty strict-named active file is discarded. Normal `close()` continues to
apply its policy when archiving a file, except when discarding that empty file.
The caller owns subsequent retention enforcement.

The optional `journal_host` helper can load local-host identity for callers that
then pass those values into `Origin` and entry timestamps explicitly. On Linux,
containerized callers can set `LoadOptions::with_host_filesystem_prefix("/host")`
when they intentionally want host machine identity instead of container-local
identity. Missing host files fall back to container-local files; present invalid
host files return an error so collectors do not silently switch identity.

## Dedicated Root Retention

Rust `0.10.0` adds this feature. It adds the public `Config.root_retention` field,
`LogLifecycleEvent::Archived` variant and `WriterError::RootRetention` variant.
Callers using exhaustive struct literals or enum matches must handle these
additions when upgrading; `Config::new` keeps root retention disabled.

Use `Config::with_root_retention(true)` when one caller owns a dedicated root
and source across machine identity changes. This has the same retention contract
as the Go API. It requires strict systemd naming, explicit machine/boot identity,
and no namespace or artifact sizer. Default `Log` behavior remains machine-local,
with committed-byte accounting and archive-head-age retention.

The caller MUST serialize access, exclude other writers and directory changes,
and verify recovered active files' provenance and indexes before opening the
log. `inspect_root_retention(root, &source)` supplies header-only inventory
before open; `log.inspect_root_retention()` also validates the live file's
filesystem and journal identities. Header checks also reject inconsistent
object counts and cached offset/count pairs. Missing or replaced files are errors,
and
inspection remains available after writer poisoning. Neither API verifies
payloads/indexes or protects against concurrent external modification. See
[[Writer-APIs|Writer APIs]] for the shared ownership and accounting contract.

Root rotation, close and drop check live-file ownership before mutation. Archive
and lazy successor destinations must be unoccupied. Creation or rotation
preflight errors leave the writer healthy for retry after restoring the expected
paths. Failed close/drop preflight preserves both the held file and the named
replacement. Checks occur at lifecycle boundaries, not on every append.

<!-- verify-example: lang=rust id=rust-root-retention -->
```rust
use journal::{Config, EntryTimestamps, Log, Origin, RetentionPolicy, RotationPolicy, Source};
use std::path::Path;
use std::time::{Duration, SystemTime};

let day = Duration::from_secs(24 * 3600);
let config = Config::new(
    Origin {
        machine_id: Some("00112233445566778899aabbccddeeff".parse()?),
        namespace: None,
        source: Source::Unknown("example-history".into()),
    },
    RotationPolicy::default().with_duration_of_journal_file(day),
    RetentionPolicy::default()
        .with_duration_of_journal_files(30 * day)
        .with_size_of_journal_files(1024 * 1024 * 1024),
)
.with_boot_id("ffeeddccbbaa99887766554433221100".parse()?)
.with_strict_systemd_naming(true)
.with_root_retention(true);

let mut log = Log::new(Path::new("/var/log/journal-sdk"), config)?;
log.write_entry_with_timestamps(
    &[b"MESSAGE=saved"],
    EntryTimestamps::default().with_entry_monotonic_usec(1),
)?;
// Install the replacement before maintenance; invalid policies change nothing.
log.set_root_retention_policy(
    RetentionPolicy::default()
        .with_duration_of_journal_files(30 * day)
        .with_size_of_journal_files(2 * 1024 * 1024 * 1024),
)?;
let result = log.maintain_root_retention(SystemTime::now())?;
let inventory = log.inspect_root_retention()?;
println!("{} bytes, {} files, {:?}", inventory.bytes, inventory.files.len(), result.last_successful_at);
log.close()?;
# Ok::<(), Box<dyn std::error::Error>>(())
```

`set_root_retention_policy()` installs a validated value without enforcing
limits. `root_retention_policy()` returns a copy. Explicit rotation limits stay
in effect; derived allocation geometry is recalculated. Maintenance archives a
live file only for idle age expiry or changed allocation geometry, discards an
empty file when needed, and leaves its successor lazy. `Archived` lifecycle
events describe finalization without a successor; ordinary rotations retain
their existing `Rotated` event. Successful finalization emits `Archived` before
any deletion, including retired files and close; empty-file disposal is not an
archive event. Since `0.12.0`, a failed first attempt to create
the next file during rotation emits `Archived` before retention in both modes.
A successful retry emits `Created`. Both events carry
`LogLifecycleReason::Rotation`. See [[Writer-APIs|Writer APIs]], Full Disks.

Even eager construction may return
without an active file when startup maintenance finalizes a recovered file. New
root files use the current configuration, including compact layout, rather than
inheriting the recovered file's layout.

Root maintenance runs on startup (including lazy archived-only histories),
active-file creation, rotation, `close()` of a nonempty active file, and explicit
calls. Closing an unopened or empty Log does not sweep history.
`close_without_retention()` finalizes without pruning. New SDK files allocate
at least 8 MiB; existing files are counted at their actual length and smaller allowances
are accepted. Once finalized, a file loses live protection, so a small allowance
or policy shrink can delete even the newest file in the same pass. There is no
newest-file grace period. The SDK does not schedule maintenance.
`maintain_root_retention(now)` and `enforce_retention()` report failures;
automatic safe inventory/unlink/directory-sync failures are recorded without
failing a healthy append. Failure to open or validate a retired file before
mutation also leaves the current writer healthy. Uncertain archive mutation
still poisons the writer and stops pruning. `last_root_retention_result()` exposes the latest attempt,
last successful time, deletion count, typed shared error and a post-attempt
inventory only when `inventory_valid` is true. Read this retained result after
an explicit maintenance error as well; an invalid inventory is unknown, not
zero storage. `is_poisoned()` separately reports writer health.

Root mode rejects artifact sizing in `new_with_hooks`. Attaching an artifact
sizer through the infallible `with_artifact_sizer` builder makes subsequent
mutating operations fail configuration validation; close/drop preserve the
files instead of applying that invalid combination.

## Write Structured Fields

Use structured fields when the producer already has field names and values
split.

<!-- verify-example: lang=rust id=rust-write-structured-fields -->
```rust
use journal::{Config, EntryTimestamps, Log, Origin, RetentionPolicy, RotationPolicy, Source};
use journal_log_writer::StructuredField;
use std::path::Path;

let origin = Origin {
    machine_id: Some("00112233445566778899aabbccddeeff".parse()?),
    namespace: None,
    source: Source::System,
};

let config = Config::new(
    origin,
    RotationPolicy::default(),
    RetentionPolicy::default(),
)
.with_boot_id("ffeeddccbbaa99887766554433221100".parse()?);

let mut log = Log::new(Path::new("/var/log/journal-sdk"), config)?;
let fields = [
    StructuredField::new(b"MESSAGE", b"binary-safe structured entry"),
    StructuredField::new(b"PRIORITY", b"6"),
    StructuredField::new(b"BINARY_PAYLOAD", b"\x00\x01\x02\xff"),
];
let timestamps = EntryTimestamps::default()
    .with_entry_realtime_usec(1_700_000_000_000_001)
    .with_entry_monotonic_usec(2);
log.write_fields_with_timestamps(&fields, timestamps)?;
# Ok::<(), Box<dyn std::error::Error>>(())
```

This avoids constructing `KEY=value` bytes only to split them again.

## Field-Name Policy

<!-- verify-example: lang=rust id=rust-field-name-policy mode=build -->
```rust
use journal::{Config, FieldNamePolicy, Origin, RetentionPolicy, RotationPolicy, Source};

let origin = Origin {
    machine_id: Some("00112233445566778899aabbccddeeff".parse()?),
    namespace: None,
    source: Source::System,
};
let config = Config::new(
    origin,
    RotationPolicy::default(),
    RetentionPolicy::default(),
)
.with_boot_id("ffeeddccbbaa99887766554433221100".parse()?)
.with_field_name_policy(FieldNamePolicy::Journald);
# Ok::<(), Box<dyn std::error::Error>>(())
```

Use:

- `FieldNamePolicy::Journald` for trusted journald-like producers;
- `FieldNamePolicy::Raw` only for file-format-level tools and tests.
- `FieldNamePolicy::JournalApp` for untrusted application-facing rules.

`Raw` files are journal files, but stock systemd tooling is not guaranteed to
accept invalid systemd field names.

## Netdata Function Boundary

Use `journal::netdata` when the consumer needs Netdata-shaped function output.

<!-- verify-example: lang=rust id=rust-netdata-function -->
```rust
use journal::netdata::{
    NetdataFunctionConfig, NetdataFunctionRunOptions, NetdataJournalFunction,
    SystemdJournalProfile,
};
use serde_json::json;
use std::path::Path;

let function = NetdataJournalFunction::systemd_journal();
let request = json!({
    "after": 0,
    "before": 0,
    "last": 200,
    "facets": ["PRIORITY", "SYSLOG_IDENTIFIER"],
    "histogram": "PRIORITY"
});

let response = function.run_directory_request_json_with_options(
    Path::new("/var/log/journal"),
    &request,
    NetdataFunctionRunOptions::from_timeout_seconds(30),
)?;
println!("{}", serde_json::to_string(&response)?);
# Ok::<(), Box<dyn std::error::Error>>(())
```

Customize `NetdataFunctionConfig::source_selector_name` and
`source_selector_help` when the same function shape serves a domain-specific
journal backend. The wire id remains `__logs_sources`; only the label and help
shown by Netdata change.

<!-- verify-example: lang=rust id=rust-netdata-source-selector mode=build prelude=netdata-config-imports -->
```rust
let mut config = NetdataFunctionConfig::systemd_journal();
config.source_selector_name = "Trap Jobs".to_string();
config.source_selector_help = "Select the trap job to query".to_string();
let function = NetdataJournalFunction::new(config, SystemdJournalProfile);
```

This layer is Netdata-specific. Generic log explorers should use Explorer
directly unless they need the Netdata request and response shape.

## Verify A File

<!-- verify-example: lang=rust id=rust-verify-file -->
```rust
use journal::verify_file;

verify_file("/var/log/journal/example/system.journal")?;
# Ok::<(), Box<dyn std::error::Error>>(())
```

`parse_verification_key()` validates a key with the same grammar as systemd
v262.

Use `verify_file_with_key()` for sealed files when a verification key is
available. Verification is for integrity checks, not normal query serving.
File-path verification uses the same bounded reader access architecture as
normal file reads, so it avoids whole-file resident buffers while still walking
the object graph and sealed HMAC ranges.
