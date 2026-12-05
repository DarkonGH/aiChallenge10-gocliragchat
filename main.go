package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/DarkonGH/aiChallenge10-gocliragchat/internal/chat"
	"github.com/DarkonGH/aiChallenge10-gocliragchat/internal/llm"
	"github.com/DarkonGH/aiChallenge10-gocliragchat/internal/rag"
	"github.com/DarkonGH/aiChallenge10-gocliragchat/internal/readline"
)

func defaultIndex() string {
	if p := strings.TrimSpace(os.Getenv("RAG_INDEX")); p != "" {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join("data", "accumul-structural.json")
	}
	return filepath.Join(home, ".local", "share", "goagent", "rag", "accumul-structural.json")
}

func defaultDataDir() string {
	if p := strings.TrimSpace(os.Getenv("GOCLIRAGCHAT_DATA")); p != "" {
		return p
	}
	if p := strings.TrimSpace(os.Getenv("XDG_DATA_HOME")); p != "" {
		return filepath.Join(p, "gocliragchat", "sessions")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join("data", "sessions")
	}
	return filepath.Join(home, ".local", "share", "gocliragchat", "sessions")
}

func main() {
	log.SetFlags(0)
	indexPath := flag.String("index", defaultIndex(), "путь к JSON-индексу")
	session := flag.String("session", time.Now().Format("20060102-150405"), "имя сессии")
	dataDir := flag.String("data", defaultDataDir(), "каталог сессий")
	model := flag.String("model", os.Getenv("LLM_MODEL"), "модель для ответа и rewrite")
	topK := flag.Int("top-k", chat.DefaultTopK, "сколько чанков передать в контекст")
	topBefore := flag.Int("top-before", chat.DefaultTopBefore, "сколько кандидатов взять до фильтра")
	minScore := flag.Float64("min-score", chat.DefaultMinScore, "минимальный cosine для чанка")
	maxHistory := flag.Int("max-history", chat.DefaultMaxHistory, "сколько прошлых обменов учитывать")
	maxTokens := flag.Int("max-tokens", 4096, "лимит токенов ответа LLM")
	script := flag.String("script", "", "файл с вопросами: по одному в строке")
	flag.Parse()

	if strings.TrimSpace(*model) == "" {
		log.Fatal("gocliragchat: нужен -model или LLM_MODEL")
	}

	idx, err := rag.Load(*indexPath)
	if err != nil {
		log.Fatalf("gocliragchat: индекс: %v", err)
	}
	if idx == nil {
		log.Fatalf("gocliragchat: индекс не найден: %s", *indexPath)
	}

	client := llm.NewChatClient()
	if !client.Configured() {
		log.Fatal("gocliragchat: нужны LLM_BASE_URL и OPENAI_API_KEY")
	}
	client.SetMaxTokens(*maxTokens)

	store := chat.NewStore(*dataDir)
	c := chat.New(client, *model, idx, store, *session, chat.Options{
		TopK:       *topK,
		TopBefore:  *topBefore,
		MinScore:   *minScore,
		MaxHistory: *maxHistory,
	})
	if err := c.LoadHistory(); err != nil {
		log.Fatalf("gocliragchat: история: %v", err)
	}

	fmt.Printf("gocliragchat · сессия %s\n", c.Session)
	fmt.Printf("индекс: %s · чанков: %d\n", *indexPath, len(idx.Chunks))
	fmt.Printf("история: %d обменов · модель: %s\n", len(c.History), *model)
	fmt.Println("команды: /new, /history, /sources, /help, /exit")
	fmt.Println()

	ctx := context.Background()
	if *script != "" {
		runScript(ctx, c, *script)
		return
	}
	runREPL(ctx, c)
}

func runREPL(ctx context.Context, c *chat.Chat) {
	ed := readline.NewLineEditor(stdinIsTTY(), readlineHistoryPath())
	for {
		line, err := ed.Read("gocliragchat> ")
		if err == io.EOF {
			fmt.Println()
			return
		}
		if err != nil {
			fmt.Println("ошибка ввода:", err)
			return
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "/") {
			if handleCommand(c, line) {
				return
			}
			continue
		}
		ask(ctx, c, line)
	}
}

func stdinIsTTY() bool {
	fi, err := os.Stdin.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func readlineHistoryPath() string {
	return filepath.Join(filepath.Dir(defaultDataDir()), "readline_history")
}

func runScript(ctx context.Context, c *chat.Chat, path string) {
	f, err := os.Open(path)
	if err != nil {
		log.Fatalf("gocliragchat: script: %v", err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 2<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "/") {
			if handleCommand(c, line) {
				return
			}
			continue
		}
		fmt.Printf("gocliragchat> %s\n", line)
		ask(ctx, c, line)
	}
	if err := sc.Err(); err != nil {
		log.Fatalf("gocliragchat: script: %v", err)
	}
}

func ask(ctx context.Context, c *chat.Chat, question string) {
	start := time.Now()
	ans, err := c.Ask(ctx, question)
	if err != nil {
		fmt.Println("ошибка:", err)
		fmt.Println()
		return
	}
	fmt.Println(ans.Text)
	fmt.Printf("· %.2f s\n\n", time.Since(start).Seconds())
}

func handleCommand(c *chat.Chat, line string) bool {
	fields := strings.Fields(line)
	cmd := fields[0]
	switch cmd {
	case "/exit", "/quit":
		return true
	case "/help":
		fmt.Println("/new [id]  — новая сессия")
		fmt.Println("/history   — история текущей сессии")
		fmt.Println("/memory    — цель, ограничения, что уточнено")
		fmt.Println("/sources   — источники последнего ответа")
		fmt.Println("/exit      — выход")
	case "/new":
		id := time.Now().Format("20060102-150405")
		if len(fields) > 1 {
			id = fields[1]
		}
		c.NewSession(id)
		fmt.Printf("новая сессия: %s\n\n", c.Session)
	case "/history":
		if len(c.History) == 0 {
			fmt.Println("история пуста")
			fmt.Println()
			return false
		}
		for i, rec := range c.History {
			fmt.Printf("[%d] %s\n", i+1, rec.Time.Format("15:04:05"))
			fmt.Printf("    Q: %s\n", rec.Question)
			fmt.Printf("    A: %s\n", oneLine(rec.Answer, 240))
		}
		fmt.Println()
	case "/memory":
		if c.Memory == nil || c.Memory.Empty() {
			fmt.Println("память задачи пуста")
			fmt.Println()
			return false
		}
		fmt.Println(c.Memory.Prompt())
		fmt.Println()
	case "/sources":
		if len(c.History) == 0 || len(c.History[len(c.History)-1].Sources) == 0 {
			fmt.Println("Источники: нет подтверждающих фрагментов")
			fmt.Println()
			return false
		}
		fmt.Println(chat.FormatSources(c.History[len(c.History)-1].Sources))
		fmt.Println()
	default:
		fmt.Printf("неизвестная команда: %s (см. /help)\n\n", cmd)
	}
	return false
}

func oneLine(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
