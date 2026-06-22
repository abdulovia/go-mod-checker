# go-mod-checker

CLI для анализа зависимостей Go-репозитория. По адресу Git-репозитория выводит
имя модуля, версию Go и список прямых зависимостей, для которых доступно
обновление.

Репозиторий клонируется (go-git, `Depth: 1`), из него читается `go.mod`, а
последние версии зависимостей берутся с Go module proxy. Прогресс клонирования
выводится в stderr (как у обычного `git clone`), результат — в stdout.

## Использование

Запуск без сборки:

```sh
go run ./cmd <git-repository-url>
```

Или собрать бинарь:

```sh
go build -o go-mod-checker ./cmd
./go-mod-checker <git-repository-url>
```

Адрес можно указывать в любом из форматов — схема `https://` и суффикс `.git`
не обязательны:

```sh
github.com/spf13/cobra
github.com/spf13/cobra.git
https://github.com/spf13/cobra.git
```

Пример:

```sh
$ go run ./cmd github.com/spf13/cobra
Module:  github.com/spf13/cobra
Go:      1.15

Updatable dependencies (2):
  github.com/cpuguy83/go-md2man/v2  v2.0.6  ->  v2.0.7
  github.com/spf13/pflag            v1.0.9  ->  v1.0.10
```

Если в репозитории нет `go.mod`, выводится сообщение об отсутствии Go-модуля.
