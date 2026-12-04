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

// arrayLinkOverlaps reports a forward link that starts inside the current
// array, which makes the two arrays share storage. systemd requires each link
// to move forward (journal-file.c:1061).
func arrayLinkOverlaps(offset uint64, header offsetArrayHeader) bool {
	next := header.nextArrayOffset
	return next > offset && next-offset < header.object.size
}

// maxChainItems bounds the items an array chain can yield: each names a
// distinct object of at least 16 bytes. systemd bounds n_entries the same way
// at open (journal-file.c:667-671).
func maxChainItems(fileSize uint64) uint64 {
	return fileSize / objectHeaderSize
}
