#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

LOG="${1:-/tmp/day25-final.log}"
CAST=/tmp/day25.cast
OUT="video/rag-followup-день-25.mp4"

if [ ! -s "$LOG" ]; then
  echo "нет лога: $LOG" >&2
  exit 1
fi

mkdir -p video
python3 scripts/log_to_cast.py "$LOG" "$CAST"
python3 scripts/render_cast.py --cast "$CAST" --out "$OUT" \
  --title "День 25 · follow-up RAG" \
  --subtitle "2 сценария · 10 target-вопросов · источники" \
  --cards testdata/day25-cards.json

ffprobe -v error -show_entries format=duration,size \
  -show_entries stream=codec_name,width,height,r_frame_rate \
  -of default=noprint_wrappers=1 "$OUT"
