package journal_test

import "github.com/netdata/systemd-journal-sdk/go/journal"

// Existing callers can construct an ExplorerRow with a three-value literal.
var _ = journal.ExplorerRow{1, "cursor", nil}
