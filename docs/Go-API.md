# Go API

Every example on this page is compiled and executed by repository CI against
synthetic fixtures, except blocks marked illustrative-only.

Install the Go submodule:

<!-- illustrative-only: registry install command -->
```sh
go get github.com/netdata/systemd-journal-sdk/go@v0.12.1
```

Upgrading from Go `v0.12.0`: `v0.12.1` changes no public API. In the Netdata
function layer:

- Reading the rows of a page opens each journal file once instead of once per
  row, without loading its entry array.
- A selected row that rotation, retention or damage made unavailable keeps its
  place, timestamp and file path, without journal fields. The response sets
  `partial` to `true` and names the file and cursor in `_journal_files.errors`.
  With observed-time paging, the `timestamp` of such a row is its journal time,
  because its source time is one of the missing fields.
  In `v0.12.0` such a row could show the fields of another entry, also in an
  intact file whose clock was set back.

Upgrading from Go `v0.11.x`: `v0.12.0` only adds to the API
(`RootRetentionFileError`), so code that builds against `v0.11.x` still builds.
It changes behavior:

- Writers reserve disk space before they change a file. On a full disk an
  append, creation or append-open returns the error of the operating system
  (`errors.Is(err, syscall.ENOSPC)` on Unix) instead of ending the process with
  SIGBUS, and the same writer works again once there is space. A memory fault
  that a reservation cannot prevent, on copy-on-write file systems or a failing
  disk, becomes an error that wraps `ErrWriterFailed`. See
  [[Writer-APIs|Writer APIs]], Full Disks.
- An active file occupies its whole size on disk instead of being sparse; a
  newly created file takes at least 8 MiB. On Linux, archiving a file that the
  same writer created returns its unused end.
- `LogLifecycleArchived` is no longer limited to root retention. If the first
  attempt to create the next file fails during rotation, `Log` reports
  `LogLifecycleArchived` for the outgoing file, and a successful retry reports
  `LogLifecycleCreated`, both with `LogLifecycleReasonRotation`, in place of
  `LogLifecycleRotated`. Observers that track files must handle it in every
  retention mode.
- `VerifyIndex` returns a `*VerificationError` only for damaged content.
  Operating system errors and `ErrUnsupportedJournal` come back as they are, so
  do not treat every error as damage. It also needs far less memory.
- A root inventory that fails because of one file returns a
  `*RootRetentionFileError` naming it.

Upgrading from Go `v0.10.x`: `v0.11.0` changes the `AddConjunction` and
`AddDisjunction` methods of `Reader`, `DirectoryReader` and the facade handle
returned by the `SdJournalOpen*` functions to return `error`; the standalone
`SdJournalAddConjunction` and `SdJournalAddDisjunction` functions already did.
Calls written as statements still compile; interfaces that list these methods
and method values used as `func()` must change. `LogConfig` gains
`FreshRealtimeSeedUsec`, so unkeyed `LogConfig` literals must add it, and
`Options` gains an unexported field, so unkeyed `Options` literals no longer
compile outside the package and must name their fields. New sentinel errors
`ErrTimestampOutOfRange` and `ErrJournalFileFull` are returned by the file
writer before it mutates the file. When the active file already has entries,
`Log` retries an entry that does not fit once in a new file, so an entry too
large for any file returns `ErrJournalFileFull` after `Log` has already
rotated; on an empty active file it returns the error without rotating.
Behavior changes match Rust: ordinary readers recover the intact entry prefix of
an interrupted append by default, detected object chain cycles return errors,
and `NewLog` sets aside an active file systemd would not continue and starts a
new one. With root retention it archives the file instead, and it reports an
error without touching a file whose header every open refuses, or a compact file
larger than 4 GiB. The module now requires `github.com/klauspost/compress`
`v1.20.2`, which fixes a panic on crafted zstd frames.

Import the journal package:

<!-- illustrative-only: import fragment shown alone -->
```go
import "github.com/netdata/systemd-journal-sdk/go/journal"
```

Callers that intentionally want local-host identity can also import the
optional helper package `github.com/netdata/systemd-journal-sdk/go/journalhost`
and pass its returned values to the writer explicitly. Core writers never
import or call that helper automatically. On Linux, containerized callers can
set `journalhost.LoadOptions.HostFilesystemPrefix` to a mount such as `/host`
when they intentionally want host machine identity instead of container-local
identity. Missing host files fall back to container-local files; present invalid
host files return an error so collectors do not silently switch identity.
`Provider.Diagnostics().MachineIDSource` reports the selected Linux path, for
example `linux:/etc/machine-id` or `linux:/host/etc/machine-id`, so callers can
log which identity source was used.

The examples focus on SDK calls. Add ordinary Go standard-library imports such
as `bytes`, `encoding/json`, `fmt`, and `time` when a snippet uses them.

The Go SDK is pure Go and does not use CGO.

## Read One File

Use `OpenFile` for one journal file.

Recovery diagnostics in this example are available since `v0.11.0`.

<!-- verify-example: lang=go id=go-read-one-file -->
```go
r, err := journal.OpenFile("/var/log/journal/example/system.journal")
if err != nil {
    return err
}
defer r.Close()

r.AddMatch([]byte("PRIORITY=6"))
r.SeekHead()

for {
    ok, err := r.Step()
    if err != nil {
        return err
    }
    if !ok {
        break
    }
    entry, err := r.GetEntry()
    if err != nil {
        return err
    }
    if message, ok := entry.Fields["MESSAGE"]; ok {
        fmt.Println(string(message))
    }
}

if status := r.RecoveryStatus(); status.Incomplete() {
    fmt.Printf("Observed tail loss at offset %d: recovered %d/%d entries\n",
        status.FirstLostOffset, status.RecoveredEntries, status.DeclaredEntries)
}
```

`GetEntry()` materializes maps and owned payloads. It is convenient, but it is
not the lowest-cost scan path.

Since `v0.11.0`, ordinary readers return an intact prefix and normal EOF
after observed tail loss.
`RecoveryStatus` describes that observation; it is not an integrity certificate.
Directory readers expose `RecoveryStatuses`, and facade callers use
`SdJournalRecoveryStatuses`. See [[Reader-APIs|Reader APIs]] for error and
strict-validation boundaries.

Since `v0.11.0`, `Step` and facade iteration apply exact matches
through DATA indexes and posting arrays. Repeated values for one field are OR
alternatives; different fields are combined with AND. `Next` and `Previous` are
raw movement helpers; use `Step` and `StepBack` for filtered SDK iteration.
Filtered reverse movement returns the nearest preceding match, including after
forward EOF. A selected ENTRY load error preserves the last successful position;
it does not promise to follow external reconstruction of damaged entries. See
[[Reader-APIs|Reader APIs]] for explicit realtime-seek validation boundaries.

`AddDisjunction` and `AddConjunction` now return errors on file and directory
readers and facade handle methods. Check these results as well as iteration
errors. Interfaces declaring these methods must include the error result;
standalone `SdJournalAddDisjunction`/`SdJournalAddConjunction` functions already
returned errors. A pending builder with no valid
`FIELD=value` match returns `ErrMalformedFilter` when built. See
[[Reader-APIs|Reader APIs]] for posting damage and live-match refresh behavior.

`FlushMatches` clears the filter and rewinds to the head, matching Rust. To
continue from an existing location, save and explicitly restore that location
after clearing. Failed group/build operations retain the pending builder without
installing a partial filter; flush to discard the pending matches.

## Scan Payloads With Minimal Work

Use `VisitEntryPayloads` when the consumer can work with `FIELD=value` bytes.

<!-- verify-example: lang=go id=go-visit-payloads -->
```go
r, err := journal.OpenFile("/var/log/journal/example/system.journal")
if err != nil {
    return err
}
defer r.Close()

r.SeekHead()
for {
    ok, err := r.Step()
    if err != nil || !ok {
        return err
    }
    err = r.VisitEntryPayloads(func(payload []byte) error {
        if bytes.HasPrefix(payload, []byte("MESSAGE=")) {
            fmt.Println(string(payload[len("MESSAGE="):]))
        }
        return nil
    })
    if err != nil {
        return err
    }
}
```

This avoids entry map construction and lets the callback decide which payloads
to inspect. `VisitEntryPayloads` is callback-scoped in Go: the `[]byte` passed
to the callback is valid only until that callback returns. It does not provide
the row-level lifetime guarantee. Use `EnumerateEntryPayload` for row-level
borrowed payloads, or copy/use `CollectEntryPayloads` when data must be kept.

## Enumerate Current-Row DATA With Row Lifetime

Use `EntryDataRestart` plus `EnumerateEntryPayload` for facade-style
current-row enumeration. The snippet continues from an open reader `r`.

<!-- verify-example: lang=go id=go-entry-data-enumeration prelude=open-reader -->
```go
if ok, err := r.Step(); err != nil || !ok {
    return err
}
if err := r.EntryDataRestart(); err != nil {
    return err
}
for {
    payload, ok, err := r.EnumerateEntryPayload()
    if err != nil || !ok {
        return err
    }
    fmt.Println(string(payload))
}
```

Payloads may alias reader-owned mmap or row storage. They remain valid until
the reader advances, seeks, clears DATA state, refreshes/remaps, or closes.
Copy when longer ownership is required.

## Read A Directory

Use `OpenDirectory` for stock-like ordering across active and archived files.

<!-- verify-example: lang=go id=go-read-directory -->
```go
dr, err := journal.OpenDirectory("/var/log/journal")
if err != nil {
    return err
}
defer dr.Close()

dr.SeekTail()
for {
    ok, err := dr.StepBack()
    if err != nil || !ok {
        return err
    }
    entry, err := dr.GetEntry()
    if err != nil {
        return err
    }
    fmt.Println(string(entry.Fields["MESSAGE"]))
}
```

Directory reading discovers root journal files plus one machine-ID subdirectory
level and merges files in journal order.

## Render Entries As Export Or JSON

`EntryEncoder` renders entries as `journalctl -o export`, `-o json` and
`-o json-pretty` do in systemd v262, including `--output-fields` and `--all`:
export byte for byte, JSON with the same values and sorted keys. It appends to a caller buffer, so one buffer serves many entries.

<!-- verify-example: lang=go id=go-entry-encoder prelude=open-reader -->
```go
encoder := journal.NewEntryEncoder(journal.EntryOutputOptions{Fields: []string{"MESSAGE"}})
var out []byte
for {
    ok, err := r.Step()
    if err != nil {
        return err
    }
    if !ok {
        break
    }
    entry, err := r.GetEntry()
    if err != nil {
        return err
    }
    out = encoder.AppendJSON(out[:0], entry)
    os.Stdout.Write(out)
}
```

The metadata fields (`__CURSOR`, timestamps, `__SEQNUM`, `__SEQNUM_ID`,
`_BOOT_ID`) are always printed. JSON keys are sorted; systemd's order is hash
order. `IsPrintableText` is systemd's text-versus-binary rule used by these
formats. `ExportEntry` and `JSONEntry` keep their older, lossless contract.

## List Boots

`ListBoots` lists every boot as `journalctl --list-boots` does, from the
`_BOOT_ID` indexes, without changing matches or the read position. A journal
with no `_BOOT_ID` DATA lists no boots. Pass
`BootListOptions{HeaderFallback: true}` to `ListBootsWithOptions` to list the
boot IDs from entry headers instead; a directory does so only when no file has
`_BOOT_ID` DATA.

<!-- verify-example: lang=go id=go-list-boots -->
```go
dr, err := journal.OpenDirectory("/var/log/journal")
if err != nil {
    return err
}
defer dr.Close()

boots, err := dr.ListBoots()
if err != nil {
    return err
}
for _, boot := range boots {
    fmt.Println(boot.Index, boot.BootID, boot.FirstEntry, boot.LastEntry)
}
```

## Use Snapshot Bounds For Query Workloads

The default Go reader uses mmap-backed live bounds on supported Unix-family and
Windows targets. Use snapshot bounds when a query may ignore entries appended
after it starts.

<!-- verify-example: lang=go id=go-snapshot-bounds -->
```go
opts := journal.DefaultReaderOptions().
    WithBounds(journal.ReaderBoundsSnapshot)

r, err := journal.OpenFileWithOptions(
    "/var/log/journal/example/system.journal",
    opts,
)
if err != nil {
    return err
}
defer r.Close()
```

`ReaderAccessReadAt` is not a production reader mode. It is retained only for
tests, diagnostics, constrained-platform investigation, and controlled fallback
evidence. If `ReaderAccessAuto` selects read-at in production, treat that as a
deployment issue to investigate and benchmark before accepting.

## Query Unique Values Through Indexes

<!-- verify-example: lang=go id=go-unique-values -->
```go
r, err := journal.OpenFile("/var/log/journal/example/system.journal")
if err != nil {
    return err
}
defer r.Close()

err = r.VisitUnique("SYSLOG_IDENTIFIER", func(value []byte) error {
    fmt.Println(string(value))
    return nil
})
if err != nil {
    return err
}
```

Use `QueryUnique` only when the caller needs an owned slice of all values.
Query setup and each stateful enumeration step can fail on damaged chains or
compressed DATA. Handle both errors and discard incomplete aggregates; see
[[Reader-APIs|Reader APIs]] for the native-index and compressed-input contracts.
Directory-level unique enumeration builds an exact 8-entry per-open-reader LRU
cache from per-file FIELD/DATA chains and reuses it for repeated queries or
facade stateful restarts while the already-open file set's header signatures
stay unchanged. The entry count is bounded, but each cache entry keeps the full
exact unique set for one field.

## Explorer Query

Explorer is the API for filters, facets, histogram, FTS, and selected returned
rows.

<!-- verify-example: lang=go id=go-explorer-query -->
```go
r, err := journal.OpenFile("/var/log/journal/example/system.journal")
if err != nil {
    return err
}
defer r.Close()

query := journal.DefaultExplorerQuery().
    WithFilter([]byte("PRIORITY"), []byte("3"), []byte("4")).
    WithFacet([]byte("SYSLOG_IDENTIFIER")).
    WithHistogram([]byte("PRIORITY"))

result, err := r.Explore(query)
if err != nil {
    return err
}
fmt.Println(result.Stats.RowsMatched)
```

Default Explorer behavior:

- `ExplorerStrategyTraversal`;
- `ExplorerFieldModeFirstValue`;
- source realtime enabled;
- indexed filters;
- all-field expansion only for returned rows.

Do not set `DebugCollectColumnFieldsByRowTraversal` in production.

## Compare Explorer Strategies

The snippet continues from an open reader `r`.

<!-- verify-example: lang=go id=go-explorer-compare prelude=open-reader -->
```go
query := journal.DefaultExplorerQuery().
    WithFacet([]byte("PRIORITY"))
query.FieldMode = journal.ExplorerFieldModeAllValues
query.UseSourceRealtime = false
query.Limit = 0

result, err := r.ExploreWithStrategy(query, journal.ExplorerStrategyCompare)
if err != nil {
    return err
}
fmt.Println(result.Comparison.TraversalDuration)
fmt.Println(result.Comparison.IndexDuration)
```

Use compare mode to validate correctness and timing before selecting the index
strategy for a query shape.

## Write One File

Use direct-file writing when the caller owns the file lifecycle.

<!-- verify-example: lang=go id=go-write-one-file -->
```go
machineID, err := journal.ParseUUID("00112233445566778899aabbccddeeff")
if err != nil {
    return err
}
bootID, err := journal.ParseUUID("ffeeddccbbaa99887766554433221100")
if err != nil {
    return err
}
w, err := journal.Create("/var/log/journal-sdk/example.journal", journal.Options{
    MachineID: machineID,
    BootID:    bootID,
})
if err != nil {
    return err
}
defer w.Close()

return w.Append([]journal.Field{
    journal.StringField("MESSAGE", "plugin started"),
    journal.StringField("PRIORITY", "6"),
    journal.StringField("SYSLOG_IDENTIFIER", "example-plugin"),
}, journal.EntryOptions{
    RealtimeUsec:     1_700_000_000_000_000,
    RealtimeUsecSet:  true,
    MonotonicUsec:    1,
    MonotonicUsecSet: true,
})
```

`Append` is the structured hot path for producers that already have field names
and values split.

## Write Binary Fields

The snippet continues from an open writer `w`.

<!-- verify-example: lang=go id=go-write-binary prelude=open-writer -->
```go
if err := w.Append([]journal.Field{
    journal.StringField("MESSAGE", "sample with binary payload"),
    {Name: "BINARY_PAYLOAD", Value: []byte{0x00, 0x01, 0x02, 0xff}},
}, journal.EntryOptions{
    RealtimeUsec:     1_700_000_000_000_001,
    RealtimeUsecSet:  true,
    MonotonicUsec:    2,
    MonotonicUsecSet: true,
}); err != nil {
    return err
}
```

Binary values are preserved as field values. The field name remains text.

## Raw Append

Use `AppendRaw` only when the caller already has `KEY=value` payloads. The
snippet continues from an open writer `w`.

<!-- verify-example: lang=go id=go-raw-append prelude=open-writer -->
```go
if err := w.AppendRaw([][]byte{
    []byte("MESSAGE=prebuilt payload"),
    []byte("_HOSTNAME=synthetic-host"),
    []byte("BINARY_PAYLOAD=\x00\x01\x02\xff"),
}, journal.EntryOptions{
    RealtimeUsec:     1_700_000_000_000_002,
    RealtimeUsecSet:  true,
    MonotonicUsec:    3,
    MonotonicUsecSet: true,
}); err != nil {
    return err
}
```

The first `=` byte splits the field name from the value. Later `=` bytes and
arbitrary value bytes are preserved.

## Directory Writer With Rotation And Retention

<!-- verify-example: lang=go id=go-directory-writer -->
```go
machineID, err := journal.ParseUUID("00112233445566778899aabbccddeeff")
if err != nil {
    return err
}
bootID, err := journal.NewUUID()
if err != nil {
    return err
}

log, err := journal.NewLog("/var/log/journal-sdk", journal.LogConfig{
    Source:       "example-plugin",
    OpenMode:     journal.LogOpenEager,
    IdentityMode: journal.LogIdentityStrict,
    Options: journal.Options{
        MachineID: machineID,
        BootID:    bootID,
        Compact:   true,
        LivePublishEveryEntries: journal.PublishEveryEntries(64),
    },
    RotationPolicy: journal.RotationPolicy{}.
        WithMaxEntries(100000).
        WithMaxFileSize(128 * 1024 * 1024).
        WithMaxDuration(time.Hour),
    RetentionPolicy: journal.RetentionPolicy{}.
        WithMaxFiles(8).
        WithMaxBytes(1024 * 1024 * 1024).
        WithMaxAge(7 * 24 * time.Hour),
})
if err != nil {
    return err
}
defer log.Close()

return log.Append([]journal.Field{
    journal.StringField("MESSAGE", "plugin started"),
    journal.StringField("PRIORITY", "6"),
}, journal.EntryOptions{
    RealtimeUsec:     1_700_000_000_000_003,
    RealtimeUsecSet:  true,
    MonotonicUsec:    4,
    MonotonicUsecSet: true,
})
```

`NewLog` stores files below `<directory>/<machine-id>/`. The active filename
uses chain naming by default. Set `StrictSystemdNaming: true` only when the
consumer needs `<source>.journal` active naming.

By default, `Log` syncs each archived journal file on the caller path during
rotation, explicit close, and stale-active startup archive. Latency-sensitive
callers may set `SyncOnArchive: journal.SyncOnArchive(false)` in `LogConfig` to
skip that archive-file sync. With the opt-out, the caller owns archived-file
durability before relying on side indexes or allowing retention to delete
archived files.

`Log` keeps `__REALTIME_TIMESTAMP` strictly increasing: a realtime that is not
above the previous one becomes previous `+ 1` microsecond. A fresh chain starts
that floor at zero, so caller-supplied past event times are kept. Set
`FreshRealtimeSeedUsec: journal.FreshRealtimeSeed(floor)` in `LogConfig` to
start a fresh chain at a non-zero floor, strictly below the first event time to
keep that event verbatim; this is the same option the Rust writer uses to keep
event times. An existing chain tail wins over the seed: its realtime comes from
the newest chain file with entries. If that value is outside systemd's realtime
range, the seed applies instead (zero when unset); older files are not
consulted. Seeds at or above `2^55 - 1` are rejected: systemd accepts only
realtime values below `2^55`, and the first entry may be placed at the seed
plus one microsecond, so
callers keep their timestamps in that range. Use lazy open when the active filename must carry
the first event time; eager open names the file before any event exists.

`Log.Close()` applies retention when it archives an active writer, except when
strict naming discards an empty file. An unopened lazy log also skips retention.
`Log.CloseWithoutRetention()` is available in Go `v0.8.2` and later. Use it when
closing before a policy change: it follows the same archive/durability path as
`Close()` and skips retention. The caller must
reopen with the new policy or enforce retention separately. Both methods
remove an empty active file with strict systemd naming, retain its archive with
chain naming, and are idempotent after closure; calling `Close()`
after `CloseWithoutRetention()` does not retroactively apply the old policy.

## Dedicated Root Retention

Go `v0.10.0` adds this feature.

Use `LogConfig.RootRetention: true` when one caller owns a dedicated root and
source across machine identity changes. This opt-in requires
`StrictSystemdNaming: true` and does not accept an `ArtifactSizer`. The default
Log behavior remains machine-local, committed-byte and archive-head-age based.

The caller MUST serialize Log calls and directory changes, exclude independent
writers, and verify the provenance and index integrity of recovered active
files before `NewLog`. Owned files must use nondecreasing saved realtime (as
Log does). `InspectRootRetention(root, source)` supplies header-only inventory
before open. After open, use `log.InspectRootRetention()` for queries and status,
including after writer failure: it also checks that the active path still names
the live writer's filesystem file and journal identities. Missing or replaced
live files are errors, not empty history; inventory errors alone do not poison
the writer. The method requires an open root-retention Log. Both forms validate
canonical machine directories, filename/header machine and sequence identities,
archive state, header bounds and internal counter/offset consistency. It rejects
source quarantine names, symlinks,
ambiguous identities and malformed candidates before pruning. Unrelated caller
metadata directories, such as `identity/`, are permitted when they contain no
source candidates and must be readable so inventory can establish that exclusion. A missing or inaccessible root is an error, not zero history.
This inventory does not verify payloads/indexes or certify provenance. Canonical
machine-named entries must be directories. Since `v0.12.0`, an
inventory that fails because of one file returns a `*RootRetentionFileError` with
its `Path`; `Damaged` is true only when the header of that file is invalid, not
when the file cannot be read, has an unknown format or does not belong under its
name.

Root close, empty-file disposal and rotation check live-file ownership before
changing either the held file or its pathname. Archives and lazy successors must
have unoccupied destination paths. A creation or rotation rejected by these
preflight checks returns an error without poisoning the writer, so the caller can
restore the expected paths and retry. Errors after file mutation starts can poison
the writer. A close rejected by preflight releases resources without rewriting
either file.
These checks run at lifecycle boundaries, not on every append; callers must still
exclude external changes throughout each SDK call.

<!-- verify-example: lang=go id=go-root-retention -->
```go
machineID, err := journal.ParseUUID("00112233445566778899aabbccddeeff")
if err != nil { return err }
bootID, err := journal.ParseUUID("ffeeddccbbaa99887766554433221100")
if err != nil { return err }
log, err := journal.NewLog("/var/log/journal-sdk", journal.LogConfig{
    Source: "example-history",
    Options: journal.Options{MachineID: machineID, BootID: bootID},
    StrictSystemdNaming: true,
    RootRetention: true,
    RotationPolicy: journal.RotationPolicy{}.WithMaxDuration(24 * time.Hour),
    RetentionPolicy: journal.RetentionPolicy{}.
        WithMaxAge(30 * 24 * time.Hour).WithMaxBytes(1024 * 1024 * 1024),
})
if err != nil { return err }
defer log.Close()
if err := log.Append([]journal.Field{journal.StringField("MESSAGE", "saved")},
    journal.EntryOptions{MonotonicUsec: 1}); err != nil { return err }
// Install a valid replacement before maintenance; invalid policies change nothing.
if err := log.SetRootRetentionPolicy(journal.RetentionPolicy{}.
    WithMaxAge(30 * 24 * time.Hour).WithMaxBytes(2 * 1024 * 1024 * 1024)); err != nil {
    return err
}
result, err := log.MaintainRootRetention(time.Now())
if err != nil { return err }
inventory, err := log.InspectRootRetention()
if err != nil { return err }
fmt.Println(inventory.Bytes, len(inventory.Files), result.LastSuccessfulAt)
```

Root maintenance counts full directory-visible file lengths, including
preallocation, across all owned machine directories. Age eviction uses each
file's tail saved realtime; size/file-count eviction chooses oldest tail first,
then canonical path as a deterministic identity/sequence tie-breaker. Saved
realtime is not producer event time. Whole-file expiry is not an exact row TTL;
a live file is protected from size pressure, and an append/allocation can exceed
the allowance. With the example's 24-hour file span and successful hourly
maintenance, age overhang is about one day plus one hour under advancing clocks.
The SDK does not schedule maintenance. Existing files keep their actual spans.
New SDK files allocate at least 8 MiB; existing files are counted at their
actual length, and smaller allowances are accepted. Once an active file is
finalized, it loses size protection: a smaller allowance or policy shrink can delete even the newest
file in the same maintenance pass. There is no newest-file grace period.

`NewLog` applies root maintenance even for lazy archived-only histories.
Automatic cleanup also runs on active-file creation, rotation and `Close` of
a nonempty active file. Closing an unopened or empty Log does not sweep history.
`CloseWithoutRetention` finalizes the active file without pruning. Explicit
`MaintainRootRetention(now)` (or `EnforceRetention()`) finalizes an idle active
only when its tail expires or a changed derived size policy needs fresh
allocation geometry; empty files are discarded. Ordinary idle sweeps keep the
same file, and the successor stays lazy. Even eager construction may therefore
return without an active file after startup maintenance finalizes a recovered
file. Verified retired-machine active files are archived through the existing
writer lifecycle. `SetRootRetentionPolicy`
installs copied valid limits without applying either old or new limits;
`RootRetentionPolicy()` returns a copy. Policy-derived hash-table sizing is
recomputed from the new allowance; caller-explicit hash buckets or allocation
size remain fixed. Maintenance compares the live allocation geometry with the
effective policy, so edits reverted before maintenance do not force an archive.
Each newly created successor receives creation cleanup. Explicit rotation limits
stay fixed.

Since `v0.12.0`, a failed first attempt to create the next file
during rotation emits `LogLifecycleArchived` before retention in both modes.
A successful retry emits `LogLifecycleCreated`. Both events carry
`LogLifecycleReasonRotation`. A later cleanup error still leaves observers
informed of files already deleted. See [[Writer-APIs|Writer APIs]], Full Disks.

Successful root finalization emits `LogLifecycleArchived` before any retention
deletion, including retired-file maintenance and close. Its `ArchivedPath` names
the finalized file and `ActivePath` is empty; ordinary rotations retain their
existing `LogLifecycleRotated` event with both paths. Empty-file disposal is not
an archive event.

Creation cleanup also runs in default mode when a retry successfully creates
a successor after an earlier safe creation failure. This corrects the previous
case where that retry could skip retention.

Safe inventory/unlink/directory-sync errors are maintenance failures and do not
turn successful appends into failures. Read `LastRootRetentionResult()` after
automatic boundaries: it retains `AttemptedAt`, `LastSuccessfulAt`, `Err`, and a
post-attempt inventory only when `InventoryValid` is true. Explicit maintenance
also returns the error. Returned inventories are independent copies of retained
status. Unknown inventory must not be displayed as zero. Failure to open or
validate a retired file before mutation leaves the current writer healthy.
Uncertain writer/archive mutations still fail the Log and preserve evidence;
writer failure must be reported separately. Failed maintenance can leave excess
bytes indefinitely. Readers holding a removed file may continue reading it;
those pinned bytes remain allocated until readers close and are excluded from
directory-visible accounting. Windows opens permit delete sharing, but runtime
unlink behavior must be validated on the consumer's supported Windows setup.

## Field-Name Policy

<!-- verify-example: lang=go id=go-field-name-policy -->
```go
machineID, err := journal.ParseUUID("00112233445566778899aabbccddeeff")
if err != nil {
    return err
}
bootID, err := journal.ParseUUID("ffeeddccbbaa99887766554433221100")
if err != nil {
    return err
}
w, err := journal.Create("/tmp/example.journal", journal.Options{
    MachineID:       machineID,
    BootID:          bootID,
    FieldNamePolicy: journal.FieldNamePolicyJournald,
})
if err != nil {
    return err
}
defer w.Close()
```

Use:

- `FieldNamePolicyJournald` for trusted journald-like producers;
- `FieldNamePolicyJournalApp` for untrusted application-facing rules;
- `FieldNamePolicyRaw` only for file-format-level tools and tests.

`Raw` files are journal files, but stock systemd tooling is not guaranteed to
accept invalid systemd field names.

## Optional Writer Lock

Core writers do not lock. Acquire the optional cooperating-writer lock helper
when the deployment needs SDK-level exclusion.

<!-- verify-example: lang=go id=go-writer-lock -->
```go
lock, err := journal.AcquireWriterLock("/var/log/journal-sdk/example.journal")
if err != nil {
    return err
}
defer lock.Release()
```

This helper is independent from systemd compatibility.

## Netdata Function Boundary

Use the Netdata function API when the consumer needs Netdata-shaped logs
function output.

<!-- verify-example: lang=go id=go-netdata-function -->
```go
function := journal.SystemdJournalNetdataFunction()
request := map[string]any{
    "after":     0,
    "before":    0,
    "last":      200,
    "facets":    []any{"PRIORITY", "SYSLOG_IDENTIFIER"},
    "histogram": "PRIORITY",
}

response, err := function.RunDirectoryRequestJSONWithOptions(
    "/var/log/journal",
    request,
    journal.NetdataFunctionRunOptionsFromTimeoutSeconds(30),
)
if err != nil {
    return err
}
encoded, err := json.Marshal(response)
if err != nil {
    return err
}
fmt.Println(string(encoded))
```

Customize `NetdataFunctionConfig.SourceSelectorName` and
`SourceSelectorHelp` when the same function shape serves a domain-specific
journal backend. The wire id remains `__logs_sources`; only the label and help
shown by Netdata change.

<!-- verify-example: lang=go id=go-netdata-source-selector mode=build -->
```go
config := journal.SystemdJournalNetdataFunctionConfig()
config.SourceSelectorName = "Trap Jobs"
config.SourceSelectorHelp = "Select the trap job to query"
function := journal.NewNetdataJournalFunction(config, journal.SystemdJournalProfile{})
_ = function // run requests with it as in the previous example
```

This layer is Netdata-specific. Generic log explorers should use Explorer
directly unless they need the Netdata request and response shape.

## Verify A File

<!-- verify-example: lang=go id=go-verify-file -->
```go
if err := journal.VerifyFile("/var/log/journal/example/system.journal"); err != nil {
    return err
}
```

`ParseVerificationKey` validates a key with the same grammar as systemd v262.

Use `VerifyFileWithKey` for sealed files when a verification key is available.
Verification is for integrity checks, not normal query serving.
File-path verification uses the same bounded reader access architecture as
normal file reads, so it avoids whole-file resident buffers while still walking
the object graph and sealed HMAC ranges.
