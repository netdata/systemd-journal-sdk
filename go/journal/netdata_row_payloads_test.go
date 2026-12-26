package journal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const rowPayloadsTestTime = uint64(1_700_000_000_000_000)

// writeRowPayloadsTestJournal writes one row per offset, in microseconds, and
// names each row after its file and its offset.
func writeRowPayloadsTestJournal(t testing.TB, path string, offsets ...uint64) {
	t.Helper()
	writeRowPayloadsTestJournalWithOptions(t, path, testOptions(), offsets...)
}

func writeRowPayloadsTestJournalWithOptions(t testing.TB, path string, options Options, offsets ...uint64) {
	t.Helper()
	writer, err := Create(path, options)
	if err != nil {
		t.Fatal(err)
	}
	for _, offset := range offsets {
		if err := writer.Append([]Field{
			StringField("MESSAGE", rowPayloadsTestMessage(path, offset)),
		}, EntryOptions{
			RealtimeUsec: rowPayloadsTestTime + offset, RealtimeUsecSet: true,
			MonotonicUsec: offset, MonotonicUsecSet: true,
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
}

func rowPayloadsTestMessage(path string, offset uint64) string {
	return fmt.Sprintf("%s-%d", strings.TrimSuffix(filepath.Base(path), ".journal"), offset)
}

// recordRowReaders records the files that are opened for the page's rows. It
// reports a reader that is still open when the next file is opened, and one
// that loaded the entry array, which takes time in proportion to the entries.
func recordRowReaders(t *testing.T, beforeOpen func(path string)) (opened *[]string, requireClosed func()) {
	t.Helper()
	opened = new([]string)
	var readers []*Reader
	requireClosed = func() {
		t.Helper()
		for i, reader := range readers {
			if reader.accessor != nil {
				t.Errorf("the reader of open %d is still open", i+1)
			}
		}
	}
	original := openRowReader
	t.Cleanup(func() { openRowReader = original })
	openRowReader = func(path string, options ReaderOptions) (*Reader, error) {
		requireClosed()
		beforeOpen(path)
		*opened = append(*opened, filepath.Base(path))
		reader, err := original(path, options)
		if err == nil {
			readers = append(readers, reader)
			if reader.entryOffsets != nil {
				t.Errorf("%s was opened with its entry array", filepath.Base(path))
			}
		}
		return reader, err
	}
	return opened, requireClosed
}

func rowPayloadsTestRequest(last int) map[string]any {
	return map[string]any{
		"after": float64(1_700_000_000), "before": float64(1_700_000_001), "last": float64(last),
	}
}

func TestNetdataRowsOfAFileShareOneReader(t *testing.T) {
	dir := t.TempDir()
	// The rows of a and b alternate. Only two rows of c are on the page.
	writeRowPayloadsTestJournal(t, filepath.Join(dir, "a.journal"), 20, 22, 24, 26)
	writeRowPayloadsTestJournal(t, filepath.Join(dir, "b.journal"), 21, 23, 25, 27)
	writeRowPayloadsTestJournal(t, filepath.Join(dir, "c.journal"), 1, 2, 3, 4, 5)
	writeRowPayloadsTestJournal(t, filepath.Join(dir, "d.journal"), 0)
	opened, requireClosed := recordRowReaders(t, func(string) {})

	response := runNetdataContractRequest(t, dir, rowPayloadsTestRequest(10))

	requireClosed()
	assertStringSlice(t, responseColumnStrings(t, response, "MESSAGE"),
		[]string{"b-27", "a-26", "b-25", "a-24", "b-23", "a-22", "b-21", "a-20", "c-5", "c-4"})
	assertStringSlice(t, *opened, []string{"b.journal", "a.journal", "c.journal"})
	if response["partial"] != false {
		t.Fatalf("partial = %v, want false", response["partial"])
	}
}

func TestNetdataRowsAfterTheClockWasSetBack(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.journal")
	// Journald files can have such times. A search by time misses entries.
	times := []uint64{50, 60, 10, 20, 70, 30, 40}
	writer, err := Create(path, testOptions())
	if err != nil {
		t.Fatal(err)
	}
	for i, offset := range times {
		if err := writer.Append([]Field{
			StringField("MESSAGE", rowPayloadsTestMessage(path, offset)),
		}, EntryOptions{
			RealtimeUsec: rowPayloadsTestTime + offset, RealtimeUsecSet: true,
			MonotonicUsec: uint64(i + 1), MonotonicUsecSet: true,
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	response := runNetdataContractRequest(t, dir, rowPayloadsTestRequest(10))

	messages := responseColumnStrings(t, response, "MESSAGE")
	for i, timestamp := range responseColumnUint64s(t, response, "timestamp") {
		if want := rowPayloadsTestMessage(path, timestamp-rowPayloadsTestTime); messages[i] != want {
			t.Errorf("row %d has the fields of %s, want %s", i, messages[i], want)
		}
	}
	if len(messages) != len(times) || response["partial"] != false {
		t.Fatalf("%d rows, partial = %v, want %d rows, not partial", len(messages), response["partial"], len(times))
	}
}

func TestNetdataRowsOfAChangedFileAreReported(t *testing.T) {
	tests := map[string]struct {
		change func(t *testing.T, path string)
		reason string
	}{
		"replaced by a rotation": {
			change: func(t *testing.T, path string) {
				if err := os.Rename(path, path+".old"); err != nil {
					t.Fatal(err)
				}
				options := testOptions()
				options.FileID[0]++
				options.Compact = !options.Compact // other offsets
				writeRowPayloadsTestJournalWithOptions(t, path, options, 100, 101)
			},
			reason: "selected row is no longer available",
		},
		"replaced by other entries at the same offsets": {
			change: func(t *testing.T, path string) {
				if err := os.Rename(path, path+".old"); err != nil {
					t.Fatal(err)
				}
				writeRowPayloadsTestJournal(t, path, 100, 101)
			},
			reason: "selected row is no longer available",
		},
		"deleted by retention": {
			change: func(t *testing.T, path string) {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			},
			reason: "a.journal: ",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeRowPayloadsTestJournal(t, filepath.Join(dir, "a.journal"), 10, 12)
			writeRowPayloadsTestJournal(t, filepath.Join(dir, "b.journal"), 11)
			opened, requireClosed := recordRowReaders(t, func(path string) {
				if filepath.Base(path) == "a.journal" {
					test.change(t, path)
				}
			})

			response := runNetdataContractRequest(t, dir, rowPayloadsTestRequest(10))

			requireClosed()
			assertStringSlice(t, *opened, []string{"a.journal", "b.journal"})
			// The rows stay on the page, but without the fields of other entries.
			var messages []string
			column := responseColumnIndex(t, response, "MESSAGE")
			for _, row := range anySlice(t, response["data"]) {
				messages = append(messages, fmt.Sprint(anySlice(t, row)[column]))
			}
			assertStringSlice(t, messages, []string{"<nil>", "b-11", "<nil>"})
			assertUint64Slice(t, responseColumnUint64s(t, response, "timestamp"),
				[]uint64{rowPayloadsTestTime + 12, rowPayloadsTestTime + 11, rowPayloadsTestTime + 10})
			if response["partial"] != true {
				t.Fatalf("partial = %v, want true", response["partial"])
			}
			fileErrors, _ := anyMap(t, response["_journal_files"])["errors"].([]string)
			if len(fileErrors) != 2 {
				t.Fatalf("file errors = %q, want one for each row of a.journal", fileErrors)
			}
			for i, offset := range []uint64{12, 10} { // in the order of the rows
				if cursorTime := fmt.Sprintf(";t=%x;", rowPayloadsTestTime+offset); !strings.Contains(fileErrors[i], cursorTime) ||
					!strings.Contains(fileErrors[i], test.reason) {
					t.Errorf("file error %d = %q, want %q and %q", i, fileErrors[i], cursorTime, test.reason)
				}
			}
		})
	}
}
