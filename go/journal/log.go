package journal

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

var syncJournalDirectory = syncParentDir

const derivedRotationFraction = 20

// RotationPolicy controls when a directory writer starts a new journal file.
type RotationPolicy struct {
	MaxFileSize *uint64
	MaxEntries  *int
	MaxDuration *time.Duration
}

// WithMaxFileSize returns a policy that rotates after the active file reaches
// size bytes. The entry that crosses the limit remains in the current file; the
// next append rotates first. Zero is rejected by NewLog. Values smaller than the
// journal header and hash table overhead rotate after every non-empty append.
func (p RotationPolicy) WithMaxFileSize(size uint64) RotationPolicy {
	p.MaxFileSize = &size
	return p
}

// WithMaxEntries returns a policy that rotates after n entries in the active
// file. The next append creates the successor file. Values at or below zero are
// rejected by NewLog.
func (p RotationPolicy) WithMaxEntries(n int) RotationPolicy {
	p.MaxEntries = &n
	return p
}

// WithMaxDuration returns a policy that rotates before appending an entry whose
// realtime timestamp is at least d after the active file head timestamp. Values
// at or below zero are rejected by NewLog.
func (p RotationPolicy) WithMaxDuration(d time.Duration) RotationPolicy {
	p.MaxDuration = &d
	return p
}

// RetentionPolicy controls deletion of old archived files owned by a Log.
// RootRetention explicitly changes scope/accounting to the dedicated source
// root, file lengths and tail saved times; the default methods below describe
// the original machine-local policy.
type RetentionPolicy struct {
	MaxFiles *int
	MaxBytes *uint64
	MaxAge   *time.Duration
}

// WithMaxFiles returns a policy that keeps at most n tracked journal files. The
// active/current file is counted but is never deleted to satisfy this limit.
// Values at or below zero are rejected by NewLog.
func (p RetentionPolicy) WithMaxFiles(n int) RetentionPolicy {
	p.MaxFiles = &n
	return p
}

// WithMaxBytes returns a policy that deletes oldest archived files until the
// active plus archived files fit within size bytes, or no archived files remain.
// The active file is counted in the total but is never deleted to satisfy this
// limit. Zero is rejected by NewLog.
func (p RetentionPolicy) WithMaxBytes(size uint64) RetentionPolicy {
	p.MaxBytes = &size
	return p
}

// WithMaxAge returns a policy that deletes archived files whose head realtime
// timestamp is older than d. The active/current file is counted but is never
// deleted to satisfy this limit. Values at or below zero are rejected by
// NewLog.
func (p RetentionPolicy) WithMaxAge(d time.Duration) RetentionPolicy {
	p.MaxAge = &d
	return p
}

// LogOpenMode controls whether NewLog creates/opens the active file
// immediately or waits until the first append.
type LogOpenMode int

const (
	// LogOpenLazy validates the directory and existing chain state at NewLog()
	// time, but creates a new active file only when the first entry is appended.
	LogOpenLazy LogOpenMode = iota
	// LogOpenEager creates or opens the active file during NewLog(), proving
	// file creation/open and configured writer options before the caller accepts
	// work. Root startup maintenance may then finalize a recovered active and
	// leave its successor lazy, as it does during explicit maintenance.
	LogOpenEager
)

// LogIdentityMode is retained for backward compatibility. The strict writer
// contract always requires explicit machine ID, boot ID, and generated-entry
// monotonic timestamps. SDK-generated fallbacks are no longer accepted.
//
// LogIdentityStrict is the only supported mode and the zero value. The
// previous LogIdentityAuto symbol has been retired; callers that used it must
// supply explicit IDs.
type LogIdentityMode int

const (
	// LogIdentityStrict requires Options.MachineID and Options.BootID to be
	// provided explicitly. This is the default and only supported mode.
	LogIdentityStrict LogIdentityMode = iota
)

// ErrUnsupportedLogIdentityMode is returned when a caller supplies any
// non-strict identity mode. New callers should leave IdentityMode at the zero
// value (LogIdentityStrict) or remove the field from their LogConfig.
var ErrUnsupportedLogIdentityMode = fmt.Errorf("journal: only LogIdentityStrict is supported; supply explicit machine and boot id")

// LogLifecycleEventType identifies a high-level journal file lifecycle event.
type LogLifecycleEventType string

const (
	LogLifecycleCreated LogLifecycleEventType = "created"
	// LogLifecycleArchived finalizes a root-retention file without a successor.
	LogLifecycleArchived LogLifecycleEventType = "archived"
	LogLifecycleRotated  LogLifecycleEventType = "rotated"
	LogLifecycleDeleted  LogLifecycleEventType = "deleted"
)

// LogLifecycleReason identifies why a lifecycle event happened.
type LogLifecycleReason string

const (
	LogLifecycleReasonAppend    LogLifecycleReason = "append"
	LogLifecycleReasonEagerOpen LogLifecycleReason = "eager_open"
	LogLifecycleReasonRotation  LogLifecycleReason = "rotation"
	LogLifecycleReasonRetention LogLifecycleReason = "retention"
)

// LogLifecycleEvent describes a journal file lifecycle change. Archived events
// provide ArchivedPath and leave ActivePath empty; Rotated events provide both.
type LogLifecycleEvent struct {
	Type         LogLifecycleEventType
	Reason       LogLifecycleReason
	ActivePath   string
	ArchivedPath string
	DeletedPaths []string
}

// LogLifecycleObserver receives synchronous journal lifecycle notifications.
type LogLifecycleObserver interface {
	OnLogLifecycleEvent(LogLifecycleEvent)
}

// LogLifecycleObserverFunc adapts a function to LogLifecycleObserver.
type LogLifecycleObserverFunc func(LogLifecycleEvent)

// OnLogLifecycleEvent implements LogLifecycleObserver.
func (f LogLifecycleObserverFunc) OnLogLifecycleEvent(event LogLifecycleEvent) {
	f(event)
}

// LogArtifactSizer returns consumer-owned bytes associated with a journal file.
type LogArtifactSizer interface {
	JournalArtifactSize(journalPath string) (uint64, error)
}

// LogArtifactSizeFunc adapts a function to LogArtifactSizer.
type LogArtifactSizeFunc func(journalPath string) (uint64, error)

// JournalArtifactSize implements LogArtifactSizer.
func (f LogArtifactSizeFunc) JournalArtifactSize(journalPath string) (uint64, error) {
	return f(journalPath)
}

// LogConfig configures a high-level directory journal writer.
type LogConfig struct {
	// RootRetention opts into dedicated-root/source retention across machine IDs.
	// Requires StrictSystemdNaming and no ArtifactSizer. The caller owns writer
	// exclusion and must verify recovered active files before NewLog. Accounting
	// uses file lengths and tail saved times; safe cleanup errors are reported by
	// LastRootRetentionResult instead of failing healthy appends.
	RootRetention   bool
	Options         Options
	Source          string
	RotationPolicy  RotationPolicy
	RetentionPolicy RetentionPolicy
	OpenMode        LogOpenMode
	IdentityMode    LogIdentityMode
	Lifecycle       LogLifecycleObserver
	ArtifactSizer   LogArtifactSizer
	// StrictSystemdNaming uses <source>.journal as the active filename.
	// The default false value matches the Netdata Rust writer and uses
	// <source>@<seqnum-id>-<head-seqnum>-<head-realtime>.journal for the
	// active file.
	StrictSystemdNaming bool
	// SyncOnArchive controls whether Log syncs the archived journal file on the
	// caller path during rotation, close, and stale-active startup archive.
	// Nil defaults to true. Set this to SyncOnArchive(false) only when the
	// caller owns archived-file durability before relying on or deleting
	// archived files. The journal directory sync after rename still runs.
	SyncOnArchive *bool
	// FreshRealtimeSeedUsec is the realtime floor, in microseconds since the
	// epoch, for a chain with no existing tail. Appends clamp realtime to
	// stay strictly above it. Nil keeps the default: caller-supplied realtime
	// starts unclamped and omitted realtime uses the wall clock. An existing
	// chain tail always wins. Seeds at or above 2^55-1 are rejected, so
	// seed+1 stays a valid systemd realtime. Use FreshRealtimeSeed to build
	// the pointer.
	FreshRealtimeSeedUsec *uint64
}

// Log writes journal entries to a systemd-compatible journal directory. Log is
// not safe for concurrent method calls; callers must serialize writes to the
// single writer instance.
type Log struct {
	rootRetention             bool
	rootRotation              RotationPolicy
	rootConfiguredMaxSize     uint64
	rootConfiguredDataBuckets int
	rootResult                RootRetentionResult
	rootAttempted             bool
	configuredDir             string
	machineDir                string
	source                    string
	active                    string

	options         Options
	rotation        RotationPolicy
	retention       RetentionPolicy
	strict          bool
	syncOnArchive   bool
	lifecycle       LogLifecycleObserver
	artifacts       LogArtifactSizer
	fieldNamePolicy FieldNamePolicy

	writer          *Writer
	entriesInFile   int
	closed          bool
	failure         error
	retentionWriter *Writer
	lastRealtime    uint64
	lastMonotonic   uint64
	lastBootID      UUID
	hasTailEntry    bool
}

func (l *Log) writable() error {
	if l.failure != nil {
		return l.failure
	}
	if l.writer != nil && l.writer.failure != nil {
		l.failure = l.writer.failure
		return l.failure
	}
	if l.closed {
		return errWriterClosed
	}
	return nil
}

func (l *Log) recordFailure(err error) error {
	if errors.Is(err, ErrWriterFailed) && l.failure == nil {
		l.failure = err
	}
	return err
}

type archivedJournalFile struct {
	path         string
	headSeqnum   uint64
	headRealtime uint64
	size         uint64
	disposed     bool
}

type chainState struct {
	tailSeqnum         uint64
	seqnumID           UUID
	hasTail            bool
	activePath         string
	activeTailSeqnum   uint64
	activeHeadRealtime uint64
	tailHeadRealtime   uint64
	// Clock fields come from the newest file with entries: systemd copies the
	// previous tail seqnum into a new, empty file whose clocks are zero.
	hasClock          bool
	clockSeqnum       uint64
	clockHeadRealtime uint64
	tailRealtime      uint64
	tailMonotonic     uint64
	tailBootID        UUID
}

// NewLog creates a high-level directory writer. Files are stored below
// dir/<machine-id>/ using Netdata-compatible chain naming by default, with
// opt-in strict systemd active naming through StrictSystemdNaming. On error,
// NewLog releases any writer resources it acquired before returning.
func NewLog(dir string, config LogConfig) (_ *Log, openErr error) {
	prepared, err := prepareNewLogConfig(dir, config)
	if err != nil {
		return nil, err
	}

	if config.RootRetention {
		if _, err := os.Lstat(dir); !errors.Is(err, os.ErrNotExist) {
			if _, err := InspectRootRetention(dir, prepared.source); err != nil {
				return nil, err
			}
		}
	}
	machineDir := filepath.Join(dir, prepared.options.MachineID.String())
	if err := os.MkdirAll(machineDir, 0o750); err != nil {
		return nil, err
	}

	l := &Log{
		rootRetention:             config.RootRetention,
		rootRotation:              cloneRotationPolicy(config.RotationPolicy),
		rootConfiguredMaxSize:     config.Options.MaxFileSize,
		rootConfiguredDataBuckets: config.Options.DataHashTableBuckets,
		configuredDir:             dir,
		machineDir:                machineDir,
		source:                    prepared.source,
		options:                   prepared.options,
		rotation:                  prepared.rotation,
		retention:                 config.RetentionPolicy,
		strict:                    config.StrictSystemdNaming,
		syncOnArchive:             logSyncOnArchive(config),
		lifecycle:                 config.Lifecycle,
		artifacts:                 config.ArtifactSizer,
		fieldNamePolicy:           prepared.logFieldPolicy,
		entriesInFile:             0,
	}
	defer func() {
		if openErr == nil || l.writer == nil {
			return
		}
		// Construction never handed ownership of this writer to the caller.
		if err := l.writer.release(); err != nil {
			openErr = errors.Join(openErr, err)
		}
	}()

	if config.RootRetention {
		l.retention = cloneRetentionPolicy(config.RetentionPolicy)
		l.rotation = deriveRotationPolicy(l.rootRotation, l.retention)
	}
	if config.FreshRealtimeSeedUsec != nil {
		// An existing chain tail overwrites this in openExistingChain.
		l.lastRealtime = *config.FreshRealtimeSeedUsec
	}
	if err := l.openExistingChain(prepared.explicitHeadSeqnum, prepared.explicitSeqnumID); err != nil {
		return nil, err
	}
	if config.OpenMode == LogOpenEager && l.writer == nil {
		if err := l.ensureWriter(EntryOptions{RealtimeUsec: l.entryRealtimeForAppend(EntryOptions{})}, LogLifecycleReasonEagerOpen); err != nil {
			return nil, err
		}
	}
	if l.rootRetention {
		if _, err := l.maintainRootRetention(time.Now(), true); errors.Is(err, ErrWriterFailed) {
			return nil, err
		}
		l.retentionWriter = l.writer
	} else if err := l.enforceRetentionOnOpen(); err != nil {
		return nil, err
	}
	return l, nil
}

func logSyncOnArchive(config LogConfig) bool {
	return config.SyncOnArchive == nil || *config.SyncOnArchive
}

type preparedLogConfig struct {
	source             string
	options            Options
	rotation           RotationPolicy
	logFieldPolicy     FieldNamePolicy
	explicitHeadSeqnum bool
	explicitSeqnumID   bool
}

func prepareNewLogConfig(dir string, config LogConfig) (preparedLogConfig, error) {
	if err := validateNewLogConfig(dir, config); err != nil {
		return preparedLogConfig{}, err
	}
	source := normalizedLogSource(config.Source)
	rotation := deriveRotationPolicy(config.RotationPolicy, config.RetentionPolicy)
	options := config.Options
	options.FieldNamePolicy = logWriterFieldNamePolicy(config.Options.FieldNamePolicy)
	opts, err := normalizeRotatedLogOptions(options, rotation, config.IdentityMode)
	if err != nil {
		return preparedLogConfig{}, err
	}
	return preparedLogConfig{
		source:             source,
		options:            opts,
		rotation:           rotation,
		logFieldPolicy:     config.Options.FieldNamePolicy,
		explicitHeadSeqnum: config.Options.HeadSeqnum != 0,
		explicitSeqnumID:   !isZeroUUID(config.Options.SeqnumID),
	}, nil
}

func validateNewLogConfig(dir string, config LogConfig) error {
	if config.RootRetention && (!config.StrictSystemdNaming || config.ArtifactSizer != nil) {
		return fmt.Errorf("journal: root retention requires strict naming and no artifact sizer")
	}
	if dir == "" {
		return errInvalidJournal
	}
	if config.OpenMode != LogOpenLazy && config.OpenMode != LogOpenEager {
		return fmt.Errorf("%w: unsupported log open mode %d", errInvalidJournal, config.OpenMode)
	}
	if config.IdentityMode != LogIdentityStrict {
		return ErrUnsupportedLogIdentityMode
	}
	if err := validateFieldNamePolicy(config.Options.FieldNamePolicy); err != nil {
		return err
	}
	if err := validateFileMode(config.Options.FileMode); err != nil {
		return err
	}
	if err := validateJournalSource(normalizedLogSource(config.Source)); err != nil {
		return err
	}
	if err := validateRotationPolicy(config.RotationPolicy); err != nil {
		return err
	}
	if err := validateRetentionPolicy(config.RetentionPolicy); err != nil {
		return err
	}
	// systemd accepts realtime in (0, 2^55); seed + 1 must stay in that range.
	if config.FreshRealtimeSeedUsec != nil && *config.FreshRealtimeSeedUsec >= 1<<55-1 {
		return fmt.Errorf("%w: fresh realtime seed must be below 2^55 - 1", errInvalidJournal)
	}
	return validateStrictLogIdentity(config)
}

func normalizedLogSource(source string) string {
	if source == "" {
		return "system"
	}
	return source
}

func validateStrictLogIdentity(config LogConfig) error {
	if isZeroUUID(config.Options.MachineID) {
		return fmt.Errorf("%w: strict identity requires machine id", errInvalidJournal)
	}
	if isZeroUUID(config.Options.BootID) {
		return fmt.Errorf("%w: strict identity requires boot id", errInvalidJournal)
	}
	return nil
}

func (l *Log) openExistingChain(explicitHeadSeqnum, explicitSeqnumID bool) error {
	state, err := l.scanChainState()
	if err != nil {
		return err
	}
	l.applyChainTailState(state, explicitHeadSeqnum, explicitSeqnumID)
	if l.strict {
		return l.openStrictChainActive(state)
	}
	return l.openDefaultChainActive(state)
}

func (l *Log) applyChainTailState(state chainState, explicitHeadSeqnum, explicitSeqnumID bool) {
	if !state.hasTail {
		return
	}
	if !explicitHeadSeqnum {
		l.options.HeadSeqnum = state.tailSeqnum + 1
	}
	if !explicitSeqnumID {
		l.options.SeqnumID = state.seqnumID
	}
	l.setTailClock(state.tailBootID, state.tailRealtime, state.tailMonotonic, state.hasClock)
}

func (l *Log) setTailClock(bootID UUID, realtime, monotonic uint64, hasEntry bool) {
	l.lastBootID = bootID
	// A zero-entry or invalid tail has no realtime; keep the fresh seed, as
	// Rust does.
	if realtime := inheritedRealtime(realtime); realtime != 0 {
		l.lastRealtime = realtime
	}
	// Validated where it is used as a floor, as in Rust.
	l.lastMonotonic = monotonic
	l.hasTailEntry = hasEntry
}

// Tails outside systemd's timestamp range, which earlier releases could
// write, are not clock floors: they would push every new entry out of range.
func inheritedRealtime(usec uint64) uint64 {
	if validRealtime(usec) {
		return usec
	}
	return 0
}

func (l *Log) openStrictChainActive(state chainState) error {
	if state.activePath != "" {
		if err := l.archiveOnlineChainActive(state.activePath); err != nil {
			return err
		}
	}
	activePath := l.systemdActivePath()
	if _, err := os.Stat(activePath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	l.active = activePath
	return l.openActivePath(activePath)
}

func (l *Log) openDefaultChainActive(state chainState) error {
	if state.activePath == "" {
		return nil
	}
	l.active = state.activePath
	return l.openActivePath(l.active)
}

func (l *Log) openActivePath(path string) error {
	w, err := OpenWithOptions(path, l.options)
	if err != nil {
		if !replaceableActiveOpenError(err) {
			return err
		}
		return l.replaceActiveFile(path)
	}
	if w.header.nEntries == 0 {
		return l.discardEmptyOpenedWriter(w)
	}
	l.attachOpenedWriter(w)
	return nil
}

func (l *Log) archiveOnlineChainActive(path string) error {
	w, err := OpenWithOptions(path, l.options)
	if err != nil {
		if replaceableActiveOpenError(err) {
			return l.replaceActiveFile(path)
		}
		return err
	}
	if w.header.nEntries == 0 {
		if err := w.Close(); err != nil {
			return l.recordFailure(err)
		}
		removeErr := os.Remove(path)
		if errors.Is(removeErr, os.ErrNotExist) {
			removeErr = nil
		}
		return removeErr
	}
	if err := w.archiveTo(path, l.syncOnArchive); err != nil {
		return l.recordFailure(errors.Join(err, w.Close()))
	}
	return nil
}

func replaceableActiveOpenError(err error) bool {
	return errors.Is(err, errUnsupportedJournal) || errors.Is(err, errRefusedHeader)
}

func (l *Log) replaceActiveFile(path string) error {
	header, err := readJournalHeader(path)
	if err != nil {
		if l.rootRetention {
			return err
		}
		return l.disposeActiveFile(path)
	}
	currentTail := uint64(0)
	if l.options.HeadSeqnum > 0 {
		currentTail = l.options.HeadSeqnum - 1
	}
	if header.nEntries > 0 && header.tailEntrySeqnum >= currentTail {
		l.options.SeqnumID = header.seqnumID
		l.options.HeadSeqnum = header.tailEntrySeqnum + 1
		l.setTailClock(header.tailEntryBootID, header.tailEntryRealtime, header.tailEntryMonotonic, true)
	}
	if l.rootRetention {
		return l.archiveUnsupportedRootActive(path)
	}
	return l.disposeActiveFile(path)
}

// archiveUnsupportedRootActive keeps an active file this Log cannot extend as
// history under its archive name. Root inventory refuses disposed files, and
// the archive-only open skips the append-target rules, so files earlier
// releases wrote stay retainable.
func (l *Log) archiveUnsupportedRootActive(path string) error {
	w, err := openForArchive(path)
	if err != nil {
		return err
	}
	if l.active == path {
		l.active = ""
	}
	if w.header.nEntries == 0 {
		if err := w.Close(); err != nil {
			return l.recordFailure(err)
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return syncJournalDirectory(path)
	}
	target := l.archivePathFor(w.header)
	if err := requireRootPathAbsent(target); err != nil {
		return errors.Join(err, w.release())
	}
	if err := w.archiveTo(target, l.syncOnArchive); err != nil {
		return l.recordFailure(errors.Join(err, w.Close()))
	}
	return nil
}

func (l *Log) disposeActiveFile(path string) error {
	target := disposedJournalPath(path, 0)
	for attempt := 1; ; attempt++ {
		if _, err := os.Stat(target); errors.Is(err, os.ErrNotExist) {
			break
		} else if err != nil {
			return err
		}
		target = disposedJournalPath(path, attempt)
	}
	if err := os.Rename(path, target); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if l.active == path {
		l.active = ""
	}
	return syncJournalDirectory(target)
}

func disposedJournalPath(path string, attempt int) string {
	stem := strings.TrimSuffix(path, ".journal")
	return fmt.Sprintf(
		"%s@%016x-%016x.journal~",
		stem,
		uint64(time.Now().UnixMicro()),
		uint64(os.Getpid())^uint64(attempt),
	)
}

func (l *Log) attachOpenedWriter(w *Writer) {
	l.writer = w
	l.options.SeqnumID = w.header.seqnumID
	l.options.HeadSeqnum = w.nextSeqnum
	l.entriesInFile = int(w.header.nEntries)
	l.setTailClock(w.header.tailEntryBootID, w.header.tailEntryRealtime, w.header.tailEntryMonotonic, true)
}

func (l *Log) discardEmptyOpenedWriter(w *Writer) error {
	if err := l.preflightRootActive(w); err != nil {
		return errors.Join(err, w.release())
	}
	if err := w.Close(); err != nil {
		return l.recordFailure(err)
	}
	removeErr := os.Remove(l.active)
	if errors.Is(removeErr, os.ErrNotExist) {
		removeErr = nil
	}
	if !l.strict {
		l.active = ""
	}
	return removeErr
}

// Append appends one entry, rotating first if the current active file already
// satisfies a configured rotation limit.
func (l *Log) Append(fields []Field, opts EntryOptions) error {
	if err := l.writable(); err != nil {
		return err
	}
	if err := validateEntryFields(fields); err != nil {
		return err
	}
	preparedFields, err := prepareFieldsForPolicy(fields, l.fieldNamePolicy)
	if err != nil {
		return err
	}
	if err := validateEntryMonotonicOptions(opts); err != nil {
		return err
	}
	fields = preparedFields
	opts, err = l.entryOptionsForAppend(opts)
	if err != nil {
		return err
	}
	if err := l.enforceRetentionOnOpen(); err != nil {
		return err
	}
	if l.writer != nil && l.shouldRotate(opts.RealtimeUsec) {
		if err := l.rotate(opts); err != nil {
			return err
		}
	}
	if err := l.ensureWriter(opts, LogLifecycleReasonAppend); err != nil {
		return err
	}
	if err := l.enforceRetentionOnOpen(); err != nil {
		return err
	}
	fields = appendLogMetadataFields(fields, opts.BootID, opts.SourceRealtimeUsec)
	err = l.writer.Append(fields, opts)
	if l.activeFileFull(err) {
		if err := l.rotate(opts); err != nil {
			return err
		}
		err = l.writer.Append(fields, opts)
	}
	if err != nil {
		return l.recordFailure(err)
	}
	l.captureAppendState()
	return nil
}

// AppendRaw appends one entry from complete KEY=value byte payloads through
// the directory writer. The first '=' byte separates the field name from the
// value; later '=' bytes and arbitrary value bytes are preserved.
func (l *Log) AppendRaw(payloads [][]byte, opts EntryOptions) error {
	if err := l.writable(); err != nil {
		return err
	}
	preparedPayloads, err := prepareRawPayloadsForPolicy(payloads, l.fieldNamePolicy)
	if err != nil {
		return err
	}
	if err := validateEntryMonotonicOptions(opts); err != nil {
		return err
	}
	payloads = preparedPayloads
	opts, err = l.entryOptionsForAppend(opts)
	if err != nil {
		return err
	}
	if err := l.enforceRetentionOnOpen(); err != nil {
		return err
	}
	if l.writer != nil && l.shouldRotate(opts.RealtimeUsec) {
		if err := l.rotate(opts); err != nil {
			return err
		}
	}
	if err := l.ensureWriter(opts, LogLifecycleReasonAppend); err != nil {
		return err
	}
	if err := l.enforceRetentionOnOpen(); err != nil {
		return err
	}
	payloads = appendLogMetadataPayloads(payloads, opts.BootID, opts.SourceRealtimeUsec)
	err = l.writer.AppendRaw(payloads, opts)
	if l.activeFileFull(err) {
		if err := l.rotate(opts); err != nil {
			return err
		}
		err = l.writer.AppendRaw(payloads, opts)
	}
	if err != nil {
		return l.recordFailure(err)
	}
	l.captureAppendState()
	return nil
}

// AppendMap appends a string-valued entry through the directory writer.
// Under the strict writer contract this compatibility wrapper returns
// ErrMissingMonotonicUsec; use AppendMapWithOptions for new code.
func (l *Log) AppendMap(fields map[string]string) error {
	return l.AppendMapWithOptions(fields, EntryOptions{})
}

// AppendMapWithOptions appends a string-valued entry through the directory
// writer with timestamp and boot ID options.
func (l *Log) AppendMapWithOptions(fields map[string]string, opts EntryOptions) error {
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	entry := make([]Field, 0, len(keys))
	for _, k := range keys {
		entry = append(entry, StringField(k, fields[k]))
	}
	return l.Append(entry, opts)
}

// Sync flushes the active journal file.
func (l *Log) Sync() error {
	if err := l.writable(); err != nil {
		return err
	}
	if l.writer == nil {
		return nil
	}
	return l.recordFailure(l.writer.Sync())
}

// Close archives the active file and applies retention. After an uncertain
// writer failure it only releases resources, preserving the file and skipping
// retention. Subsequent Close calls return nil once resources are released.
func (l *Log) Close() error {
	return l.close(true)
}

// CloseWithoutRetention archives and closes the active file with the same
// durability behavior as Close, but does not apply the configured retention
// policy. Use it before reopening with a changed policy; the caller owns
// subsequent retention enforcement. Like Close, it discards an empty active
// file with strict systemd naming and is idempotent after successful closure.
func (l *Log) CloseWithoutRetention() error {
	return l.close(false)
}

func (l *Log) close(enforceRetention bool) error {
	if l.closed {
		return nil
	}
	if err := l.writable(); err != nil {
		var closeErr error
		if l.writer != nil {
			closeErr = l.writer.Close()
			l.writer = nil
			l.retentionWriter = nil
		}
		l.closed = true
		return errors.Join(err, closeErr)
	}
	if l.writer == nil {
		l.closed = true
		return nil
	}
	if l.writer.header.nEntries == 0 && l.strict {
		err := l.discardEmptyOpenedWriter(l.writer)
		l.writer = nil
		l.retentionWriter = nil
		l.active = ""
		l.closed = true
		return err
	}
	protectedPath := l.activePath()
	if l.strict {
		protectedPath = l.archivePathFor(l.writer.header)
	}
	if _, err := l.archiveActive(); err != nil {
		if l.writer != nil {
			// Safe preflight rejection must not write through the held descriptor.
			err = errors.Join(err, l.writer.release())
			l.writer = nil
			l.retentionWriter = nil
		}
		l.closed = true
		return err
	}
	if l.rootRetention {
		l.emitRootArchived(protectedPath)
	}
	if enforceRetention {
		if err := l.enforceRetention(protectedPath); err != nil {
			l.closed = true
			return err
		}
	}
	l.closed = true
	return nil
}

func validateEntryFields(fields []Field) error {
	if len(fields) == 0 {
		return errEntryEmpty
	}
	return nil
}

// ActivePath returns the active journal path for this log directory.
func (l *Log) ActivePath() string {
	return l.active
}

// JournalDirectory returns the machine-id directory containing this log's
// journal files.
func (l *Log) JournalDirectory() string {
	return l.machineDir
}

// ConfiguredDirectory returns the directory passed to NewLog before the
// machine-id child path is appended.
func (l *Log) ConfiguredDirectory() string {
	return l.configuredDir
}

// MachineID returns the machine ID used for the journal directory and files.
func (l *Log) MachineID() UUID {
	return l.options.MachineID
}

// BootID returns the boot ID used for entries that do not override it.
func (l *Log) BootID() UUID {
	return l.options.BootID
}

// Source returns the journal source filename prefix.
func (l *Log) Source() string {
	return l.source
}

func (l *Log) ensureWriter(entryOpts EntryOptions, reason LogLifecycleReason) error {
	if err := l.writable(); err != nil {
		return err
	}
	if l.writer != nil {
		return nil
	}
	opts := l.options
	opts.FileID = UUID{}
	if opts.HeadSeqnum == 0 {
		opts.HeadSeqnum = 1
	}
	if l.strict {
		if l.rootRetention {
			if err := requireRootPathAbsent(l.systemdActivePath()); err != nil {
				return err
			}
		}
		l.active = l.systemdActivePath()
	} else {
		headRealtime := entryOpts.RealtimeUsec
		if headRealtime == 0 {
			headRealtime = uint64(time.Now().UnixMicro())
		}
		l.active = l.chainPathFor(opts.SeqnumID, opts.HeadSeqnum, headRealtime)
	}
	w, err := Create(l.activePath(), opts)
	if err != nil {
		return l.recordFailure(err)
	}
	l.writer = w
	l.entriesInFile = 0
	if reason != LogLifecycleReasonRotation {
		l.emitLifecycle(LogLifecycleEvent{
			Type:       LogLifecycleCreated,
			Reason:     reason,
			ActivePath: l.activePath(),
		})
	}
	return nil
}

func (l *Log) shouldRotate(nextRealtimeUsec uint64) bool {
	if l.writer == nil {
		return false
	}
	if l.rotation.MaxEntries != nil && l.entriesInFile >= *l.rotation.MaxEntries {
		return true
	}
	if l.writer.header.nEntries > 0 &&
		l.rotation.MaxFileSize != nil &&
		l.writer.CurrentSize() >= *l.rotation.MaxFileSize {
		return true
	}
	if l.writer.header.nEntries == 0 || l.rotation.MaxDuration == nil {
		return false
	}
	maxDurationUsec := durationUsec(*l.rotation.MaxDuration)
	// Keep the explicit comparison before subtraction to avoid uint64
	// underflow if a caller supplies a timestamp older than the active head.
	return nextRealtimeUsec >= l.writer.header.headEntryRealtime &&
		nextRealtimeUsec-l.writer.header.headEntryRealtime >= maxDurationUsec
}

func (l *Log) rotate(entryOpts EntryOptions) error {
	if l.writer == nil {
		return l.ensureWriter(entryOpts, LogLifecycleReasonAppend)
	}
	nextSeqnum := l.writer.nextSeqnum
	seqnumID := l.writer.header.seqnumID
	archivedPath, err := l.archiveActive()
	if err != nil {
		return err
	}
	l.options.SeqnumID = seqnumID
	l.options.HeadSeqnum = nextSeqnum
	if err := l.ensureWriter(entryOpts, LogLifecycleReasonRotation); err != nil {
		return err
	}
	l.emitLifecycle(LogLifecycleEvent{
		Type:         LogLifecycleRotated,
		Reason:       LogLifecycleReasonRotation,
		ArchivedPath: archivedPath,
		ActivePath:   l.activePath(),
	})
	// Rotation owns this creation's cleanup attempt, including the default
	// policy's retry behavior after a cleanup error.
	l.retentionWriter = l.writer
	return l.enforceRetention(l.activePath())
}

// activeFileFull reports whether the entry should be retried once in a new
// file. An entry that does not fit an empty file is refused.
func (l *Log) activeFileFull(err error) bool {
	return errors.Is(err, ErrJournalFileFull) && l.writer.header.nEntries > 0
}

func (l *Log) captureAppendState() {
	l.options.HeadSeqnum = l.writer.nextSeqnum
	l.entriesInFile = int(l.writer.header.nEntries)
	header := &l.writer.header
	l.setTailClock(header.tailEntryBootID, header.tailEntryRealtime, header.tailEntryMonotonic, true)
}

func (l *Log) archiveActive() (string, error) {
	if l.writer == nil {
		return "", nil
	}
	if err := l.preflightRootActive(l.writer); err != nil {
		return "", err
	}
	nextSeqnum := l.writer.nextSeqnum
	seqnumID := l.writer.header.seqnumID
	archivePath := l.activePath()
	if l.strict {
		archivePath = l.archivePathFor(l.writer.header)
	}
	if err := l.writer.archiveTo(archivePath, l.syncOnArchive); err != nil {
		l.recordFailure(err)
		if l.writer.closed {
			l.options.SeqnumID = seqnumID
			l.options.HeadSeqnum = nextSeqnum
			l.writer = nil
			l.retentionWriter = nil
			l.entriesInFile = 0
			l.active = ""
		}
		return archivePath, err
	}
	l.writer = nil
	l.retentionWriter = nil
	l.entriesInFile = 0
	l.active = ""
	return archivePath, nil
}

func (l *Log) entryRealtimeForAppend(opts EntryOptions) uint64 {
	realtime := opts.RealtimeUsec
	if realtime == 0 && !opts.RealtimeUsecSet {
		realtime = uint64(time.Now().UnixMicro())
	}
	if realtime <= l.lastRealtime {
		return l.lastRealtime + 1
	}
	return realtime
}

func (l *Log) entryOptionsForAppend(opts EntryOptions) (EntryOptions, error) {
	if isZeroUUID(opts.BootID) {
		opts.BootID = l.options.BootID
	}
	opts.RealtimeUsec = l.entryRealtimeForAppend(opts)
	floor, found, err := l.bootMonotonicFloor(opts.BootID)
	if err != nil {
		return opts, err
	}
	// Out-of-range values, which earlier releases could write, are no floor:
	// they would push every new entry out of range.
	found = found && validMonotonic(floor)
	if found && opts.MonotonicUsec <= floor {
		if floor == ^uint64(0) {
			return opts, ErrMonotonicUsecOverflow
		}
		opts.MonotonicUsec = floor + 1
		opts.MonotonicUsecSet = true
	}
	// Refuse before rotation can create or archive files.
	return opts, validateEntryTimestamps(opts)
}

func durationUsec(d time.Duration) uint64 {
	if d <= 0 {
		return 0
	}
	usec := d / time.Microsecond
	if usec <= 0 {
		return 1
	}
	return uint64(usec)
}

func (l *Log) activePath() string {
	if l.active != "" {
		return l.active
	}
	if l.strict {
		return l.systemdActivePath()
	}
	return l.chainPathFor(l.options.SeqnumID, l.options.HeadSeqnum, 0)
}

func (l *Log) systemdActivePath() string {
	return filepath.Join(l.machineDir, l.source+".journal")
}

func (l *Log) chainPathFor(seqnumID UUID, headSeqnum, headRealtime uint64) string {
	name := fmt.Sprintf("%s@%s-%016x-%016x.journal",
		l.source,
		seqnumID.String(),
		headSeqnum,
		headRealtime)
	return filepath.Join(l.machineDir, name)
}

func (l *Log) archivePathFor(header journalHeader) string {
	return l.chainPathFor(header.seqnumID, header.headEntrySeqnum, header.headEntryRealtime)
}

func (l *Log) scanChainState() (chainState, error) {
	files, _, err := l.archivedFiles()
	if err != nil {
		return chainState{}, err
	}
	var state chainState
	for _, file := range files {
		header, err := readJournalHeader(file.path)
		if err != nil {
			continue
		}
		// Newest by tail seqnum, then head realtime, as in Rust.
		if !state.hasTail || header.tailEntrySeqnum > state.tailSeqnum ||
			(header.tailEntrySeqnum == state.tailSeqnum && header.headEntryRealtime > state.tailHeadRealtime) {
			state.hasTail = true
			state.tailSeqnum = header.tailEntrySeqnum
			state.tailHeadRealtime = header.headEntryRealtime
			state.seqnumID = header.seqnumID
		}
		if header.nEntries > 0 && (!state.hasClock || header.tailEntrySeqnum > state.clockSeqnum ||
			(header.tailEntrySeqnum == state.clockSeqnum && header.headEntryRealtime > state.clockHeadRealtime)) {
			state.hasClock = true
			state.clockSeqnum = header.tailEntrySeqnum
			state.clockHeadRealtime = header.headEntryRealtime
			state.tailRealtime = header.tailEntryRealtime
			state.tailMonotonic = header.tailEntryMonotonic
			state.tailBootID = header.tailEntryBootID
		}
		if header.state == stateOnline &&
			(state.activePath == "" ||
				header.tailEntrySeqnum > state.activeTailSeqnum ||
				(header.tailEntrySeqnum == state.activeTailSeqnum &&
					header.headEntryRealtime > state.activeHeadRealtime)) {
			state.activePath = file.path
			state.activeTailSeqnum = header.tailEntrySeqnum
			state.activeHeadRealtime = header.headEntryRealtime
		}
	}
	return state, nil
}

// readJournalHeader skips the every-open refusals, so a file no open accepts
// still passes on its sequence identity to the Log replacing it.
func readJournalHeader(path string) (journalHeader, error) {
	f, err := openReaderFile(path)
	if err != nil {
		return journalHeader{}, err
	}
	defer f.Close()
	buf := make([]byte, headerSize)
	if _, err := f.ReadAt(buf, 0); err != nil {
		return journalHeader{}, err
	}
	return decodeHeader(buf)
}

func committedJournalSize(path string, fallback uint64) uint64 {
	f, err := openReaderFile(path)
	if err != nil {
		return fallback
	}
	defer f.Close()

	buf := make([]byte, headerSize)
	if _, err := f.ReadAt(buf, 0); err != nil {
		return fallback
	}
	header, err := parseHeader(buf)
	if err != nil || header.tailObjectOffset == 0 {
		return fallback
	}
	tail, err := readObjectHeaderAt(f, header.tailObjectOffset)
	if err != nil {
		return fallback
	}
	if tail.size > ^uint64(0)-header.tailObjectOffset {
		return align8Saturating(^uint64(0))
	}
	return align8Saturating(header.tailObjectOffset + tail.size)
}

func align8Saturating(v uint64) uint64 {
	if v > ^uint64(0)-(objectAlignment-1) {
		return ^uint64(0) &^ (objectAlignment - 1)
	}
	return align8(v)
}

func normalizeRotatedLogOptions(opts Options, rotation RotationPolicy, mode LogIdentityMode) (Options, error) {
	if opts.MaxFileSize == 0 && rotation.MaxFileSize != nil {
		opts.MaxFileSize = *rotation.MaxFileSize
	}
	return normalizeLogOptions(opts, mode)
}

func normalizeLogOptions(opts Options, mode LogIdentityMode) (Options, error) {
	_ = mode
	return normalizeOptions(opts)
}

func validateRotationPolicy(policy RotationPolicy) error {
	if policy.MaxFileSize != nil && *policy.MaxFileSize == 0 {
		return fmt.Errorf("%w: rotation max file size must be greater than 0", errInvalidJournal)
	}
	if policy.MaxEntries != nil && *policy.MaxEntries <= 0 {
		return fmt.Errorf("%w: rotation max entries must be greater than 0", errInvalidJournal)
	}
	if policy.MaxDuration != nil && *policy.MaxDuration <= 0 {
		return fmt.Errorf("%w: rotation max duration must be greater than 0", errInvalidJournal)
	}
	return nil
}

func deriveRotationPolicy(rotation RotationPolicy, retention RetentionPolicy) RotationPolicy {
	resolved := rotation
	if resolved.MaxFileSize == nil && retention.MaxBytes != nil {
		size := *retention.MaxBytes / derivedRotationFraction
		if size == 0 {
			size = 1
		}
		size = normalizeJournalMaxFileSize(size)
		resolved.MaxFileSize = &size
	}
	if resolved.MaxDuration == nil && retention.MaxAge != nil {
		micros := durationUsec(*retention.MaxAge)
		derivedMicros := (micros + derivedRotationFraction - 1) / derivedRotationFraction
		if derivedMicros == 0 {
			derivedMicros = 1
		}
		duration := time.Duration(derivedMicros) * time.Microsecond
		resolved.MaxDuration = &duration
	}
	return resolved
}

func appendLogMetadataFields(fields []Field, bootID UUID, sourceRealtimeUsec uint64) []Field {
	extra := 1
	if sourceRealtimeUsec != 0 {
		extra++
	}
	withMetadata := make([]Field, 0, len(fields)+extra)
	withMetadata = append(withMetadata, StringField("_BOOT_ID", bootID.String()))
	if sourceRealtimeUsec != 0 {
		withMetadata = append(withMetadata, StringField("_SOURCE_REALTIME_TIMESTAMP", strconv.FormatUint(sourceRealtimeUsec, 10)))
	}
	withMetadata = append(withMetadata, fields...)
	return withMetadata
}

func appendLogMetadataPayloads(payloads [][]byte, bootID UUID, sourceRealtimeUsec uint64) [][]byte {
	extra := 1
	if sourceRealtimeUsec != 0 {
		extra++
	}
	withMetadata := make([][]byte, 0, len(payloads)+extra)
	bootPayload := []byte("_BOOT_ID=")
	bootPayload = append(bootPayload, bootID.String()...)
	withMetadata = append(withMetadata, bootPayload)
	if sourceRealtimeUsec != 0 {
		sourcePayload := []byte("_SOURCE_REALTIME_TIMESTAMP=")
		sourcePayload = strconv.AppendUint(sourcePayload, sourceRealtimeUsec, 10)
		withMetadata = append(withMetadata, sourcePayload)
	}
	withMetadata = append(withMetadata, payloads...)
	return withMetadata
}

func (l *Log) emitLifecycle(event LogLifecycleEvent) {
	if l.lifecycle != nil {
		l.lifecycle.OnLogLifecycleEvent(event)
	}
}

// ParseUUID parses a 32-character or dashed 36-character UUID string.
func ParseUUID(s string) (UUID, error) {
	clean := strings.ReplaceAll(strings.TrimSpace(s), "-", "")
	if len(clean) != 32 {
		return UUID{}, fmt.Errorf("invalid UUID length")
	}
	bytes, err := hex.DecodeString(clean)
	if err != nil {
		return UUID{}, err
	}
	var id UUID
	copy(id[:], bytes)
	return id, nil
}

func parseArchivedJournalName(name, source string) (archivedJournalFile, bool) {
	stem, ok := strings.CutSuffix(name, ".journal")
	if !ok {
		return archivedJournalFile{}, false
	}
	suffix, ok := strings.CutPrefix(stem, source+"@")
	if !ok {
		return archivedJournalFile{}, false
	}
	parts := strings.Split(suffix, "-")
	if len(parts) != 3 || len(parts[0]) != 32 {
		return archivedJournalFile{}, false
	}
	if _, err := ParseUUID(parts[0]); err != nil {
		return archivedJournalFile{}, false
	}
	headSeqnum, err := strconv.ParseUint(parts[1], 16, 64)
	if err != nil {
		return archivedJournalFile{}, false
	}
	headRealtime, err := strconv.ParseUint(parts[2], 16, 64)
	if err != nil {
		return archivedJournalFile{}, false
	}
	return archivedJournalFile{headSeqnum: headSeqnum, headRealtime: headRealtime}, true
}

// disposedMicrosLimit is systemd's realtime limit; earlier SDK releases wrote
// disposed-name timestamps in nanoseconds, which are all above it.
const disposedMicrosLimit = 1 << 55

// parseDisposedJournalName reads <active stem>@<usec>-<number>.journal~. For
// retention the timestamp stands in for head realtime and the number for head
// seqnum, as the Rust repository orders these files.
func parseDisposedJournalName(name, source string) (archivedJournalFile, bool) {
	stem, ok := strings.CutSuffix(name, ".journal~")
	if !ok {
		return archivedJournalFile{}, false
	}
	at := strings.LastIndexByte(stem, '@')
	if at < 0 || (stem[:at] != source && !strings.HasPrefix(stem[:at], source+"@")) {
		return archivedJournalFile{}, false
	}
	stamp, number, ok := strings.Cut(stem[at+1:], "-")
	if !ok {
		return archivedJournalFile{}, false
	}
	realtime, err := strconv.ParseUint(stamp, 16, 64)
	if err != nil {
		return archivedJournalFile{}, false
	}
	seqnum, err := strconv.ParseUint(number, 16, 64)
	if err != nil {
		return archivedJournalFile{}, false
	}
	if realtime >= disposedMicrosLimit {
		realtime /= 1000
	}
	return archivedJournalFile{headSeqnum: seqnum, headRealtime: realtime, disposed: true}, true
}

func validateJournalSource(source string) error {
	if source == "" || source == "." || source == ".." {
		return errInvalidJournal
	}
	for i := 0; i < len(source); i++ {
		if !validJournalSourceByte(source[i]) {
			return errInvalidJournal
		}
	}
	return nil
}

func validJournalSourceByte(c byte) bool {
	return (c >= 'a' && c <= 'z') ||
		(c >= 'A' && c <= 'Z') ||
		(c >= '0' && c <= '9') ||
		c == '_' || c == '-' || c == '.'
}

func saturatingSub(value, other uint64) uint64 {
	if other > value {
		return 0
	}
	return value - other
}

func saturatingAdd(value, other uint64) uint64 {
	if other > ^uint64(0)-value {
		return ^uint64(0)
	}
	return value + other
}
