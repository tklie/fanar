package server

import (
	"strings"
	"testing"
	"time"

	"fanar-app/internal/store"
)

func TestFilterPayloadsNewestFirst(t *testing.T) {
	all := []store.Payload{
		{ID: "old", Type: "log", Timestamp: time.Now().Add(-time.Hour)},
		{ID: "new", Type: "log", Timestamp: time.Now()},
	}
	got := filterPayloads(all, "", "")
	if len(got) != 2 || got[0].ID != "new" || got[1].ID != "old" {
		t.Errorf("want newest first [new old], got %+v", got)
	}
}

func TestFilterPayloadsByType(t *testing.T) {
	all := []store.Payload{
		{ID: "a", Type: "log"},
		{ID: "b", Type: "query"},
	}
	got := filterPayloads(all, "query", "")
	if len(got) != 1 || got[0].ID != "b" {
		t.Errorf("want only query payload b, got %+v", got)
	}
}

func TestFilterPayloadsBySearch(t *testing.T) {
	project := "shop"
	all := []store.Payload{
		{ID: "a", Type: "log", Label: "User Login"},
		{ID: "b", Type: "log", Content: `{"sql":"SELECT * FROM users"}`},
		{ID: "c", Type: "log", Origin: store.Origin{File: "app/Models/User.php"}},
		{ID: "d", Type: "log", Project: &project},
		{ID: "e", Type: "log", Label: "unrelated"},
	}
	got := filterPayloads(all, "", "user")
	if len(got) != 3 {
		t.Fatalf("want 3 matches for 'user', got %d: %+v", len(got), got)
	}
	if filterPayloads(all, "", "shop")[0].ID != "d" {
		t.Errorf("want project match d")
	}
}

func TestTruncateContent(t *testing.T) {
	short := store.Payload{ID: "s", Content: "short"}
	truncateContent(&short)
	if short.Content != "short" {
		t.Errorf("short content must be untouched, got %q", short.Content)
	}

	long := store.Payload{ID: "big", Content: strings.Repeat("x", truncateContentAt+500)}
	truncateContent(&long)
	if len(long.Content) > truncateContentAt+200 {
		t.Errorf("truncated content too long: %d bytes", len(long.Content))
	}
	if !strings.Contains(long.Content, `"big"`) || !strings.Contains(long.Content, "get_payload") {
		t.Errorf("truncation hint must reference the id and get_payload, got tail %q", long.Content[len(long.Content)-120:])
	}
}

func TestTruncateContentRuneBoundary(t *testing.T) {
	// Fill so a multi-byte rune straddles the cut position.
	content := strings.Repeat("x", truncateContentAt-1) + "äöü"
	p := store.Payload{ID: "u", Content: content}
	truncateContent(&p)
	if !strings.HasPrefix(p.Content, strings.Repeat("x", truncateContentAt-1)) {
		t.Fatalf("unexpected prefix")
	}
	for i, r := range p.Content {
		if r == '�' {
			t.Errorf("invalid UTF-8 at byte %d after truncation", i)
		}
	}
}
