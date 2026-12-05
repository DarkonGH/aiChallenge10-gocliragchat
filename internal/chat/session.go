package chat

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Source is the persisted, compact form of a RAG hit.
type Source struct {
	Source  string  `json:"source,omitempty"`
	Section string  `json:"section,omitempty"`
	Page    int     `json:"page,omitempty"`
	ChunkID string  `json:"chunk_id,omitempty"`
	Score   float64 `json:"score,omitempty"`
}

// Record is one user/assistant exchange in a JSONL session.
type Record struct {
	Time     time.Time `json:"time"`
	Question string    `json:"question"`
	Answer   string    `json:"answer"`
	Sources  []Source  `json:"sources,omitempty"`
}

type Store struct {
	Dir string
}

func NewStore(dir string) *Store {
	return &Store{Dir: dir}
}

var sessionIDRE = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

func SafeSessionID(id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		return time.Now().Format("20060102-150405")
	}
	id = sessionIDRE.ReplaceAllString(id, "-")
	return strings.Trim(id, "-.")
}

func (s *Store) path(session string) string {
	return filepath.Join(s.Dir, SafeSessionID(session)+".jsonl")
}

func (s *Store) Append(session string, rec Record) error {
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(s.path(session), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(data, '\n')); err != nil {
		return err
	}
	return nil
}

func (s *Store) Load(session string) ([]Record, error) {
	f, err := os.Open(s.path(session))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var out []Record
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 2<<20)
	line := 0
	for sc.Scan() {
		line++
		raw := strings.TrimSpace(sc.Text())
		if raw == "" {
			continue
		}
		var rec Record
		if err := json.Unmarshal([]byte(raw), &rec); err != nil {
			return nil, fmt.Errorf("session %s:%d: %w", session, line, err)
		}
		out = append(out, rec)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
