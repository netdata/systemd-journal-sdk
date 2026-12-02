package journal

import (
	"os"
	"path/filepath"
	"sort"
)

func (l *Log) bootMonotonicFloor(bootID UUID) (uint64, bool, error) {
	if l.lastBootID == bootID {
		return l.lastMonotonic, true, nil
	}
	if isZeroUUID(l.lastBootID) {
		return 0, false, nil
	}

	// The active segment is newest. Look up only this boot's posting rather
	// than walking all its entries or keeping every observed boot in memory.
	if l.writer != nil && l.writer.header.nEntries > 0 {
		floor, found, err := l.writer.indexedBootMonotonic(bootID)
		if found || err != nil {
			return floor, found, err
		}
	}
	return l.archivedBootMonotonic(bootID)
}

func (w *Writer) indexedBootMonotonic(bootID UUID) (uint64, bool, error) {
	// Borrow the open file for the lookup. The accessor does not own it.
	accessor, _, err := newReaderAccessor(w.file, ReaderOptions{AccessMode: ReaderAccessReadAt})
	if err != nil {
		return 0, false, err
	}
	defer accessor.close()
	r := Reader{header: w.header, accessor: accessor, fileSize: accessor.size()}
	r.configureLayout()
	return r.indexedBootMonotonic(bootID)
}

func (l *Log) archivedBootMonotonic(bootID UUID) (uint64, bool, error) {
	entries, err := os.ReadDir(l.machineDir)
	if err != nil {
		return 0, false, err
	}
	var files []archivedJournalFile
	for _, entry := range entries {
		file, ok := parseArchivedJournalName(entry.Name(), l.source)
		if !ok || entry.IsDir() {
			continue
		}
		file.path = filepath.Join(l.machineDir, entry.Name())
		if file.path != l.active {
			files = append(files, file)
		}
	}
	sort.Slice(files, func(i, j int) bool {
		if files[i].headSeqnum == files[j].headSeqnum {
			return files[i].headRealtime > files[j].headRealtime
		}
		return files[i].headSeqnum > files[j].headSeqnum
	})
	for _, file := range files {
		r, err := openFileWithPolicy(file.path, ReaderOptions{AccessMode: ReaderAccessReadAt}, false, false)
		if err != nil {
			// Chain discovery also ignores historical files it cannot read.
			continue
		}
		var floor uint64
		var found bool
		if r.header.seqnumID == l.options.SeqnumID && r.header.machineID == l.options.MachineID {
			floor, found, err = r.indexedBootMonotonic(bootID)
		}
		_ = r.Close()
		if found || err != nil {
			return floor, found, err
		}
	}
	return 0, false, nil
}

func (r *Reader) indexedBootMonotonic(bootID UUID) (uint64, bool, error) {
	if r.header.nEntries == 0 {
		return 0, false, nil
	}
	if r.header.tailEntryBootID == bootID {
		return r.header.tailEntryMonotonic, true, nil
	}
	posting, err := r.cursorBootPosting(bootID.String())
	if err != nil || posting == nil {
		return 0, false, err
	}
	if err := posting.reset(r, DirectionBackward); err != nil {
		return 0, false, err
	}
	for upper := ^uint64(0); ; {
		offset, err := posting.seek(r, upper, DirectionBackward)
		if offset == 0 || err != nil {
			return 0, false, err
		}
		entry, err := r.readEntryHeaderAt(offset)
		if err != nil {
			return 0, false, err
		}
		if entry.bootID == bootID {
			return entry.monotonic, true, nil
		}
		// Older files may have indexed metadata that disagrees with ENTRY.
		upper = offset - 1
	}
}
