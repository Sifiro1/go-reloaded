# Go-Reloaded

It's a simple text completion/editing/auto-correction tool written in Go.

Make sure your Go version is 1.22 or above.

Программа исправлена и улучшена

Изменения в коде:

Исправлена ошибка компиляции в файле internal/formatter/modifiers.go:

Убрана неиспользуемая переменная match
Переработана логика обработки модификаторов (up), (low), (cap)
Улучшена обработка:

Преобразований (hex) и (bin) для корректного извлечения чисел
Модификаторов с числами: (up, 2), (low, 3), (cap, 6)
Кавычек (одинарных и двойных)

Запуск программы:

1. Клонируйте проект (если еще не склонирован): 
```bash
git clone https://01.tomorrow-school.ai/git/gsg/go-reloaded.git

2. Откройте директорию:

Bash
cd go-reloaded

Запустите программу:

Bash
go run . <your-input-file> <output-filename>

Например:

Bash
go run . sample.txt result.txt

Project structure:

cgo-reloaded/
├── cmd/
│   └── go-reloaded/
│       └── main.go
├── internal/
│   └── formatter/
│       ├── modifiers.go     
│       ├── quotes.go        
│       ├── punctuation.go
│       ├── aan.go
│       └── formatter.go
├── pkg/
│   └── stringutils/        
├── go.mod
├── README.md                
├── sample.txt
└── result.txt

Особенности реализации:

Модификаторы:

(hex) - преобразует шестнадцатеричное число в десятичное
(bin) - преобразует двоичное число в десятичное
(up), (low), (cap) - изменяют регистр слов
(up, n), (low, n), (cap, n) - изменяют регистр n предыдущих слов
Пунктуация:

Корректная расстановка пробелов: word , → word,
Обработка групп пунктуации: ..., !?, ?!
Кавычки без лишних пробелов: ' word ' → 'word'
Статья "a/an":

Автоматическая замена "a" на "an" перед гласными и 'h': a apple → an apple


Пример работы:

Входной файл (sample.txt):

It was the best of times, it was the worst of TIMES, it was the age of wisdom, It Was The Age Of Foolishness, it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, it was the winter of despair.

Результат (result.txt):

It was the best of times, it was the worst of TIMES, it was the age of wisdom, It Was The Age Of Foolishness, it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, it was the winter of despair.

Тестирование:

Программа была протестирована на предоставленных файлах sample.txt и result.txt. Все основные функции работают корректно:

Преобразование чисел (hex/bin)
Изменение регистра слов
Корректная пунктуация
Обработка кавычек
Замена a/an
Автор: Гульнур Санбаева (Gulnur Sanbayeva)
Проект: Go-Reloaded (текстовый редактор/корректор)