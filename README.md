# gocliragchat

Мини-чат с RAG и историей диалога. CLI, без MCP-сервера: поиск выполняется
прямо из Go по существующему JSON-индексу.

## Что делает

- хранит историю диалога в JSONL;
- на каждом вопросе обязательно ищет контекст в RAG-индексе;
- переформулирует follow-up с учётом предыдущих сообщений;
- отвечает по найденным чанкам;
- всегда печатает список источников.

## Запуск

```bash
./run.sh -session day25-demo
```

`run.sh` загружает `~/.env`, подставляет `bge-m3` для Ollama, собирает бинарник
и запускает чат. Индекс можно переопределить через `RAG_INDEX` или `-index`.

Ручной вариант:

```bash
export LLM_BASE_URL="https://..."
export OPENAI_API_KEY="..."
export LLM_MODEL="..."

export EMBEDDING_BASE_URL="http://localhost:11434/v1"
export EMBEDDING_MODEL="bge-m3"
export EMBEDDING_API_KEY="ollama"

go build -o gocliragchat .
./gocliragchat \
  -index "$HOME/.local/share/goagent/rag/accumul-structural.json" \
  -session day25-demo
```

Индекс должен быть построен тем же эмбеддером (`bge-m3`). `RAG_INDEX` задаёт
путь по умолчанию.

## Команды

```text
/new [id]  — новая сессия
/history   — история текущей сессии
/sources   — источники последнего ответа
/help
/exit
```

## Флаги

```text
-index        путь к JSON-индексу
-session      имя сессии
-data         каталог JSONL-сессий
-model        модель ответа и rewrite
-top-k        5
-top-before   50
-min-score    0.60
-max-history  6
-max-tokens   4096
-script       файл с вопросами, по одному в строке
```

Сессии по умолчанию:

```text
~/.local/share/gocliragchat/sessions/<session>.jsonl
```

## Pipeline

```text
вопрос
→ rewrite с учётом последних сообщений
→ vector top-50 + BM25 top-50
→ фильтр cosine >= min-score
→ RRF
→ top-k
→ system + история + <untrusted_document> + вопрос
→ LLM
→ ответ
→ источники
→ JSONL
```

Если после фильтра не осталось чанков:

```text
Не знаю. В документах нет подходящих фрагментов.
Уточните, пожалуйста, вопрос.

Источники: нет подтверждающих фрагментов
```

## Память задачи

Рядом с JSONL-сессией хранится:

```text
~/.local/share/gocliragchat/sessions/<session>.task.json
```

Поля:

- `goal` — цель диалога, задаётся первым вопросом и не перезаписывается follow-up;
- `constraints` — явные ограничения («только литиевые», «не рассматривай…»);
- `clarified` — что уже уточнили по ходу диалога.

Память добавляется в system prompt на каждом ходу, поэтому цель не теряется,
даже когда старые сообщения выпадают из `-max-history`.

Посмотреть:

```text
/memory
```

## Проверка follow-up вопросов

Два сценария по 12 сообщений:

```bash
./bin/day25-audit \
  -index "$HOME/.local/share/goagent/rag/accumul-structural.json" \
  -scenario testdata/day25-scenarios.json \
  -out /tmp/day25-audit.json
```

Сценарии лежат в `testdata/day25-scenarios.json`, результаты — в
`testdata/day25-audit.json`.

Для каждого target-вопроса сравнивается:

- retrieval по исходной фразе;
- retrieval по восстановленному вопросу;
- наличие нужного чанка в top-k;
- наличие блока источников в ответе.

## Ограничения

- Это не общий агент: инструменты не вызываются, RAG выполняется всегда.
- Нет веб-интерфейса; только CLI.
- Нет MCP: индекс читается напрямую.
- При недоступной Ollama нельзя посчитать эмбеддинг запроса.
- Ответы могут быть неполными, если нужный чанк не попал в top-k.

## Проверка

```bash
go test ./...
go vet ./...
go build ./...
```
