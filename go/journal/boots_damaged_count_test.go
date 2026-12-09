package journal

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A damaged header entry count must not size an allocation: listing boots of
// an Online file recovers the readable entries instead of panicking.
func TestListBootsSurvivesHugeHeaderEntryCount(t *testing.T) {
	path := filepath.Join(t.TempDir(), "system.journal")
	writeBootTestJournal(t, path, 0x60, true, []bootTestEntry{{0xa0, 100, 1}, {0xa0, 110, 2}})
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data[16] = stateOnline
	binary.LittleEndian.PutUint64(data[152:160], 1<<61)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := OpenFile(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer r.Close()
	boots, err := r.ListBoots()
	// The readable entries before the broken count are recovered.
	if err != nil || len(boots) != 1 || boots[0].FirstEntry != 100 || boots[0].LastEntry != 110 {
		t.Fatalf("boots=%+v err=%v; want one boot spanning 100..110", boots, err)
	}
}

// writeLinkTestJournal writes entries whose MESSAGE is message(i) and that
// all carry COMMON=all, and returns the file bytes.
func writeLinkTestJournal(t *testing.T, path string, count int, message func(int) string) []byte {
	t.Helper()
	w := maintainerWriter(t, path, 1)
	for i := 0; i < count; i++ {
		if err := w.Append(
			[]Field{StringField("MESSAGE", message(i)), StringField("COMMON", "all")},
			EntryOptions{Seqnum: uint64(i + 1), RealtimeUsec: uint64(i + 1), MonotonicUsec: uint64(i + 1)},
		); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// dataObjectOffset finds the DATA object holding payload (regular layout).
func dataObjectOffset(t *testing.T, data []byte, payload string) uint64 {
	t.Helper()
	at := bytes.Index(data, []byte(payload))
	if at < 64 || data[at-64] != 1 {
		t.Fatalf("DATA object for %q not found", payload)
	}
	return uint64(at - 64)
}

// A posting-chain link that starts inside the current array makes two
// arrays share storage. A filtered backward step links posting arrays before
// reading their slots, so without the check slot bytes pose as an array and
// a real entry is returned out of place (PR #31 review; the Rust walk rejects
// it in OffsetArray::next).
func TestPostingLinkInsideCurrentArrayIsRejected(t *testing.T) {
	path := filepath.Join(t.TempDir(), "system.journal")
	probe := writeLinkTestJournal(t, path, 2, func(i int) string { return fmt.Sprintf("row-%d", i) })
	common := dataObjectOffset(t, probe, "COMMON=all")
	head := binary.LittleEndian.Uint64(probe[common+48 : common+56])
	capacity := (binary.LittleEndian.Uint64(probe[head+8:head+16]) - 24) / 8
	if capacity < 4 {
		t.Fatalf("posting array capacity %d", capacity)
	}
	// Fill the inline slot and the first posting array exactly.
	data := writeLinkTestJournal(t, path, int(capacity)+1, func(i int) string { return fmt.Sprintf("row-%d", i) })
	common = dataObjectOffset(t, data, "COMMON=all")
	head = binary.LittleEndian.Uint64(data[common+48 : common+56])
	// A fake one-slot ENTRY_ARRAY over slots capacity-4..capacity-2; its
	// slot is the real last entry.
	fake := head + 24 + 8*(capacity-4)
	binary.LittleEndian.PutUint64(data[head+16:head+24], fake)
	copy(data[fake:fake+8], []byte{6, 0, 0, 0, 0, 0, 0, 0})
	binary.LittleEndian.PutUint64(data[fake+8:fake+16], 32)
	binary.LittleEndian.PutUint64(data[fake+16:fake+24], 0)
	// One more posting than the inline slot and the array hold.
	nEntries := binary.LittleEndian.Uint64(data[common+56 : common+64])
	binary.LittleEndian.PutUint64(data[common+56:common+64], nEntries+1)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := OpenFile(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer r.Close()
	r.AddMatch([]byte("COMMON=all"))
	r.SeekTail()
	ok, err := r.StepBack()
	if !errors.Is(err, errCorruptObject) {
		got, _ := r.GetRealtimeUsec()
		t.Fatalf("StepBack = %v, %v (realtime %d); want errCorruptObject", ok, err, got)
	}
}

// An acyclic backward ENTRY_ARRAY link stays readable (SOW-0159), but one
// whose target extends over the current array shares its storage and is
// rejected (paired with Rust
// backward_entry_array_link_over_current_array_is_rejected).
func TestBackwardEntryArrayLinkOverCurrentArrayIsRejected(t *testing.T) {
	path := filepath.Join(t.TempDir(), "system.journal")
	marker := "MESSAGE=" + strings.Repeat("m", 64)
	data := writeLinkTestJournal(t, path, 6, func(i int) string {
		if i == 0 {
			return strings.TrimPrefix(marker, "MESSAGE=")
		}
		return fmt.Sprintf("row-%d", i)
	})
	last, beforeLast := binary.LittleEndian.Uint64(data[176:184]), uint64(0)
	for next := binary.LittleEndian.Uint64(data[last+16 : last+24]); next != 0; next = binary.LittleEndian.Uint64(data[last+16 : last+24]) {
		beforeLast += (binary.LittleEndian.Uint64(data[last+8:last+16]) - 24) / 8
		last = next
	}
	nEntries := binary.LittleEndian.Uint64(data[152:160])
	// Shrink the last array to its used slots, so the walk leaves it through
	// its link.
	binary.LittleEndian.PutUint64(data[last+8:last+16], 24+8*(nEntries-beforeLast))
	payload := uint64(bytes.Index(data, []byte(marker)))
	fake := (payload + 7) &^ 7
	if fake+32 > payload+uint64(len(marker)) || fake >= last {
		t.Fatalf("fake array at %d does not fit", fake)
	}
	// The fake array reaches past the last real array; its one slot names
	// the real last entry, so only the overlap check can reject it.
	lastEntry := binary.LittleEndian.Uint64(data[last+24+8*(nEntries-beforeLast-1):])
	copy(data[fake:fake+8], []byte{6, 0, 0, 0, 0, 0, 0, 0})
	binary.LittleEndian.PutUint64(data[fake+8:fake+16], last-fake+32)
	binary.LittleEndian.PutUint64(data[fake+16:fake+24], 0)
	binary.LittleEndian.PutUint64(data[fake+24:fake+32], lastEntry)
	binary.LittleEndian.PutUint64(data[last+16:last+24], fake)
	binary.LittleEndian.PutUint64(data[152:160], nEntries+1)
	data[16] = stateOnline
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := OpenFile(path)
	if err == nil {
		r.Close()
	}
	if !errors.Is(err, errCorruptObject) {
		t.Fatalf("open = %v; want errCorruptObject", err)
	}
}

// A link the walk never follows (no items remain) is not checked, as in Rust
// and systemd's walk by n_entries: a damaged unused terminal link does not
// make the file unreadable (PR #31 review).
func TestUnusedEntryArrayLinkIsNotChecked(t *testing.T) {
	path := filepath.Join(t.TempDir(), "system.journal")
	data := writeLinkTestJournal(t, path, 6, func(i int) string { return fmt.Sprintf("row-%d", i) })
	last := binary.LittleEndian.Uint64(data[176:184])
	for next := binary.LittleEndian.Uint64(data[last+16 : last+24]); next != 0; next = binary.LittleEndian.Uint64(data[last+16 : last+24]) {
		last = next
	}
	binary.LittleEndian.PutUint64(data[last+16:last+24], last+24)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := OpenFile(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer r.Close()
	rows := 0
	for {
		ok, err := r.Step()
		if err != nil {
			t.Fatalf("row %d: %v", rows, err)
		}
		if !ok {
			break
		}
		rows++
	}
	if rows != 6 {
		t.Fatalf("read %d rows, want 6", rows)
	}
}
