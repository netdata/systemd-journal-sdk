//go:build unix

package journal

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"syscall"
	"testing"
)

func allocatedBytes(t *testing.T, path string) uint64 {
	t.Helper()
	var stat syscall.Stat_t
	if err := syscall.Stat(path, &stat); err != nil {
		t.Fatal(err)
	}
	return uint64(stat.Blocks) * 512
}

func requireAllocated(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := allocatedBytes(t, path); got < uint64(info.Size()) {
		t.Fatalf("%d of %d bytes have storage", got, info.Size())
	}
}

// sparseCopy writes only the blocks with content, like files that earlier
// releases left behind.
func sparseCopy(t *testing.T, from, to string) {
	t.Helper()
	content := readFileForTest(t, from)
	f, err := os.Create(to)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := f.Truncate(int64(len(content))); err != nil {
		t.Fatal(err)
	}
	const block = 64 * 1024
	for off := 0; off < len(content); off += block {
		part := content[off:min(off+block, len(content))]
		if len(bytes.Trim(part, "\x00")) == 0 {
			continue
		}
		if _, err := f.WriteAt(part, int64(off)); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.Sync(); err != nil {
		t.Fatal(err)
	}
	if got := allocatedBytes(t, to); got >= uint64(len(content)) {
		t.Skip("the file system has no sparse files")
	}
}

func TestWritableFilesHaveStorage(t *testing.T) {
	created := filepath.Join(t.TempDir(), "created.journal")
	w, err := Create(created, testOptions())
	if err != nil {
		t.Fatal(err)
	}
	requireAllocated(t, created)
	if err := w.Append([]Field{{Name: "LARGE", Value: bytes.Repeat([]byte("x"), 9<<20)}}, testEntryOptions(1)); err != nil {
		t.Fatal(err)
	}
	requireAllocated(t, created)
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	sparse := filepath.Join(filepath.Dir(created), "sparse.journal")
	sparseCopy(t, verifyIndexFixture(t, 3, false), sparse)
	w, err = Open(sparse)
	if err != nil {
		t.Fatal(err)
	}
	requireAllocated(t, sparse)
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	requireIndexedEntries(t, sparse, 3)
}

func TestExistingRangeFallbackBacksSparseFile(t *testing.T) {
	fixture := verifyIndexFixture(t, 3, false)
	sparse := filepath.Join(t.TempDir(), "sparse.journal")
	sparseCopy(t, fixture, sparse)
	f, err := os.OpenFile(sparse, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	size := uint64(info.Size())
	if err := backExistingRange(f, 0, size); err != nil {
		t.Fatal(err)
	}
	requireAllocated(t, sparse)
	if err := writeZeros(f, size, size+fileSizeIncrease); err != nil {
		t.Fatal(err)
	}
	requireAllocated(t, sparse)
	content := readFileForTest(t, sparse)
	if uint64(len(content)) != size+fileSizeIncrease || !bytes.Equal(content[:size], readFileForTest(t, fixture)) {
		t.Fatal("filling changed the content")
	}
}

// Truncating the file under the mapping raises the same SIGBUS as a block
// without space.
func TestMemoryFaultFailsTheWriter(t *testing.T) {
	entry := []Field{StringField("MESSAGE", "next")}
	operations := map[string]func(w *Writer) error{
		"append":     func(w *Writer) error { return w.Append(entry, testEntryOptions(2)) },
		"append raw": func(w *Writer) error { return w.AppendRaw([][]byte{[]byte("MESSAGE=next")}, testEntryOptions(2)) },
		"sync":       (*Writer).Sync,
		"close":      (*Writer).Close,
		"offline":    (*Writer).CloseOffline,
		"archive":    func(w *Writer) error { return w.ArchiveTo(w.path + ".archived") },
	}
	for name, run := range operations {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "active.journal")
			w, err := Create(path, testOptions())
			if err != nil {
				t.Fatal(err)
			}
			if err := w.Append(entry, testEntryOptions(1)); err != nil {
				t.Fatal(err)
			}
			if err := os.Truncate(path, 0); err != nil {
				t.Fatal(err)
			}
			if err := run(w); !errors.Is(err, ErrWriterFailed) || !errors.Is(err, errArenaFault) {
				t.Fatalf("%s = %v, want a failed writer with the fault as its cause", name, err)
			}
			if debug.SetPanicOnFault(false) {
				t.Error("the goroutine still panics on faults")
			}
			if name != "close" && name != "offline" {
				if err := w.Close(); !errors.Is(err, errArenaFault) {
					t.Fatalf("Close = %v", err)
				}
			}
			if !w.closed || w.arena != nil {
				t.Fatal("resources not released")
			}
		})
	}
}

func TestGuardArenaPassesOtherPanicsOn(t *testing.T) {
	w, err := Create(filepath.Join(t.TempDir(), "active.journal"), testOptions())
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	for name, fail := range map[string]func(){
		"value":       func() { panic("bug") },
		"nil pointer": func() { _ = *(*int)(nil) },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("the panic was hidden")
				}
				if w.failure != nil {
					t.Fatalf("writer failed: %v", w.failure)
				}
			}()
			var err error
			defer w.guardArena(debug.SetPanicOnFault(true), &err)
			fail()
		})
	}
}

func TestVerifyIndexTellsDamageFromUnreadable(t *testing.T) {
	healthy := func(t *testing.T) string { return verifyIndexFixture(t, 3, false) }
	patch := func(offset int64, value byte) func(*testing.T) string {
		return func(t *testing.T) string {
			path := healthy(t)
			f, err := os.OpenFile(path, os.O_RDWR, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if _, err := f.WriteAt([]byte{value}, offset); err != nil {
				t.Fatal(err)
			}
			return path
		}
	}
	tests := map[string]struct {
		path    func(t *testing.T) string
		damaged bool
		cause   error
	}{
		"missing": {path: func(t *testing.T) string { return filepath.Join(t.TempDir(), "absent.journal") }, cause: os.ErrNotExist},
		"no permission": {path: func(t *testing.T) string {
			if os.Geteuid() == 0 {
				t.Skip("root reads every file")
			}
			path := healthy(t)
			if err := os.Chmod(path, 0); err != nil {
				t.Fatal(err)
			}
			return path
		}, cause: os.ErrPermission},
		"newer incompatible format": {path: patch(15, 0x80), cause: errUnsupportedJournal},
		"empty": {path: func(t *testing.T) string {
			path := filepath.Join(t.TempDir(), "empty.journal")
			if err := os.WriteFile(path, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			return path
		}, damaged: true},
		"truncated": {path: func(t *testing.T) string {
			path := healthy(t)
			if err := os.Truncate(path, 1500); err != nil {
				t.Fatal(err)
			}
			return path
		}, damaged: true},
		"bad signature": {path: patch(0, 'X'), damaged: true},
		"bad object":    {path: patch(headerSize, 0xff), damaged: true},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			err := VerifyIndex(context.Background(), test.path(t))
			var damage *VerificationError
			if errors.As(err, &damage) != test.damaged || err == nil || test.cause != nil && !errors.Is(err, test.cause) {
				t.Fatalf("VerifyIndex = %v (%T)", err, err)
			}
		})
	}
}

func TestVerifyIndexReportsReadErrorsWhileVerifying(t *testing.T) {
	r, err := openFileWithPolicy(verifyIndexFixture(t, 3, false), DefaultReaderOptions().WithAccessMode(ReaderAccessReadAt).WithWindowSize(4096), false, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.file.Close(); err != nil {
		t.Fatal(err)
	}
	var damage *VerificationError
	if err := verifyReaderIndex(context.Background(), r); !errors.Is(err, os.ErrClosed) || errors.As(err, &damage) {
		t.Fatalf("verification = %v (%T), want the read error", err, err)
	}
}

func TestRootInventoryNamesTheUnusableFile(t *testing.T) {
	overwrite := func(offset int64, content []byte) func(*testing.T, string) {
		return func(t *testing.T, path string) {
			f, err := os.OpenFile(path, os.O_RDWR, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if _, err := f.WriteAt(content, offset); err != nil {
				t.Fatal(err)
			}
		}
	}
	tests := map[string]struct {
		change  func(t *testing.T, path string)
		damaged bool
	}{
		"zeroed header": {change: overwrite(0, make([]byte, headerSize)), damaged: true},
		"empty": {change: func(t *testing.T, path string) {
			if err := os.Truncate(path, 0); err != nil {
				t.Fatal(err)
			}
		}, damaged: true},
		"shorter than its arena": {change: func(t *testing.T, path string) {
			if err := os.Truncate(path, pageSize); err != nil {
				t.Fatal(err)
			}
		}, damaged: true},
		"newer incompatible format": {change: overwrite(15, []byte{0x80})},
		"no permission": {change: func(t *testing.T, path string) {
			if os.Geteuid() == 0 {
				t.Skip("root reads every file")
			}
			if err := os.Chmod(path, 0); err != nil {
				t.Fatal(err)
			}
		}},
		"other machine": {change: overwrite(40, []byte{0xee})},
	}
	for name, test := range tests {
		for _, active := range []bool{false, true} {
			t.Run(name, func(t *testing.T) {
				dir := t.TempDir()
				path := rootFixture(t, dir, 1, []uint64{1, 2}, active)
				rootFixture(t, dir, 2, []uint64{1, 2}, false)
				test.change(t, path)
				_, err := InspectRootRetention(dir, "dem")
				var fileErr *RootRetentionFileError
				if !errors.As(err, &fileErr) || fileErr.Path != path || fileErr.Damaged != test.damaged {
					t.Fatalf("inventory = %v (%+v), want damaged=%v for %s", err, fileErr, test.damaged, path)
				}
			})
		}
	}
}

func TestArchiveReleasesUnusedSpace(t *testing.T) {
	path := filepath.Join(t.TempDir(), "active.journal")
	w, err := Create(path, testOptions())
	if err != nil {
		t.Fatal(err)
	}
	for i := range uint64(20) {
		if err := w.Append([]Field{StringField("MESSAGE", "entry")}, testEntryOptions(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	used, before := w.CurrentSize(), readFileForTest(t, path)
	archived := path + ".archived"
	if err := w.ArchiveTo(archived); err != nil {
		t.Fatal(err)
	}
	after := readFileForTest(t, archived)
	const stateOffset = 16
	if len(after) != len(before) || !bytes.Equal(before[stateOffset+1:], after[stateOffset+1:]) {
		t.Fatal("releasing space changed the content")
	}
	requireIndexedEntries(t, archived, 20)
	if got := allocatedBytes(t, archived); runtime.GOOS == "linux" && got > used+64*1024 {
		t.Fatalf("%d bytes still have storage for %d used", got, used)
	}
}

// A caller can recover the memory fault of a query. The file must not stay
// mapped then: a tmpfs frees the space of a deleted file only after that.
func TestQueryClosesReaderOnFieldIndexFault(t *testing.T) {
	path := createExplorerManyJournal(t, 10)
	f := SystemdJournalPluginCompatibleNetdataFunction()
	options := DefaultNetdataFunctionRunOptions()
	progress := netdataProgressContext{CurrentFile: 1, TotalFiles: 1}
	combined := newNetdataCombinedResult()
	reader, ok := f.openExplorerFile(path, options, progress, &combined)
	if !ok {
		t.Fatal(combined.FileErrors)
	}
	access := reader.accessor
	if access.stats().MappedBytes == 0 {
		t.Fatal("expected a mapped journal")
	}
	// The first mapped access in a full query is FIELD enumeration.
	if err := os.Truncate(path, 0); err != nil {
		t.Fatal(err)
	}
	fault := func() (reason any) {
		defer debug.SetPanicOnFault(debug.SetPanicOnFault(true))
		defer func() { reason = recover() }()
		_, _ = f.exploreSelectedFile(reader, netdataSelectedJournalFile{Path: path}, progress,
			netdataRequest{}, false, nil, nil, options, nil, nil, &combined)
		return nil
	}()
	if _, ok := fault.(interface{ Addr() uintptr }); !ok {
		t.Fatalf("expected a mapped FIELD fault, got %v", fault)
	}
	if stats := access.stats(); stats.MappedBytes != 0 || stats.MapCount != stats.UnmapCount {
		t.Errorf("reader windows left mapped: %+v", stats)
	}
	if _, err := reader.file.Stat(); !errors.Is(err, os.ErrClosed) {
		t.Errorf("file still open after query fault: %v", err)
	}
}

func TestQueryClosesFilesAfterMemoryFault(t *testing.T) {
	defer debug.SetGCPercent(debug.SetGCPercent(-1)) // finalizers close files, too
	path := createExplorerManyJournal(t, 20_000)
	openFiles := func() int {
		entries, err := os.ReadDir("/dev/fd")
		if err != nil {
			t.Fatal(err)
		}
		return len(entries)
	}

	before := openFiles()
	truncated := false
	options := DefaultNetdataFunctionRunOptions()
	options.CancellationCallback = func() bool {
		if !truncated && openFiles() > before {
			truncated = true
			if err := os.Truncate(path, 0); err != nil {
				t.Error(err)
			}
		}
		return false
	}
	fault := func() (reason any) {
		defer debug.SetPanicOnFault(debug.SetPanicOnFault(true))
		defer func() { reason = recover() }()
		_, _ = SystemdJournalPluginCompatibleNetdataFunction().RunDirectoryRequestJSONWithOptions(filepath.Dir(path), map[string]any{
			"after":  float64(1_700_000_000),
			"before": float64(1_800_000_000),
		}, options)
		return nil
	}()
	if _, ok := fault.(interface{ Addr() uintptr }); !truncated || !ok {
		t.Fatalf("truncated = %v, panic = %v, want a memory fault", truncated, fault)
	}
	if after := openFiles(); after != before {
		t.Fatalf("%d files are open after the query, want %d", after, before)
	}
}

func TestQueryClosesRowReaderOnMemoryFault(t *testing.T) {
	path := createExplorerManyJournal(t, 20_000)
	var access readerAccessor
	original := openRowReader
	defer func() { openRowReader = original }()
	openRowReader = func(path string, options ReaderOptions) (*Reader, error) {
		reader, err := original(path, options)
		if err != nil {
			return nil, err
		}
		access = reader.accessor
		return reader, os.Truncate(path, 0)
	}
	fault := func() (reason any) {
		defer debug.SetPanicOnFault(debug.SetPanicOnFault(true))
		defer func() { reason = recover() }()
		_, _ = SystemdJournalPluginCompatibleNetdataFunction().RunDirectoryRequestJSONWithOptions(filepath.Dir(path), map[string]any{
			"after": float64(1_700_000_000), "before": float64(1_800_000_000), "last": float64(200),
		}, DefaultNetdataFunctionRunOptions())
		return nil
	}()
	if _, ok := fault.(interface{ Addr() uintptr }); !ok {
		t.Fatalf("expected a memory fault while reading rows, got %v", fault)
	}
	if stats := access.stats(); stats.MappedBytes != 0 || stats.MapCount == 0 || stats.MapCount != stats.UnmapCount {
		t.Errorf("reader windows left mapped: %+v", stats)
	}
}

func TestExistingRangeFallbackRequiresCompleteIO(t *testing.T) {
	path := filepath.Join(t.TempDir(), "existing")
	data := bytes.Repeat([]byte("existing"), reservationChunk/8+3)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	ro, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	// A file system can describe even a sparse file as entirely data.
	if err := backExistingRange(ro, 3, uint64(len(data)-2)); err == nil {
		t.Error("fallback on a read-only descriptor succeeded")
	}
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := backExistingRange(f, 3, uint64(len(data)+1)); err == nil {
		t.Error("short read succeeded")
	}
	if err := backExistingRange(f, 3, uint64(len(data)-2)); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readFileForTest(t, path), data) {
		t.Fatal("fallback changed existing bytes or length")
	}
}
