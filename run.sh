#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

# Load local credentials if they are not exported yet.
if [ -f "$HOME/.env" ]; then
  set -a
  # shellcheck disable=SC1090
  . "$HOME/.env"
  set +a
fi

export EMBEDDING_BASE_URL="${EMBEDDING_BASE_URL:-http://localhost:11434/v1}"
export EMBEDDING_MODEL="${EMBEDDING_MODEL:-bge-m3}"
export EMBEDDING_API_KEY="${EMBEDDING_API_KEY:-ollama}"

INDEX="${RAG_INDEX:-$HOME/.local/share/goagent/rag/accumul-structural.json}"
if [ ! -f "$INDEX" ]; then
  echo "gocliragchat: индекс не найден: $INDEX" >&2
  echo "укажите RAG_INDEX или -index" >&2
  exit 1
fi
if [ -z "${LLM_MODEL:-}" ]; then
  echo "gocliragchat: не задан LLM_MODEL" >&2
  exit 1
fi

mkdir -p bin
go build -o bin/gocliragchat .

has_index=0
for arg in "$@"; do
  if [ "$arg" = "-index" ] || [[ "$arg" == -index=* ]]; then
    has_index=1
    break
  fi
done
if [ "$has_index" -eq 0 ]; then
  set -- -index "$INDEX" "$@"
fi

exec ./bin/gocliragchat "$@"
