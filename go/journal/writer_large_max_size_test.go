package journal

import (
	"path/filepath"
	"testing"
)

// Regular files stop at the 4 GiB append ceiling, so a larger MaxFileSize is
// clamped instead of sizing a hash table the file can never hold.
func TestRegularCreateAllowsLargeMaxFileSize(t *testing.T) {
	opts := Options{
		MachineID:   UUID{1},
		BootID:      UUID{2},
		MaxFileSize: 200 << 30,
	}
	w, err := Create(filepath.Join(t.TempDir(), "regular.journal"), opts)
	if err != nil {
		t.Fatalf("regular Create with 200 GiB MaxFileSize failed: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
}

func TestDerivedRotationSizeIsClampedForRegularFiles(t *testing.T) {
	maxBytes := uint64(3 << 40)
	rotation := deriveRotationPolicy(RotationPolicy{}, RetentionPolicy{MaxBytes: &maxBytes})
	if rotation.MaxFileSize == nil || *rotation.MaxFileSize > journalCompactSizeMax {
		t.Fatalf("derived MaxFileSize = %v, want at most %d", rotation.MaxFileSize, journalCompactSizeMax)
	}
}
