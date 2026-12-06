// Regression tests from the PR #14 review (SOW-0045 regression 2026-12-01):
// following after a cursor seek past the end, explorer errors on the backward
// realtime seek, and sequential directory polling after EOF.

package journal

import (
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
)

var maintainerSeqnumID = UUID{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}

func maintainerWriter(t *testing.T, path string, head uint64) *Writer {
	t.Helper()
	opts := Options{
		MachineID:  UUID{1},
		BootID:     UUID{2},
		SeqnumID:   maintainerSeqnumID,
		FileID:     UUID{3, byte(head)},
		HeadSeqnum: head,
	}
	w, err := Create(path, opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = w.Close() })
	return w
}

func maintainerAppend(t *testing.T, w *Writer, seqnum, realtime uint64) {
	t.Helper()
	if err := w.Append(
		[]Field{StringField("MESSAGE", fmt.Sprintf("row-%d", seqnum))},
		EntryOptions{Seqnum: seqnum, RealtimeUsec: realtime, MonotonicUsec: realtime},
	); err != nil {
		t.Fatal(err)
	}
	if err := w.Sync(); err != nil {
		t.Fatal(err)
	}
}

func TestMaintainerD1FutureCursorObservesAppend(t *testing.T) {
	t.Run("file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "a.journal")
		w := maintainerWriter(t, path, 1)
		maintainerAppend(t, w, 1, 1)
		r, err := OpenFile(path)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		future := fmt.Sprintf("s=%s;i=2;t=2", maintainerSeqnumID.String())
		if err := r.SeekCursor(future); err != nil {
			t.Fatal(err)
		}
		maintainerAppend(t, w, 2, 2)
		if ok, err := r.Step(); err != nil || !ok {
			t.Fatalf("Step after future cursor and append = %v, %v; want true, nil", ok, err)
		}
	})

	t.Run("two-file-directory", func(t *testing.T) {
		dir := t.TempDir()
		wa := maintainerWriter(t, filepath.Join(dir, "a.journal"), 1)
		wb := maintainerWriter(t, filepath.Join(dir, "b.journal"), 2)
		maintainerAppend(t, wa, 1, 1)
		maintainerAppend(t, wb, 2, 2)
		r, err := OpenDirectory(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		future := fmt.Sprintf("s=%s;i=3;t=3", maintainerSeqnumID.String())
		if err := r.SeekCursorDirection(future, DirectionForward); err != nil {
			t.Fatal(err)
		}
		maintainerAppend(t, wb, 3, 3)
		if ok, err := r.Step(); err != nil || !ok {
			t.Fatalf("Step after future directory cursor and append = %v, %v; want true, nil", ok, err)
		}
	})
}

func TestMaintainerD2ExplorerBackwardRealtimePropagatesEntryError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "damaged.journal")
	w := maintainerWriter(t, path, 1)
	for i := uint64(1); i <= 5; i++ {
		maintainerAppend(t, w, i, i*1000)
	}
	r, err := OpenFileWithOptions(path, DefaultReaderOptions().WithAccessMode(ReaderAccessReadAt))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	r.accessor = &filterAccessTrace{readerAccessor: r.accessor, faultAt: r.entryOffsets[2], fail: true}
	query := DefaultExplorerQuery()
	query.Direction = DirectionBackward
	query.Anchor = RealtimeExplorerAnchor(2500)
	query.StopWhenRowsFull = true
	query.UseSourceRealtime = false
	result, err := r.Explore(query)
	if !errors.Is(err, syscall.EIO) {
		t.Fatalf("Explore returned %v and %d rows; want the damaged ENTRY read error (EIO)", err, len(result.Rows))
	}
}

func TestMaintainerD3SequentialDirectoryPollsEarlierFileAfterEOF(t *testing.T) {
	dir := t.TempDir()
	wa := maintainerWriter(t, filepath.Join(dir, "a.journal"), 1)
	wb := maintainerWriter(t, filepath.Join(dir, "b.journal"), 4)
	for i := uint64(1); i <= 3; i++ {
		maintainerAppend(t, wa, i, i)
	}
	for i := uint64(4); i <= 5; i++ {
		maintainerAppend(t, wb, i, i)
	}
	r, err := OpenDirectory(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for i := uint64(1); i <= 5; i++ {
		if ok, err := r.Step(); err != nil || !ok {
			t.Fatalf("initial Step(%d) = %v, %v", i, ok, err)
		}
	}
	if ok, err := r.Step(); err != nil || ok {
		t.Fatalf("initial EOF Step = %v, %v; want false, nil", ok, err)
	}
	maintainerAppend(t, wa, 6, 6)
	if ok, err := r.Step(); err != nil || !ok {
		t.Fatalf("Step after append to earlier file = %v, %v; want true, nil", ok, err)
	}
	if got, err := r.GetRealtimeUsec(); err != nil || got != 6 {
		t.Fatalf("appended realtime = %d, %v; want 6, nil", got, err)
	}
}

// TestPastEndCursorPreviousIgnoresLaterAppends checks that previous after a
// cursor seek past the end returns the newest entry at the seek. With a cursor
// naming the next seqnum, libsystemd returns the same entry.
func TestPastEndCursorPreviousIgnoresLaterAppends(t *testing.T) {
	for _, filtered := range []bool{false, true} {
		for _, dir := range []bool{false, true} {
			root := t.TempDir()
			path := filepath.Join(root, "a.journal")
			w := maintainerWriter(t, path, 1)
			maintainerAppend(t, w, 1, 1)
			maintainerAppend(t, w, 2, 2)
			var back func() (bool, error)
			var rt func() (uint64, error)
			var seek func(string) error
			if dir {
				r, err := OpenDirectory(root)
				if err != nil {
					t.Fatal(err)
				}
				defer r.Close()
				if filtered {
					r.AddMatch([]byte("MESSAGE=row-1"))
					_ = r.AddDisjunction()
					r.AddMatch([]byte("MESSAGE=row-2"))
					_ = r.AddDisjunction()
					r.AddMatch([]byte("MESSAGE=row-3"))
				}
				back, rt = r.StepBack, r.GetRealtimeUsec
				seek = func(c string) error { return r.SeekCursorDirection(c, DirectionForward) }
			} else {
				r, err := OpenFile(path)
				if err != nil {
					t.Fatal(err)
				}
				defer r.Close()
				if filtered {
					r.AddMatch([]byte("MESSAGE=row-1"))
					_ = r.AddDisjunction()
					r.AddMatch([]byte("MESSAGE=row-2"))
					_ = r.AddDisjunction()
					r.AddMatch([]byte("MESSAGE=row-3"))
				}
				back, rt = r.StepBack, r.GetRealtimeUsec
				seek = r.SeekCursor
			}
			if err := seek(fmt.Sprintf("s=%s;i=3;t=3", maintainerSeqnumID.String())); err != nil {
				t.Fatal(err)
			}
			maintainerAppend(t, w, 3, 3)
			ok, err := back()
			got, rtErr := rt()
			if !ok || err != nil || rtErr != nil || got != 2 {
				t.Errorf("filtered=%v dir=%v: previous=%v,%v realtime=%d,%v; want true,nil 2", filtered, dir, ok, err, got, rtErr)
			}
		}
	}
}

// TestFacadeDirectoryFutureCursorFollowsAppend covers the facade's plain
// cursor seek on a directory: past the end it follows later appends, and
// previous returns the newest entry at the seek.
func TestFacadeDirectoryFutureCursorFollowsAppend(t *testing.T) {
	for _, backward := range []bool{false, true} {
		root := t.TempDir()
		w := maintainerWriter(t, filepath.Join(root, "a.journal"), 1)
		maintainerAppend(t, w, 1, 1)
		maintainerAppend(t, w, 2, 2)
		j, err := SdJournalOpenDirectory(root, 0)
		if err != nil {
			t.Fatal(err)
		}
		if err := SdJournalSeekCursor(j, fmt.Sprintf("s=%s;i=3;t=3", maintainerSeqnumID.String())); err != nil {
			t.Fatal(err)
		}
		maintainerAppend(t, w, 3, 3)
		move, want := SdJournalNext, uint64(3)
		if backward {
			move, want = SdJournalPrevious, 2
		}
		if n, err := move(j); n != 1 || err != nil {
			t.Fatalf("backward=%v: move=%d/%v", backward, n, err)
		}
		if got, err := SdJournalGetRealtimeUsec(j); got != want || err != nil {
			t.Fatalf("backward=%v: realtime=%d/%v want %d", backward, got, err, want)
		}
		j.Close()
	}
}

func appendTaggedRow(t *testing.T, w *Writer, seqnum uint64, tag string) {
	t.Helper()
	if err := w.Append(
		[]Field{StringField("MESSAGE", fmt.Sprintf("row-%d", seqnum)), StringField("TAG", tag)},
		EntryOptions{Seqnum: seqnum, RealtimeUsec: seqnum, MonotonicUsec: seqnum},
	); err != nil {
		t.Fatal(err)
	}
	if err := w.Sync(); err != nil {
		t.Fatal(err)
	}
}

// pastEndReader is the movement surface shared by the file, directory and
// facade readers for the past-end tests.
type pastEndReader struct {
	addMatch func(string)
	seek     func(string) error
	next     func() (bool, error)
	prev     func() (bool, error)
	realtime func() (uint64, error)
	// seekRealtime seeks to a realtime location.
	seekRealtime func(uint64) error
	close        func()
}

func openPastEndReaders(t *testing.T, root, path string) map[string]pastEndReader {
	t.Helper()
	readers := map[string]pastEndReader{}
	r, err := OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	readers["file"] = pastEndReader{
		addMatch: func(m string) { r.AddMatch([]byte(m)) },
		seek:     r.SeekCursor, next: r.Step, prev: r.StepBack,
		realtime: r.GetRealtimeUsec, close: func() { _ = r.Close() },
		seekRealtime: r.SeekRealtimeUsec,
	}
	dr, err := OpenDirectory(root)
	if err != nil {
		t.Fatal(err)
	}
	readers["directory"] = pastEndReader{
		addMatch: func(m string) { dr.AddMatch([]byte(m)) },
		seek:     func(c string) error { return dr.SeekCursorDirection(c, DirectionForward) },
		next:     dr.Step, prev: dr.StepBack,
		realtime: dr.GetRealtimeUsec, close: func() { _ = dr.Close() },
		seekRealtime: dr.SeekRealtimeUsec,
	}
	j, err := SdJournalOpenDirectory(root, 0)
	if err != nil {
		t.Fatal(err)
	}
	move := func(f func(*sdJournal) (int, error)) func() (bool, error) {
		return func() (bool, error) { n, err := f(j); return n == 1, err }
	}
	readers["facade"] = pastEndReader{
		addMatch: func(m string) {
			if err := SdJournalAddMatch(j, []byte(m)); err != nil {
				t.Fatal(err)
			}
		},
		seek: func(c string) error { return SdJournalSeekCursor(j, c) },
		next: move(SdJournalNext), prev: move(SdJournalPrevious),
		realtime:     func() (uint64, error) { return SdJournalGetRealtimeUsec(j) },
		close:        func() { _ = j.Close() },
		seekRealtime: func(usec uint64) error { return SdJournalSeekRealtimeUsec(j, usec) },
	}
	// Callers use one reader; the others are closed with the test. Each
	// close runs once, whoever calls it first.
	for name, reader := range readers {
		var once sync.Once
		closeReader := reader.close
		reader.close = func() { once.Do(closeReader) }
		readers[name] = reader
		t.Cleanup(reader.close)
	}
	return readers
}

// With a match installed, a forward read after a past-end cursor seek returns
// the first matching appended row, not the second.
func TestPastEndCursorFilteredForwardReturnsFirstAppend(t *testing.T) {
	for _, name := range []string{"file", "directory", "facade"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "a.journal")
			w := maintainerWriter(t, path, 1)
			appendTaggedRow(t, w, 1, "x")
			r := openPastEndReaders(t, root, path)[name]
			defer r.close()
			r.addMatch("TAG=x")
			if err := r.seek(fmt.Sprintf("s=%s;i=2;t=2", maintainerSeqnumID.String())); err != nil {
				t.Fatal(err)
			}
			appendTaggedRow(t, w, 2, "x")
			appendTaggedRow(t, w, 3, "x")
			ok, err := r.next()
			got, rtErr := r.realtime()
			if !ok || err != nil || rtErr != nil || got != 2 {
				t.Fatalf("next=%v,%v realtime=%d,%v; want true,nil 2", ok, err, got, rtErr)
			}
		})
	}
}

// A match added after a past-end cursor seek applies to previous.
func TestPastEndCursorMatchAddedAfterSeekAppliesToPrevious(t *testing.T) {
	for _, name := range []string{"file", "directory", "facade"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "a.journal")
			w := maintainerWriter(t, path, 1)
			appendTaggedRow(t, w, 1, "a")
			appendTaggedRow(t, w, 2, "b")
			r := openPastEndReaders(t, root, path)[name]
			defer r.close()
			if err := r.seek(fmt.Sprintf("s=%s;i=3;t=3", maintainerSeqnumID.String())); err != nil {
				t.Fatal(err)
			}
			r.addMatch("TAG=a")
			ok, err := r.prev()
			got, rtErr := r.realtime()
			if !ok || err != nil || rtErr != nil || got != 1 {
				t.Fatalf("previous=%v,%v realtime=%d,%v; want true,nil 1", ok, err, got, rtErr)
			}
		})
	}
}

// Refresh while past the end keeps the seek location: no entry is current,
// and the next forward step returns the appended row.
func TestPastEndCursorSurvivesRefresh(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a.journal")
	w := maintainerWriter(t, path, 1)
	maintainerAppend(t, w, 1, 1)
	r, err := OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.SeekCursor(fmt.Sprintf("s=%s;i=2;t=2", maintainerSeqnumID.String())); err != nil {
		t.Fatal(err)
	}
	maintainerAppend(t, w, 2, 2)
	if _, err := r.Refresh(); err != nil {
		t.Fatal(err)
	}
	if _, err := r.GetRealtimeUsec(); err == nil {
		t.Fatal("an entry is current after Refresh at a past-end location")
	}
	if ok, err := r.Step(); !ok || err != nil {
		t.Fatalf("step=%v,%v", ok, err)
	}
	if got, err := r.GetRealtimeUsec(); got != 2 || err != nil {
		t.Fatalf("realtime=%d,%v want 2", got, err)
	}
}

// A match added after a past-end cursor seek keeps the seek location: next
// returns nothing without appends, and previous after an append returns the
// newest row visible at the seek.
func TestPastEndCursorMatchAddedAfterSeekKeepsLocation(t *testing.T) {
	for _, name := range []string{"file", "directory", "facade"} {
		for _, appendFirst := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/append=%v", name, appendFirst), func(t *testing.T) {
				root := t.TempDir()
				path := filepath.Join(root, "a.journal")
				w := maintainerWriter(t, path, 1)
				appendTaggedRow(t, w, 1, "x")
				appendTaggedRow(t, w, 2, "x")
				r := openPastEndReaders(t, root, path)[name]
				defer r.close()
				if err := r.seek(fmt.Sprintf("s=%s;i=3;t=3", maintainerSeqnumID.String())); err != nil {
					t.Fatal(err)
				}
				r.addMatch("TAG=x")
				if !appendFirst {
					if ok, err := r.next(); ok || err != nil {
						got, _ := r.realtime()
						t.Fatalf("next=%v,%v (realtime %d); want false,nil", ok, err, got)
					}
					return
				}
				appendTaggedRow(t, w, 3, "x")
				ok, err := r.prev()
				got, rtErr := r.realtime()
				if !ok || err != nil || rtErr != nil || got != 2 {
					t.Fatalf("previous=%v,%v realtime=%d,%v; want true,nil 2", ok, err, got, rtErr)
				}
			})
		}
	}
}

// With a match, Refresh at a past-end location keeps it: the next step
// returns the first appended row.
func TestPastEndCursorFilteredSurvivesRefresh(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a.journal")
	w := maintainerWriter(t, path, 1)
	appendTaggedRow(t, w, 1, "x")
	r, err := OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	r.AddMatch([]byte("TAG=x"))
	if err := r.SeekCursor(fmt.Sprintf("s=%s;i=2;t=2", maintainerSeqnumID.String())); err != nil {
		t.Fatal(err)
	}
	appendTaggedRow(t, w, 2, "x")
	appendTaggedRow(t, w, 3, "x")
	if _, err := r.Refresh(); err != nil {
		t.Fatal(err)
	}
	if ok, err := r.Step(); !ok || err != nil {
		t.Fatalf("step=%v,%v", ok, err)
	}
	if got, err := r.GetRealtimeUsec(); got != 2 || err != nil {
		t.Fatalf("realtime=%d,%v want 2", got, err)
	}
}

// failRefreshOnce fails the next header refresh, as a transient read error.
type failRefreshOnce struct {
	readerAccessor
	fail bool
}

func (a *failRefreshOnce) refreshVisibleBounds() (journalHeader, bool, uint64, error) {
	if a.fail {
		a.fail = false
		return journalHeader{}, false, 0, syscall.EIO
	}
	return a.readerAccessor.refreshVisibleBounds()
}

// A failed refresh after a past-end seek keeps the seek location, so the
// retry returns the first appended row exactly once.
func TestPastEndCursorRefreshFailureKeepsLocation(t *testing.T) {
	for _, mode := range []ReaderAccessMode{ReaderAccessMmap, ReaderAccessReadAt} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "a.journal")
			w := maintainerWriter(t, path, 1)
			maintainerAppend(t, w, 1, 1)
			r, err := OpenFileWithOptions(path, DefaultReaderOptions().WithAccessMode(mode))
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			if err := r.SeekCursor(fmt.Sprintf("s=%s;i=2;t=2", maintainerSeqnumID.String())); err != nil {
				t.Fatal(err)
			}
			maintainerAppend(t, w, 2, 2)
			maintainerAppend(t, w, 3, 3)
			r.accessor = &failRefreshOnce{readerAccessor: r.accessor, fail: true}
			if ok, err := r.Step(); ok || !errors.Is(err, syscall.EIO) {
				t.Fatalf("injected step=%v,%v; want false,EIO", ok, err)
			}
			if _, err := r.Refresh(); err != nil {
				t.Fatal(err)
			}
			for _, want := range []uint64{2, 3} {
				if ok, err := r.Step(); !ok || err != nil {
					t.Fatalf("step=%v,%v; want row %d", ok, err, want)
				}
				if got, err := r.GetRealtimeUsec(); got != want || err != nil {
					t.Fatalf("realtime=%d,%v want %d", got, err, want)
				}
			}
		})
	}
}

// previous after a realtime seek resolves against the current population,
// so rows appended after the seek and at or before the seek time are returned.
func TestRealtimeSeekPreviousSeesLiveAppends(t *testing.T) {
	for _, name := range []string{"file", "directory", "facade"} {
		for _, filtered := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/filtered=%v", name, filtered), func(t *testing.T) {
				root := t.TempDir()
				path := filepath.Join(root, "a.journal")
				w := maintainerWriter(t, path, 1)
				appendTaggedRow(t, w, 1, "x")
				appendTaggedRow(t, w, 2, "x")
				readers := openPastEndReaders(t, root, path)
				r := readers[name]
				for other, reader := range readers {
					if other != name {
						reader.close()
					}
				}
				defer r.close()
				if filtered {
					r.addMatch("TAG=x")
				}
				if err := r.seekRealtime(100); err != nil {
					t.Fatal(err)
				}
				appendTaggedRow(t, w, 3, "x")
				ok, err := r.prev()
				got, rtErr := r.realtime()
				if !ok || err != nil || rtErr != nil || got != 3 {
					t.Fatalf("previous=%v,%v realtime=%d,%v; want true,nil 3", ok, err, got, rtErr)
				}
			})
		}
	}
}

type countRefreshAccessor struct {
	readerAccessor
	refreshes int
}

func (a *countRefreshAccessor) refreshVisibleBounds() (journalHeader, bool, uint64, error) {
	a.refreshes++
	return a.readerAccessor.refreshVisibleBounds()
}

// At end-of-data, an unchanged header skips the full refresh; an append runs it.
func TestEOFStepSkipsRefreshWhenHeaderUnchanged(t *testing.T) {
	for _, mode := range []ReaderAccessMode{ReaderAccessMmap, ReaderAccessReadAt} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "a.journal")
			w := maintainerWriter(t, path, 1)
			maintainerAppend(t, w, 1, 1)
			r, err := OpenFileWithOptions(path, DefaultReaderOptions().WithAccessMode(mode))
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			if ok, err := r.Step(); !ok || err != nil {
				t.Fatalf("first=%v,%v", ok, err)
			}
			counter := &countRefreshAccessor{readerAccessor: r.accessor}
			r.accessor = counter
			for i := 0; i < 3; i++ {
				if ok, err := r.Step(); ok || err != nil {
					t.Fatalf("eof step=%v,%v", ok, err)
				}
			}
			if counter.refreshes != 0 {
				t.Fatalf("unchanged EOF steps ran %d full refreshes; want 0", counter.refreshes)
			}
			maintainerAppend(t, w, 2, 2)
			if ok, err := r.Step(); !ok || err != nil {
				t.Fatalf("append step=%v,%v", ok, err)
			}
			if counter.refreshes == 0 {
				t.Fatal("append was returned without a refresh")
			}
		})
	}
}

// After a sequential directory read reaches end-of-data, appends to several
// files are returned in time order, as libsystemd merges every file.
func TestSequentialDirectoryAppendsAfterEOFMerge(t *testing.T) {
	dir := t.TempDir()
	wa := maintainerWriter(t, filepath.Join(dir, "a.journal"), 1)
	wb := maintainerWriter(t, filepath.Join(dir, "b.journal"), 4)
	for i := uint64(1); i <= 3; i++ {
		maintainerAppend(t, wa, i, i)
	}
	for i := uint64(4); i <= 5; i++ {
		maintainerAppend(t, wb, i, i)
	}
	r, err := OpenDirectory(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if !r.nonOverlapping {
		t.Fatal("fixture files overlap; the sequential path is not exercised")
	}
	for i := uint64(1); i <= 5; i++ {
		if ok, err := r.Step(); err != nil || !ok {
			t.Fatalf("initial Step(%d) = %v, %v", i, ok, err)
		}
	}
	if ok, err := r.Step(); err != nil || ok {
		t.Fatalf("initial EOF Step = %v, %v; want false, nil", ok, err)
	}
	maintainerAppend(t, wb, 6, 6)
	maintainerAppend(t, wa, 7, 7)
	for _, want := range []uint64{6, 7} {
		if ok, err := r.Step(); err != nil || !ok {
			t.Fatalf("Step = %v, %v; want row %d", ok, err, want)
		}
		if got, err := r.GetRealtimeUsec(); err != nil || got != want {
			t.Fatalf("realtime = %d, %v; want %d", got, err, want)
		}
	}
	if ok, err := r.Step(); err != nil || ok {
		t.Fatalf("final EOF Step = %v, %v; want false, nil", ok, err)
	}
}
