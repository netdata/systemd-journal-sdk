package journal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLogInterleavedBootMonotonicFloor(t *testing.T) {
	bootA, bootB := UUID{0xa}, UUID{0xb}
	for _, tc := range []struct {
		name            string
		maxEntries      int
		reopen          bool
		missingTailBoot bool
	}{
		{name: "indexed active"},
		{name: "rotated", maxEntries: 1},
		{name: "reopened", maxEntries: 1, reopen: true},
		{name: "reopened without a tail boot ID", maxEntries: 1, reopen: true, missingTailBoot: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			journalDir := filepath.Join(dir, testMachineID.String())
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
			var modifiedArchive string
			if tc.reopen {
				closeLogForTest(t, log, "close interleaved log")
				if tc.missingTailBoot {
					files := journalFiles(t, journalDir)
					modifiedArchive = files[len(files)-1]
					clearTailBootIDForTest(t, modifiedArchive)
				}
				log = mustNewLogForTest(t, dir, config, "reopen interleaved log")
			}
			logInterleavedBootEntry(t, log, UUID{}, 20, 3)
			closeLogForTest(t, log, "finish interleaved log")

			files := journalFiles(t, journalDir)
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
			t.Run("stock journalctl", func(t *testing.T) {
				requireCompactJournalctl(t)
				for _, path := range files {
					// The altered archive is a recovery fixture, not SDK output.
					if path != modifiedArchive {
						verifyJournalctl(t, path)
					}
				}
			})
		})
	}
}

func clearTailBootIDForTest(t *testing.T, path string) {
	t.Helper()
	file, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	const tailBootIDOffset = 56
	var zeroBootID UUID
	if _, err := file.WriteAt(zeroBootID[:], tailBootIDOffset); err != nil {
		t.Fatal(err)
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
