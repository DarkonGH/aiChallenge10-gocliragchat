package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/DarkonGH/aiChallenge10-gocliragchat/internal/chat"
	"github.com/DarkonGH/aiChallenge10-gocliragchat/internal/llm"
	"github.com/DarkonGH/aiChallenge10-gocliragchat/internal/rag"
)

type target struct {
	Index    int    `json:"index"`
	Expected string `json:"expected"`
}

type scenario struct {
	Name    string   `json:"name"`
	Topic   string   `json:"topic"`
	Turns   []string `json:"turns"`
	Targets []target `json:"targets"`
}

type result struct {
	Scenario         string   `json:"scenario"`
	Turn             int      `json:"turn"`
	Question         string   `json:"question"`
	SearchQuery      string   `json:"search_query"`
	Expected         string   `json:"expected"`
	OriginalHit      bool     `json:"original_hit"`
	ReconstructedHit bool     `json:"reconstructed_hit"`
	OriginalChunks   []string `json:"original_chunks"`
	ReconstructedIDs []string `json:"reconstructed_chunks"`
	SourceCount      int      `json:"source_count"`
	AnswerHasSources bool     `json:"answer_has_sources"`
	Answer           string   `json:"answer"`
}

func main() {
	log.SetFlags(0)
	indexPath := flag.String("index", defaultIndex(), "путь к JSON-индексу")
	scenarioPath := flag.String("scenario", "testdata/day25-scenarios.json", "сценарии")
	outPath := flag.String("out", "/tmp/day25-audit.json", "JSON-отчёт")
	model := flag.String("model", os.Getenv("LLM_MODEL"), "модель")
	topK := flag.Int("top-k", 5, "top-k")
	topBefore := flag.Int("top-before", 50, "кандидатов")
	minScore := flag.Float64("min-score", 0.60, "порог cosine")
	flag.Parse()

	idx, err := rag.Load(*indexPath)
	if err != nil || idx == nil {
		log.Fatalf("audit: индекс: %v", err)
	}
	client := llm.NewChatClient()
	if !client.Configured() {
		log.Fatal("audit: нужны LLM_BASE_URL и OPENAI_API_KEY")
	}
	if *model == "" {
		log.Fatal("audit: нужен LLM_MODEL")
	}

	var scenarios []scenario
	data, err := os.ReadFile(*scenarioPath)
	if err != nil {
		log.Fatal(err)
	}
	if err := json.Unmarshal(data, &scenarios); err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	var all []result
	for _, sc := range scenarios {
		storeDir, err := os.MkdirTemp("", "day25-audit-*")
		if err != nil {
			log.Fatal(err)
		}
		defer os.RemoveAll(storeDir)
		c := chat.New(client, *model, idx, chat.NewStore(storeDir), sc.Name, chat.Options{
			TopK: *topK, TopBefore: *topBefore, MinScore: *minScore,
		})
		byTurn := map[int]target{}
		for _, t := range sc.Targets {
			byTurn[t.Index] = t
		}
		for i, q := range sc.Turns {
			t, isTarget := byTurn[i]
			var orig []rag.Hit
			if isTarget {
				orig, _, err = rag.SearchHybridFiltered(ctx, idx, q, *topBefore, *topK, *minScore)
				if err != nil {
					log.Fatal(err)
				}
			}
			ans, err := c.Ask(ctx, q)
			if err != nil {
				log.Fatalf("%s turn %d: %v", sc.Name, i, err)
			}
			if !isTarget {
				continue
			}
			res := result{
				Scenario:         sc.Name,
				Turn:             i,
				Question:         q,
				SearchQuery:      c.LastSearchQuery,
				Expected:         t.Expected,
				OriginalHit:      hasChunk(orig, t.Expected),
				ReconstructedHit: hasChunk(c.LastHits, t.Expected),
				OriginalChunks:   chunkIDs(orig),
				ReconstructedIDs: chunkIDs(c.LastHits),
				SourceCount:      len(ans.Sources),
				AnswerHasSources: strings.Contains(ans.Text, "Источники:"),
				Answer:           ans.Text,
			}
			all = append(all, res)
			fmt.Printf("%s turn %d: orig=%v restored=%v sources=%d query=%q\n",
				sc.Name, i, res.OriginalHit, res.ReconstructedHit, res.SourceCount, res.SearchQuery)
		}
	}

	if err := os.MkdirAll(filepath.Dir(*outPath), 0o755); err != nil {
		log.Fatal(err)
	}
	raw, _ := json.MarshalIndent(all, "", "  ")
	if err := os.WriteFile(*outPath, raw, 0o644); err != nil {
		log.Fatal(err)
	}

	orig, rec, withSources := 0, 0, 0
	for _, r := range all {
		if r.OriginalHit {
			orig++
		}
		if r.ReconstructedHit {
			rec++
		}
		if r.AnswerHasSources && r.SourceCount > 0 {
			withSources++
		}
	}
	fmt.Println()
	fmt.Printf("вопросов: %d\n", len(all))
	fmt.Printf("исходная фраза: нужный чанк %d/%d\n", orig, len(all))
	fmt.Printf("восстановленный вопрос: нужный чанк %d/%d\n", rec, len(all))
	fmt.Printf("ответы с источниками: %d/%d\n", withSources, len(all))
	fmt.Printf("отчёт: %s\n", *outPath)
}

func hasChunk(hits []rag.Hit, suffix string) bool {
	for _, h := range hits {
		if strings.HasSuffix(h.ChunkID, suffix) {
			return true
		}
	}
	return false
}

func chunkIDs(hits []rag.Hit) []string {
	out := make([]string, 0, len(hits))
	for _, h := range hits {
		out = append(out, h.ChunkID)
	}
	return out
}

func defaultIndex() string {
	if p := strings.TrimSpace(os.Getenv("RAG_INDEX")); p != "" {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "goagent", "rag", "accumul-structural.json")
}
