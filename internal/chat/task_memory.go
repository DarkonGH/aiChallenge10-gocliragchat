package chat

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// TaskMemory is the Week-3 working-memory card for one chat session: the goal,
// explicit constraints, and what has already been clarified. It is deliberately
// small and independent from the dialogue log: the goal must survive even when
// old Q/A turns fall out of the prompt window.
type TaskMemory struct {
	Goal        string    `json:"goal,omitempty"`
	Constraints []string  `json:"constraints,omitempty"`
	Clarified   []string  `json:"clarified,omitempty"`
	UpdatedAt   time.Time `json:"updated_at,omitempty"`
}

const (
	maxConstraints = 6
	maxClarified   = 8
)

func (m *TaskMemory) Empty() bool {
	return m == nil || (m.Goal == "" && len(m.Constraints) == 0 && len(m.Clarified) == 0)
}

func (m *TaskMemory) Prompt() string {
	if m.Empty() {
		return ""
	}
	var b strings.Builder
	b.WriteString("Память задачи (Week 3):\n")
	if m.Goal != "" {
		b.WriteString("Цель: ")
		b.WriteString(m.Goal)
		b.WriteByte('\n')
	}
	if len(m.Constraints) > 0 {
		b.WriteString("Ограничения:\n")
		for _, c := range m.Constraints {
			b.WriteString("- ")
			b.WriteString(c)
			b.WriteByte('\n')
		}
	}
	if len(m.Clarified) > 0 {
		b.WriteString("Уже уточнено:\n")
		for _, c := range m.Clarified {
			b.WriteString("- ")
			b.WriteString(c)
			b.WriteByte('\n')
		}
	}
	return strings.TrimSpace(b.String())
}

func (s *Store) memoryPath(session string) string {
	return filepath.Join(s.Dir, SafeSessionID(session)+".task.json")
}

func (s *Store) LoadTaskMemory(session string) (*TaskMemory, error) {
	var m TaskMemory
	b, err := os.ReadFile(s.memoryPath(session))
	if os.IsNotExist(err) {
		return &TaskMemory{}, nil
	}
	if err != nil {
		return nil, err
	}
	if len(strings.TrimSpace(string(b))) == 0 {
		return &TaskMemory{}, nil
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

func (s *Store) SaveTaskMemory(session string, m *TaskMemory) error {
	if m == nil {
		return nil
	}
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	m.UpdatedAt = time.Now()
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	tmp := s.memoryPath(session) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.memoryPath(session))
}

// Update merges one exchange into the task memory. The goal is set once and is
// never overwritten by follow-ups; constraints and clarified topics are capped.
func (m *TaskMemory) Update(question, answer string) {
	if m == nil {
		return
	}
	question = strings.TrimSpace(question)
	if question == "" {
		return
	}
	if m.Goal == "" {
		m.Goal = question
	}
	if constraint, ok := extractConstraint(question); ok {
		m.Constraints = appendUnique(m.Constraints, constraint, maxConstraints)
	}
	clarified := question
	if a := firstSentence(answer); a != "" && !strings.HasPrefix(strings.ToLower(a), "не знаю") {
		clarified += " → " + a
	}
	m.Clarified = appendUnique(m.Clarified, clarified, maxClarified)
}

func extractConstraint(q string) (string, bool) {
	low := strings.ToLower(q)
	markers := []string{"не рассматривай", "не надо", "не нужно", "только", "без ", "кроме ", "исключи"}
	for _, marker := range markers {
		if strings.Contains(low, marker) {
			return trim(q, 180), true
		}
	}
	return "", false
}

func appendUnique(list []string, value string, cap int) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		return list
	}
	for _, old := range list {
		if old == value {
			return list
		}
	}
	list = append(list, value)
	if len(list) > cap {
		list = list[len(list)-cap:]
	}
	return list
}

func firstSentence(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	if idx := strings.IndexAny(s, ".!?"); idx >= 0 {
		s = s[:idx]
	}
	return trim(s, 160)
}
