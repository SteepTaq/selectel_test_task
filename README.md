# loglint

Go-линтер для проверки лог-записей. Совместим с **golangci-lint** через Go Plugin System.

Анализирует вызовы логгеров (`log/slog`, `go.uber.org/zap`) и проверяет сообщения на соответствие 4 правилам. Построен на базе `golang.org/x/tools/go/analysis`.

[![CI](https://github.com/egefr/loglint/actions/workflows/ci.yml/badge.svg)](https://github.com/egefr/loglint/actions/workflows/ci.yml)

---

## Правила

| # | Название | Описание | Auto-fix |
|---|----------|----------|----------|
| 1 | `lowercase-start` | Сообщение должно начинаться со строчной буквы | ✅ |
| 2 | `english-only` | Сообщение должно быть только на английском | ✅ удаляет не-ASCII символы |
| 3 | `no-special-chars` | Без спецсимволов и эмодзи | ✅ |
| 4 | `no-sensitive-data` | Без чувствительных данных (пароли, токены и т.д.) | ✅ заменяет на `"redacted"` |

---

## Поддерживаемые логгеры

| Логгер | Методы |
|--------|--------|
| `log/slog` | `slog.Debug/Info/Warn/Error`, `slog.DebugContext/InfoContext/...`, `slog.Log` |
| `*slog.Logger` | `logger.Debug/Info/Warn/Error`, `logger.DebugContext/...`, `logger.Log` |
| `*zap.Logger` | `logger.Debug/Info/Warn/Error/Fatal/Panic/DPanic` |
| `*zap.SugaredLogger` | `sugar.Debugf/Infof/...`, `sugar.Debugw/Infow/...` |

---

## Быстрый старт

```bash
# 1. Клонировать репозиторий
git clone https://github.com/egefr/loglint
cd loglint

# 2. Собрать
make build

# 3. Проверить пример с нарушениями (в репозитории есть готовый)
./bin/loglint ./examples/...
```

Вывод:
```
examples/demo/main.go:11:12: [lowercase-start] log message should start with a lowercase letter
examples/demo/main.go:13:12: [english-only] log message must contain only English characters, found non-ASCII letter: 'о'
examples/demo/main.go:14:12: [no-special-chars] log message must not contain special characters or emoji, found: '!'
examples/demo/main.go:16:12: [no-sensitive-data] log message may contain sensitive data, keyword "password" detected
```

---

## Установка

### Требования

- Go 1.22+

### Собрать бинарник

```bash
make build
# → bin/loglint
```

### Установить глобально

```bash
make install
# → $GOPATH/bin/loglint
```

### Собрать плагин для golangci-lint

```bash
make plugin
# → bin/loglint.so
```

---

## Использование

### Проверка

```bash
# Проверить все пакеты
./bin/loglint ./...

# Проверить конкретный пакет
./bin/loglint ./internal/server/...

# Посмотреть справку по флагам
./bin/loglint -help
```

### Авто-исправление

Флаг `-fix` автоматически правит файлы для правил с поддержкой авто-фикса:

```bash
./bin/loglint -fix ./...
```

Что исправляется автоматически:
- **lowercase-start**: `"Starting server"` → `"starting server"`
- **no-special-chars**: `"server started!"` → `"server started"`
- **english-only**: `"server запуск started"` → `"server started"` (не-ASCII буквы удаляются)
- **no-sensitive-data**: `"password: abc"` → `"redacted"` (placeholder — нужно уточнить вручную)

> ⚠️ Правила 2 и 4 нельзя исправить полностью автоматически: линтер не умеет переводить текст и не знает, какое безопасное сообщение поставить вместо чувствительного. Авто-фикс даёт стартовую точку — нужно доработать вручную.

### Примеры нарушений

**Правило 1** — начало со строчной буквы:
```go
slog.Info("Starting server on port 8080") // ❌
slog.Info("starting server on port 8080") // ✅
```

**Правило 2** — только английский:
```go
slog.Info("запуск сервера")  // ❌
slog.Info("starting server") // ✅
```

**Правило 3** — без спецсимволов и эмодзи:
```go
slog.Info("server started!🚀") // ❌
slog.Error("connection failed!!!") // ❌
slog.Info("server started")    // ✅
```

**Правило 4** — без чувствительных данных:
```go
slog.Info("user password: " + password) // ❌ ("password" + ":" рядом)
slog.Debug("api_key=" + key)            // ❌
slog.Info("token: " + token)            // ❌
slog.Info("token validated")            // ✅ (слово есть, но без ":" / "=")
slog.Info("user authenticated")         // ✅
```

---

## Конфигурация

### JSON-файл

Создайте `.loglint.json` в корне проекта:

```json
{
  "disabled_rules": ["english-only"],
  "extra_keywords": ["my_secret_key", "internal_token"],
  "sensitive_patterns": ["(?i)x-api-token", "(?i)authorization"]
}
```

| Поле | Тип | Описание |
|------|-----|----------|
| `disabled_rules` | `[]string` | Правила для отключения |
| `extra_keywords` | `[]string` | Дополнительные ключевые слова для правила 4 (добавляются к встроенным) |
| `sensitive_patterns` | `[]string` | Regex-паттерны для поиска чувствительных данных |

Встроенные ключевые слова: `password`, `passwd`, `pwd`, `secret`, `token`, `api_key`, `apikey`, `credential`, `private_key`, `access_key`, `auth_token`, `bearer`, `ssn`, `credit_card`.

### CLI-флаги

```bash
# Использовать конфиг-файл
./bin/loglint -config .loglint.json ./...

# Отключить правила
./bin/loglint -disabled-rules "english-only,no-special-chars" ./...

# Добавить кастомные ключевые слова
./bin/loglint -extra-keywords "my_secret,internal_token" ./...

# Добавить regex-паттерны
./bin/loglint -sensitive-patterns "(?i)x-api-token" ./...
```

Флаги и JSON-файл объединяются аддитивно (значения добавляются, не перезаписываются).

---

## Интеграция с golangci-lint

Собрать плагин и прописать его в `.golangci.yml`:

```bash
make plugin
# → bin/loglint.so
```

```yaml
linters-settings:
  custom:
    loglint:
      type: goplugin
      path: bin/loglint.so
      description: Checks log messages for common issues

linters:
  enable:
    - loglint
```

```bash
golangci-lint run --enable loglint
```

---

## Тестирование

```bash
# Все тесты с race detector
make test

# С покрытием
make test-cover
# → открыть coverage.html в браузере
```

Структура тестов:
- `pkg/analyzer/rules/rules_test.go` — unit-тесты для каждого правила (table-driven), включая проверку SuggestedFixes
- `pkg/analyzer/analyzer_test.go` — интеграционные тесты через `analysistest` на реальных примерах с `log/slog` и `go.uber.org/zap`
- `pkg/config/config_test.go` — тесты загрузки и мержа конфигурации

---

## CI/CD

Проект использует **GitHub Actions** (`.github/workflows/ci.yml`).

CI запускается автоматически:
- при каждом `git push` в ветку `main`
- при открытии и обновлении Pull Request в `main`

На каждом событии запускается матрица из 3 версий Go (1.22, 1.23, 1.24) со следующими шагами:

```
build → go build ./...
test  → go test -v -race -count=1 ./...
vet   → go vet ./...
```

---

## Архитектура

```
cmd/loglint/          standalone CLI (singlechecker)
pkg/
  analyzer/
    analyzer.go       точка входа: флаги, конфиг, обход AST
    logcall.go        type-aware детекция вызовов логгеров
    rules/
      rule.go         интерфейс Rule + RulesConfig + BuildRules
      lowercase.go    правило 1
      english.go      правило 2
      nospecial.go    правило 3
      sensitive.go    правило 4
    testdata/         тестовые пакеты для analysistest
  config/
    config.go         загрузка и парсинг JSON-конфигурации
plugin/               точка входа для golangci-lint Go plugin
examples/demo/        пример кода с намеренными нарушениями
```

### Ключевые решения

- **Type-aware detection** — `go/types` определяет пакет и тип получателя, а не имя функции. `logger.Info(...)` от slog и от другой библиотеки — это разные вещи.
- **Concatenation support** — `"password: " + pwd` разбивается на литералы, каждый проверяется отдельно с флагом `InConcat`.
- **SuggestedFixes** — все 4 правила предлагают автоисправления через `analysis.SuggestedFix`.
- **Интерфейс Rule** — легко добавлять новые правила и мокать в тестах.
- **Конфиг** — JSON-файл и CLI-флаги объединяются; файл имеет приоритет как основа, флаги добавляют поверх.

---

## Допущения

1. Проверяются только **строковые литералы** в месте вызова. `const msg = "Text"; slog.Info(msg)` — не проверяется (слишком дорогое межфайловое отслеживание).
2. Для `zap.SugaredLogger` — только `*f` и `*w` методы (`Infof`, `Infow` и т.д.). У `sugar.Info(args...)` первый аргумент не гарантированно строка.
3. Разрешённая пунктуация в правиле 3: `` пробел . , : ; - _ ' " / ( ) `` — стандартный набор для технических сообщений.
4. Правило 4 в обычных литералах ищет паттерн `keyword:` или `keyword=`. В конкатенациях (`"token: " + t`) достаточно наличия keyword как отдельного слова.

---

## Лицензия

MIT
