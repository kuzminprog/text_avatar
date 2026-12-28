# text_avatar

Утилита создаёт симметричный аватар по тексту в формате PNG, SVG или JPEG. Пробелы по краям и регистр букв не влияют на рисунок. При каждом запуске создаётся отдельный файл.

## Пример запуска

Из корня проекта с Go 1.27.5 или новее выполните

```sh
go run ./cmd/text_avatar -text "Ваш-текст" -size 9 -format png -out ./output
go run ./cmd/text_avatar -text "Ваш-текст" -format svg -out ./output
go run ./cmd/text_avatar -text "Ваш-текст" -format jpeg -out ./output
```

Обязателен только флаг `-text`. Размер сетки `-size` принимает нечётные значения от 5 до 21, по умолчанию 9. При таком размере получается изображение 746 × 746 пикселей. По умолчанию `-out` указывает на текущую папку. Флаг `-format` принимает `png` (по умолчанию), `svg`, `jpeg` и `jpg`. Для JPEG используется качество 95 из 100. Расширение файла совпадает с выбранным форматом.

Собранная программа возвращает код 0 при успехе, 2 при ошибке аргументов и 1 при ошибке сохранения или вывода. Если запись в stdout вернула ошибку после сохранения, программа сообщает путь через stderr.

## Гексагональная архитектура

![CLI вызывает сервис через Generator. Сервис создаёт аватар и через Saver передаёт его хранилищу для записи в PNG, JPEG или SVG.](docs/architecture.svg)

[Исходник для draw.io](docs/architecture.drawio)

Стрелки показывают вызовы между компонентами. [CLI](internal/adapters/inbound/cli/cli.go) вызывает [сервис генерации](internal/application/generate/service.go) через `cli.Generator`. Сервис создаёт [аватар](internal/domain/avatar/avatar.go) и передаёт его в хранилище через `generate.Saver`.

В [resolve](cmd/text_avatar/main.go) флаг `-format` определяет [кодировщик](internal/adapters/outbound/render/), а `-out` задаёт каталог для [файлового хранилища](internal/adapters/outbound/filesystem/store.go).
