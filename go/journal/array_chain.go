package journal

type arrayHeaderReader interface {
	readOffsetArrayHeader(uint64) (offsetArrayHeader, uint64, error)
}

// Exceptional links need history, but only already visited headers are relevant.
func rejectArrayRevisit(reader arrayHeaderReader, head, current, next uint64, cycleErr error) error {
	var chain chainGuard
	for offset := head; offset != 0; {
		if offset == next {
			return cycleErr
		}
		if offset == current {
			return nil
		}
		header, _, err := reader.readOffsetArrayHeader(offset)
		if err != nil {
			return err
		}
		if !chain.advance(offset, header.nextArrayOffset, false) {
			return cycleErr
		}
		offset = header.nextArrayOffset
	}
	return cycleErr
}

// followArrayLink checks the link out of the array at offset when the walk
// will follow it (more items remain), and returns the new forward high-water
// mark. A link into the current array, or to an earlier array that extends
// over it, makes two arrays share storage; systemd rejects every link that
// does not move forward (journal-file.c:1061), while acyclic backward links
// stay readable here (SOW-0159). An unused link is not checked, as in Rust.
func followArrayLink(reader arrayHeaderReader, head, offset uint64, header offsetArrayHeader, highest, remaining uint64) (uint64, error) {
	next := header.nextArrayOffset
	if remaining == 0 || next == 0 {
		return highest, nil
	}
	if next > offset && next-offset < header.object.size {
		return highest, errCorruptObject
	}
	if next > highest {
		return next, nil
	}
	if err := rejectArrayRevisit(reader, head, offset, next, errCorruptObject); err != nil {
		return highest, err
	}
	if next < offset {
		// An unreadable target is left to the walk's own error handling.
		if target, _, err := reader.readOffsetArrayHeader(next); err == nil && offset-next < target.object.size {
			return highest, errCorruptObject
		}
	}
	return highest, nil
}

// maxChainItems bounds the items an array chain can yield: each names a
// distinct object of at least 16 bytes. systemd bounds n_entries the same way
// at open (journal-file.c:667-671).
func maxChainItems(fileSize uint64) uint64 {
	return fileSize / objectHeaderSize
}
