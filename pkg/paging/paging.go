// Package paging holds the cursor the post feeds page by.
//
// Shared rather than written twice: the mobile and web packages serve the same
// feeds to the same database, and a cursor issued by one has to be readable by
// the other. Two copies of this format would drift, and the failure would look
// like posts silently going missing.
package paging

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Cursor is the position of the last row a caller has seen.
//
// Both fields, not just the timestamp: created_at is not unique, and two posts
// written in the same millisecond would otherwise page unstably — one of them
// repeated on the next page, or skipped entirely.
type Cursor struct {
	CreatedAt time.Time
	ID        int64
}

// Encode renders a cursor for the client to hand back.
//
// Microseconds, because that is the resolution Postgres stores a timestamp at:
// rendering it any coarser would round the boundary row and page over it twice.
// The client treats this as opaque and never builds one itself, so the format
// stays ours to change.
func Encode(c Cursor) string {
	return fmt.Sprintf("%d_%d", c.CreatedAt.UnixMicro(), c.ID)
}

// Decode reads a cursor back.
//
// An unreadable cursor is an error rather than a silent first page: restarting
// the feed looks, from the outside, exactly like the duplicate-posts bug this
// whole approach exists to avoid.
func Decode(raw string) (Cursor, error) {
	micros, id, found := strings.Cut(raw, "_")
	if !found {
		return Cursor{}, fmt.Errorf("cursor %q is not <micros>_<id>", raw)
	}

	at, err := strconv.ParseInt(micros, 10, 64)
	if err != nil {
		return Cursor{}, fmt.Errorf("cursor %q has an unreadable timestamp: %w", raw, err)
	}

	rowID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return Cursor{}, fmt.Errorf("cursor %q has an unreadable id: %w", raw, err)
	}

	return Cursor{CreatedAt: time.UnixMicro(at).UTC(), ID: rowID}, nil
}

// DecodeOptional is Decode for a query parameter that may be absent. An empty
// string means "the first page", which is not an error; anything else is.
func DecodeOptional(raw string) (*Cursor, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}

	c, err := Decode(raw)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// ParseLimit reads a page size, falling back to def and refusing to go past
// max.
//
// A bad limit is not worth a 400 — there is an obvious right answer and the
// caller gets a page either way. A limit past max IS worth refusing, since it
// is the only thing standing between a caller and the unpaginated fetch this
// replaced.
func ParseLimit(raw string, def, max int) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || parsed <= 0 {
		return def
	}
	if parsed > max {
		return max
	}
	return parsed
}
