package journal

import (
	"encoding/binary"
	"os"
	"path/filepath"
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

// An ENTRY_ARRAY link that starts inside the current array makes two arrays
// share storage; reading rejects it (paired with Rust
// entry_array_link_inside_current_array_is_rejected).
func TestEntryArrayLinkInsideCurrentArrayIsRejected(t *testing.T) {
	path := filepath.Join(t.TempDir(), "system.journal")
	w := maintainerWriter(t, path, 1)
	for i := uint64(1); i <= 6; i++ {
		maintainerAppend(t, w, i, i)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	head := binary.LittleEndian.Uint64(data[176:184])
	capacity := (binary.LittleEndian.Uint64(data[head+8:head+16]) - 24) / 8
	if capacity < 4 {
		t.Fatalf("head array capacity %d", capacity)
	}
	fake := head + 24 + 8*(capacity-2)
	binary.LittleEndian.PutUint64(data[head+16:head+24], fake)
	copy(data[fake:fake+8], []byte{6, 0, 0, 0, 0, 0, 0, 0})
	binary.LittleEndian.PutUint64(data[fake+8:fake+16], 32)
	binary.LittleEndian.PutUint64(data[152:160], capacity+1)
	data[16] = stateOnline
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := OpenFile(path)
	if err != nil {
		return
	}
	defer r.Close()
	for i := 0; i < 8; i++ {
		ok, err := r.Step()
		if err != nil {
			return
		}
		if !ok {
			break
		}
		if got, _ := r.GetRealtimeUsec(); got == 0 || got > 6 {
			t.Fatalf("row %d has realtime %d from shared array bytes", i, got)
		}
	}
	if err := r.loadEntryArray(); err == nil {
		t.Fatal("entry array with a link inside the current array loaded without error")
	}
}
