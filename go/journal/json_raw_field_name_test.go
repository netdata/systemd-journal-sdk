package journal

import (
	"strings"
	"testing"
)

// RAW-policy writers store names journald rejects; the legacy JSON outputs
// keep them.
func TestJSONEntryKeepsUTF8RawFieldName(t *testing.T) {
	entry := &Entry{
		Fields:      map[string][]byte{"MESSAGE": []byte("x"), "lower": []byte("y")},
		FieldValues: map[string][][]byte{"MESSAGE": {[]byte("x")}, "lower": {[]byte("y")}},
		Payloads:    [][]byte{[]byte("MESSAGE=x"), []byte("lower=y")},
	}

	got, err := JSONEntry(entry)
	if err != nil {
		t.Fatalf("JSONEntry() error = %v", err)
	}
	if got["lower"] != "y" {
		t.Fatalf("JSONEntry()[lower] = %#v, want %q; output = %#v", got["lower"], "y", got)
	}
}

func TestFacadeJSONKeepsUTF8RawFieldName(t *testing.T) {
	entry := &Entry{
		Fields:      map[string][]byte{"MESSAGE": []byte("x"), "lower": []byte("y")},
		FieldValues: map[string][][]byte{"MESSAGE": {[]byte("x")}, "lower": {[]byte("y")}},
		Payloads:    [][]byte{[]byte("MESSAGE=x"), []byte("lower=y")},
	}
	j := &sdJournal{outputMode: "json"}
	got, err := SdJournalProcessOutput(j, entry)
	if err != nil {
		t.Fatalf("SdJournalProcessOutput() error = %v", err)
	}
	if !strings.Contains(got, `"lower":"y"`) {
		t.Fatalf("facade JSON = %s, want the lower field", got)
	}
}

func TestEncoderJSONSkipsInvalidFieldNameLikeJournalctl(t *testing.T) {
	entry := &Entry{Payloads: [][]byte{[]byte("MESSAGE=x"), []byte("lower=y")}}
	got := string(NewEntryEncoder(EntryOutputOptions{ShowAll: true}).AppendJSON(nil, entry))
	if strings.Contains(got, "lower") {
		t.Fatalf("journalctl JSON = %s, want the invalid name skipped", got)
	}
}
