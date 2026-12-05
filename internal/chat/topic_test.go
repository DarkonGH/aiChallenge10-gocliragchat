package chat

import (
	"strings"
	"testing"

	"github.com/DarkonGH/aiChallenge10-gocliragchat/internal/rag"
)

func TestTopicFilterKeepsPreviousTopic(t *testing.T) {
	hits := []rag.Hit{
		{ChunkID: "lead", Text: "Свинцово-кислотный аккумулятор: замерзание электролита при холоде."},
		{ChunkID: "li", Text: "Литиевые батареи: не заряжать при температуре ниже 0."},
	}
	got := topicFilter(hits, "Расскажи про лифер и литиевые аккумуляторы", 1)
	if len(got) != 1 || got[0].ChunkID != "li" {
		t.Fatalf("topicFilter = %+v", got)
	}
}

func TestStripSourceBlock(t *testing.T) {
	in := "Ответ.\n\nИсточники:\n[1] chunk x"
	if got := stripSourceBlock(in); strings.Contains(got, "Источники") {
		t.Fatalf("stripSourceBlock = %q", got)
	}
}
