package journal

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type observedDisplayProfile struct {
	SystemdJournalProfile
}

func (observedDisplayProfile) RowOptions(map[string][][]byte) any { return "custom display" }

func TestNetdataObservedPagingSurvivesProfileReplacement(t *testing.T) {
	const usec = uint64(1755000000999999)
	dir := t.TempDir()
	write := []explorerTestEntry{
		{usec, [][]byte{[]byte("MESSAGE=first"), []byte(fmt.Sprintf("_SOURCE_REALTIME_TIMESTAMP=%d", usec))}},
		{usec + 1, [][]byte{[]byte("MESSAGE=second"), []byte(fmt.Sprintf("_SOURCE_REALTIME_TIMESTAMP=%d", usec))}},
	}
	if err := os.Rename(createExplorerRawJournal(t, write), filepath.Join(dir, "test.journal")); err != nil {
		t.Fatal(err)
	}
	base := SystemdJournalPluginCompatibleNetdataFunction()
	query := base.WithObservedTimePaging()
	query.Profile = observedDisplayProfile{}
	reply, err := query.RunDirectoryRequestJSON(dir, map[string]any{"after": usec, "before": usec})
	if err != nil {
		t.Fatal(err)
	}
	if got := reply["pagination"].(map[string]any)["column"]; got != "journal_timestamp" {
		t.Fatalf("pagination after display profile replacement = %v", got)
	}
	assertStringSlice(t, responseColumnStrings(t, reply, "MESSAGE"), []string{"second", "first"})
	assertStringSlice(t, responseColumnStrings(t, reply, "rowOptions"), []string{"custom display", "custom display"})
}

func TestNetdataObservedPagingNormalizesMissingTimeBounds(t *testing.T) {
	dir := t.TempDir()
	fn := SystemdJournalPluginCompatibleNetdataFunction().WithObservedTimePaging()
	for _, request := range []map[string]any{{}, {"after": -60}, {"before": -2}, {"after": -60, "before": -2}} {
		reply, err := fn.RunDirectoryRequestJSON(dir, request)
		if err != nil {
			t.Fatal(err)
		}
		echo := reply["_request"].(map[string]any)
		after, lower := echo["after_usec"].(uint64)
		before, upper := echo["before_usec"].(uint64)
		if !lower || !upper || after >= before {
			t.Fatalf("input %v normalized to [%v,%v]", request, echo["after_usec"], echo["before_usec"])
		}
	}
}
