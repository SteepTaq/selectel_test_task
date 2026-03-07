# loglint

Линтер для Go: проверяет сообщения логов (`log/slog`, `go.uber.org/zap`) по четырём правилам и умеет их автоматически исправлять.

---

## Быстрый старт

**1. Собрать**

```bash
git clone https://github.com/SteepTaq/selectel_test_task
cd selectel_test_task
make build
```

Нужен Go 1.22+. Бинарник появится в `bin/loglint`.

**2. Запустить в этом репозитории**

```bash
./bin/loglint ./...           # только проверка
./bin/loglint -fix ./...      # проверка и автоисправление
./bin/loglint -help           # справка по флагам
```

**3. Проверить пример**

```bash
./bin/loglint ./examples/...
```

Пример вывода:

```
examples/demo/main.go:6:12:  [lowercase-start] log message should start with a lowercase letter
examples/demo/main.go:7:12:  [english-only] log message must contain only English characters, found non-ASCII letter: 'о'
examples/demo/main.go:8:13:  [no-special-chars] log message must not contain special characters or emoji, found: '!', '!', '!'
examples/demo/main.go:9:12:  [no-special-chars] log message must not contain special characters or emoji, found: '.', '.', '.'
examples/demo/main.go:11:12: [no-sensitive-data] log message may contain sensitive data, keyword "password" detected
```

---

## Архитектура проекта

```
selectel_test_task/
├── cmd/loglint/          # Точка входа: флаги, singlechecker, запуск анализатора
├── pkg/
│   ├── analyzer/         # Ядро линтера (go/analysis)
│   │   ├── analyzer.go   # Анализатор, конфиг, композиция автофиксов
│   │   ├── logcall.go   # Поиск вызовов slog/zap и извлечение строки сообщения
│   │   └── rules/       # Правила 1–4 и общий интерфейс Rule
│   │       ├── rule.go      # Rule, RulesConfig, MessageInfo
│   │       ├── lowercase.go # lowercase-start
│   │       ├── english.go   # english-only
│   │       ├── nospecial.go # no-special-chars
│   │       └── sensitive.go # no-sensitive-data
│   └── config/          # Загрузка .loglint.json и объединение с флагами
├── plugin/               # Плагин для golangci-lint
├── examples/demo/        # Пример кода для демонстрации срабатываний
└── pkg/analyzer/testdata # Тесты analysistest (slogtest, zaptest)
```

---

## Правила

| # | Правило | Что проверяет |
|---|---------|----------------|
| 1 | `lowercase-start` | Сообщение начинается со строчной буквы |
| 2 | `english-only` | Только ASCII-буквы (a–z, A–Z) |
| 3 | `no-special-chars` | Только буквы, цифры и пробел (без пунктуации и эмодзи) |
| 4 | `no-sensitive-data` | Нет паролей, токенов и т.п. по ключевым словам и паттернам |

---

## Конфигурация

Файл **`.loglint.json`** в корне проверяемого проекта:

```json
{
  "disabled_rules": ["english-only"],
  "extra_keywords": ["my_secret"],
  "sensitive_patterns": ["(?i)x-api-token"]
}
```

То же можно задать флагами (значения суммируются с файлом):

```bash
./bin/loglint -config .loglint.json ./...
./bin/loglint -disabled-rules "english-only" ./...
./bin/loglint -extra-keywords "my_secret" ./...
./bin/loglint -sensitive-patterns "(?i)token" ./...
```

---

## Интеграция с golangci-lint

Плагин нужно собирать с той же версией `golang.org/x/tools`, что и golangci-lint. В проекте по умолчанию стоит x/tools v0.42.0, а golangci-lint часто собран с v0.31.x — для него используйте:

```bash
make plugin-golangci
```

Он подставит x/tools v0.31.0, соберёт `bin/loglint.so`, затем вернёт v0.42.0. Если ваш golangci-lint уже на той же версии x/tools, что в `go.mod`, достаточно:

```bash
make plugin
```

В `.golangci.yml`:

```yaml
linters-settings:
  custom:
    loglint:
      type: goplugin
      path: bin/loglint.so
      description: Checks log messages for common issues

issues:
  exclude-dirs-use-default: false
  exclude-dirs: [vendor]

linters:
  enable:
    - loglint
```

При ошибке «plugin was built with a different version of golang.org/x/tools» — соберите плагин через `make plugin-golangci`.

**Запуск.** Из корня проекта (где лежат `.golangci.yml` и `bin/loglint.so`):

```bash
golangci-lint run --enable loglint ./...
```

Только loglint без остальных линтеров:

```bash
golangci-lint run --disable-all --enable loglint ./...
```

---

## Тестирование

```bash
make test        # go test -v -count=1 -race ./...
make test-cover  # coverage.html
```

---

## Использование ИИ

**Как помогал:** ИИ помогал писать тесты, использовался как помощник в написании и проверке документации, использовался в проверке кода и консультации по вопросам.