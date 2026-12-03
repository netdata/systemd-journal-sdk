package journal

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// A damaged header entry count must not size an allocation: listing boots of
// an Online file returns, with an error or a result, instead of panicking.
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
		return
	}
	defer r.Close()
	_, _ = r.ListBoots()
}
