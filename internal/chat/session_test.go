package chat

import (
	"testing"
	"time"
)

func TestStoreAppendLoad(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)
	rec := Record{
		Time:     time.Now(),
		Question: "q1",
		Answer:   "a1",
		Sources:  []Source{{Source: "pdf", Page: 1, ChunkID: "c1"}},
	}
	if err := store.Append("s1", rec); err != nil {
		t.Fatal(err)
	}
	got, err := store.Load("s1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Question != "q1" || got[0].Sources[0].ChunkID != "c1" {
		t.Fatalf("unexpected records: %+v", got)
	}
}

func TestSafeSessionID(t *testing.T) {
	if got := SafeSessionID("../../etc/passwd"); got != "etc-passwd" {
		t.Fatalf("SafeSessionID = %q", got)
	}
	if got := SafeSessionID("day 25 / demo"); got != "day-25-demo" {
		t.Fatalf("SafeSessionID = %q", got)
	}
}

func TestFormatSourcesEmpty(t *testing.T) {
	if got := FormatSources(nil); got != "Источники: нет подтверждающих фрагментов" {
		t.Fatalf("FormatSources = %q", got)
	}
}
