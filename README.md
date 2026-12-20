# f1-lap-times — варіант 17 «Час кола у Формулі 1» (ЛР №4)

CLI-утиліта аналізує часи кіл (мс), зберігає набір у JSON і формує самодостатній HTML-звіт.
Лише вигадані навчальні дані. Сторонніх бібліотек немає (окрім навчального генератора f1laps).

## Збирання й перевірка
```
gofmt -l .
go test ./...
go vet ./...
go build -o analyzer.exe .     # Bash: go build -o analyzer .
```

## Команди
```
./analyzer.exe analyze --count 20 --subject hamilton --seed 42
./analyzer.exe analyze --mode online --count 20 --subject hamilton --seed 42 --save dataset.json --report report-online.html
./analyzer.exe analyze --mode offline
./analyzer.exe analyze --mode offline --input dataset.json --report report-offline.html
./analyzer.exe help
./analyzer.exe version
```
Наявні файли не перезаписуються: для повторного запуску задайте нове ім'я. Шлях dataset.json
відраховується від поточного робочого каталогу. Коди: 0 – успіх, 2 – помилка CLI, 1 – помилка
генератора, читання, даних, шаблону чи запису. Перевіряйте коди на зібраній програмі, а не через go run.

## JSON
| Поле | Тип | Призначення |
|---|---|---|
| schemaVersion | int | версія схеми (1) |
| variant | int | 17 |
| subject | string | ім'я пілота |
| unit | string | "ms" |
| source.generator | string | походження набору |
| source.obtainedAt | string | час отримання, RFC 3339 з поясом |
| source.seed | int64 (необов'язкове) | відсутнє ≠ 0 |
| laps | []int | значення в порядку генерації, з повторами, 60000–180000, 5–100 шт. |

Кількість і статистика не зберігаються: вони обчислюються заново. Читання обмежено 1 MiB,
допускається один JSON-документ, невідомі поля відхиляються.

## Структура
`main.go` (CLI) · `analyzer/` (предметна логіка ЛР №3) · `store/` (JSON і запис файлів) ·
`report/` (шаблон і html/template).
