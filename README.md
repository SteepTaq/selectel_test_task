# loglint

Go-линтер для проверки лог-записей. Анализирует вызовы `log/slog` и `go.uber.org/zap`.

[![CI](https://github.com/SteepTaq/loglint/actions/workflows/ci.yml/badge.svg)](https://github.com/SteepTaq/loglint/actions/workflows/ci.yml)

## Сборка

```bash
git clone https://github.com/SteepTaq/loglint
cd loglint
make build
```

Требования: Go 1.22+

## Запуск

```bash
./bin/loglint ./...        # проверить
./bin/loglint -fix ./...   # проверить и исправить
./bin/loglint -help        # справка по флагам
```

Пример на `examples/demo`:

```
./bin/loglint ./examples/...
```

```
examples/demo/main.go:6:12:  [lowercase-start] log message should start with a lowercase letter
examples/demo/main.go:7:12:  [english-only] log message must contain only English characters, found non-ASCII letter: 'о'
examples/demo/main.go:8:13:  [no-special-chars] log message must not contain special characters or emoji, found: '!', '!', '!'
examples/demo/main.go:9:12:  [no-special-chars] log message must not contain special characters or emoji, found: '.', '.', '.'
examples/demo/main.go:11:12: [no-sensitive-data] log message may contain sensitive data, keyword "password" detected
```

## Правила

| #   | Название            | Описание                                            |
| --- | ------------------- | --------------------------------------------------- |
| 1   | `lowercase-start`   | Сообщение начинается со строчной буквы              |
| 2   | `english-only`      | Только ASCII-буквы (a–z, A–Z)                       |
| 3   | `no-special-chars`  | Только буквы, цифры, пробел                         |
| 4   | `no-sensitive-data` | Без паролей, токенов и других чувствительных данных |

## Конфигурация

Файл `.loglint.json` в корне проекта:

```json
{
	"disabled_rules": ["english-only"],
	"extra_keywords": ["my_secret"],
	"sensitive_patterns": ["(?i)x-api-token"]
}
```

```bash
./bin/loglint -config .loglint.json ./...
./bin/loglint -disabled-rules "english-only" ./...
./bin/loglint -extra-keywords "my_secret" ./...
```

## Интеграция с golangci-lint

Плагин нужно собирать той же версией `golang.org/x/tools`, что и бинарник golangci-lint, иначе при загрузке будет ошибка «plugin was built with a different version of package golang.org/x/tools/go/analysis». В проекте по умолчанию используется x/tools v0.42.0, а golangci-lint обычно собран с v0.31.x, поэтому для него используйте:

```bash
make plugin-golangci
```

(Временно подставляет x/tools v0.31.0, собирает `bin/loglint.so`, затем возвращает v0.42.0.)

Если ваш golangci-lint собран с той же версией x/tools, что и в `go.mod`, достаточно:

```bash
make plugin
```

При ошибке «different version of golang.org/x/tools» — используйте `make plugin-golangci`.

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

## Тестирование

```bash
make test         # go test -v -race ./...
make test-cover   # генерирует coverage.html
```

## Использование ИИ

**Как помогал:** ии помогал писать тесты, использовался как помощник в написании и проверке документации, использовался в проверке кода и консультации по вопросам.
