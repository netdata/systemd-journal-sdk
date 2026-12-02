package journal

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestLogInterleavedBootMonotonicFloor(t *testing.T) {
	bootA, bootB := UUID{0xa}, UUID{0xb}
	for _, tc := range []struct {
		name       string
		maxEntries int
		reopen     bool
	}{
		{name: "indexed active"},
		{name: "rotated", maxEntries: 1},
		{name: "reopened", maxEntries: 1, reopen: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			config := LogConfig{
				Source:        "system",
				Options:       Options{MachineID: testMachineID, BootID: bootA, Compact: true},
				RootRetention: true, StrictSystemdNaming: true,
			}
			if tc.maxEntries != 0 {
				config.RotationPolicy = RotationPolicy{}.WithMaxEntries(tc.maxEntries)
			}
			log := mustNewLogForTest(t, dir, config, "start interleaved log")
			logInterleavedBootEntry(t, log, bootA, 100, 1)
			logInterleavedBootEntry(t, log, bootB, 1, 2)
			if tc.reopen {
				closeLogForTest(t, log, "close interleaved log")
				log = mustNewLogForTest(t, dir, config, "reopen interleaved log")
			}
			logInterleavedBootEntry(t, log, UUID{}, 20, 3)
			closeLogForTest(t, log, "finish interleaved log")

			files := journalFiles(t, filepath.Join(dir, testMachineID.String()))
			if _, err := exec.LookPath("journalctl"); err == nil {
				for _, path := range files {
					verifyJournalctl(t, path)
				}
			}
			r, err := OpenFile(files[len(files)-1])
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			offset, err := r.cursorMonotonicOffset(nil, bootA.String(), 101, DirectionForward)
			if err != nil || offset == 0 {
				t.Fatalf("seek boot A at 101 = (%d, %v), want third entry", offset, err)
			}
			entry, err := r.readEntryHeaderAt(offset)
			if err != nil {
				t.Fatal(err)
			}
			if entry.seqnum != 3 || entry.monotonic != 101 || entry.bootID != bootA {
				t.Fatalf("seek returned seqnum=%d clock=%d boot=%s", entry.seqnum, entry.monotonic, entry.bootID)
			}
		})
	}
}

func logInterleavedBootEntry(t *testing.T, log *Log, boot UUID, mono, sequence uint64) {
	t.Helper()
	if err := log.Append([]Field{StringField("MESSAGE", "boot ordering")}, EntryOptions{
		BootID: boot, MonotonicUsec: mono, RealtimeUsec: 1_700_003_100_000_000 + sequence,
	}); err != nil {
		t.Fatal(err)
	}
}
