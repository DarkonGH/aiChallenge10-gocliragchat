package chat

import (
	"strings"
	"testing"
)

func TestTaskMemoryGoalAndConstraint(t *testing.T) {
	var m TaskMemory
	m.Update("Хочу понять, подходит ли лифер для лодки.", "Ответ.")
	m.Update("Не рассматривай свинцово-кислотные, только литиевые.", "Ответ.")
	m.Update("А что с температурой?", "Не знаю.")
	m.Update("Напомни цель и ограничения.", "Цель: ...")

	if m.Goal != "Хочу понять, подходит ли лифер для лодки." {
		t.Fatalf("goal changed: %q", m.Goal)
	}
	if len(m.Constraints) != 1 || !strings.Contains(m.Constraints[0], "Не рассматривай") {
		t.Fatalf("constraints: %+v", m.Constraints)
	}
	if strings.Contains(strings.Join(m.Constraints, " "), "Напомни") {
		t.Fatalf("question about constraints was stored as constraint: %+v", m.Constraints)
	}
	if !strings.Contains(m.Prompt(), "Память задачи") {
		t.Fatalf("prompt missing: %q", m.Prompt())
	}
}
