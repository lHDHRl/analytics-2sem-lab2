# Gitlab Кодревью для бедных людей, любящих json

Webhook-сервер на Go, который автоматически делает code review при создании или обновлении Merge Request в GitLab. Когда открывается MR — сервер забирает diff через GitLab API, отправляет его в LLM и сохраняет структурированный результат в JSON.

Примеры входного выходного json можно увидеть внизу, промпт в ллм - /internal/adapters/llm, json ревью - reviews/последний json на русском, первый json на инглише.


Еще важное замечание, серты я в репо не стал пихать свои, но они существуют
### 1. Клонируй репозиторий и настрой переменные

Скопируй .env.example в .env и заполни:

```bash
cp .env.example .env
```

```env
GITLAB_TOKEN=glpat-xxxx          # Personal Access Token с правами read_api
GITLAB_WEBHOOK_SECRET=my-secret  # Любая строка — ты её придумываешь сам
GITLAB_URL=https://gitlab.com    # Или адрес твоего self-hosted GitLab
LLM_API_KEY=sk-or-v1-xxxx        # API-ключ от OpenRouter / OpenAI / другого провайдера
LLM_MODEL=qwen/qwen3-228b:free   # Модель.
```

### 2. Запусти

```bash
task deploy
task logs
task stop
```

Если task не установлен:
```bash
docker compose -f docker-compose.local.yml up -d --build
```

### Настрой webhook в GitLab
Тут не буду много говорить, если существует свой инстанс гитлаба - пару танцев с бубном и все заработает. Ну если кратко, то нужно в проекте гитлаба просто объявить вебхук с нужным endpointом, ну а если инстанс стоит в внутреннем контуре, то еще скорее всего объявить айпишник(домен) разрешенным для webhook/integration.

### Где взять GITLAB_WEBHOOK_SECRET
Эт просто секрет для верификации origin, его можно просто придумать.

## Входные данные вебхук пейлоад 

```json
{
  "object_kind": "merge_request",
  "object_attributes": {
    "iid": 42,
    "title": "feat: add auth middleware",
    "description": "Adds JWT-based authentication",
    "state": "opened",
    "action": "open",
    "source_branch": "feature/auth",
    "target_branch": "main",
    "url": "https://gitlab.com/mygroup/myrepo/-/merge_requests/42"
  },
  "project": {
    "id": 123,
    "name": "myrepo",
    "path_with_namespace": "mygroup/myrepo",
    "web_url": "https://gitlab.com/mygroup/myrepo"
  }
}
```


## Структура ответа на curl к Gitlab API

```json
{
  "reviewed_at": "2026-05-15T02:30:00Z",
  "project": "mygroup/myrepo",
  "mr_iid": 42,
  "mr_title": "feat: add auth middleware",
  "mr_url": "https://gitlab.com/...",
  "source_branch": "feature/auth",
  "target_branch": "main",
  "diff": "...",
  "review": {
    "summary": "Краткое описание изменений",
    "verdict": "approve | request_changes | needs_discussion",
    "score": 7,
    "issues": [
      {
        "severity": "critical | major | minor",
        "file": "path/to/file.go",
        "line": "24",
        "description": "Описание проблемы"
      }
    ],
    "positives": ["Что сделано хорошо"],
    "suggestions": ["Предложения по улучшению"]
  }
}
```
