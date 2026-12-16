package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/f1laps"
	"github.com/yaapolinari/f1-lap-times/analyzer"
)

const version = "1.0.0"

const (
	exitOK    = 0
	exitData  = 1
	exitUsage = 2
)

const helpText = `f1-lap-times: варіант 17 «Час кола у Формулі 1»

Підкоманди:
  analyze   аналіз часів кіл
  help      довідка
  version   версія програми

Прапорці analyze:
  --count    кількість кіл, від 5 до 100 (обов'язковий)
  --subject  ім'я пілота, до 100 символів (обов'язковий)
  --seed     початкове значення генератора (необов'язковий)
`

const analyzeHelpText = `Використання: analyze --count N --subject ІМ'Я [--seed S]

  --count    кількість кіл, від 5 до 100 (обов'язковий)
  --subject  ім'я пілота, до 100 символів (обов'язковий)
  --seed     початкове значення генератора (необов'язковий)

Приклади:
  analyze --count 20 --subject hamilton
  analyze --count 20 --subject "Lewis Hamilton" --seed 42
`

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		return usageError("не вказано підкоманду")
	}

	switch args[0] {
	case "analyze":
		return runAnalyze(args[1:])
	case "help":
		if len(args) > 1 {
			return usageError("help не приймає аргументів")
		}
		fmt.Print(helpText)
		return exitOK
	case "version":
		if len(args) > 1 {
			return usageError("version не приймає аргументів")
		}
		fmt.Println("f1-lap-times", version)
		return exitOK
	default:
		return usageError(fmt.Sprintf("невідома підкоманда %q", args[0]))
	}
}

func runAnalyze(args []string) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	count := fs.Int("count", 0, "кількість кіл")
	subject := fs.String("subject", "", "ім'я пілота")
	seed := fs.Int64("seed", 0, "seed генератора")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Print(analyzeHelpText)
			return exitOK
		}
		return usageError(err.Error())
	}
	if fs.NArg() > 0 {
		return usageError(fmt.Sprintf("зайвий аргумент %q", fs.Arg(0)))
	}

	passed := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { passed[f.Name] = true })

	if !passed["count"] {
		return usageError("не передано --count")
	}
	if *count < 5 || *count > 100 {
		return usageError("--count має бути від 5 до 100")
	}
	if !passed["subject"] {
		return usageError("не передано --subject")
	}
	driver := strings.TrimSpace(*subject)
	if driver == "" {
		return usageError("--subject не може бути порожнім")
	}
	if utf8.RuneCountInString(driver) > 100 {
		return usageError("--subject не може бути довшим за 100 символів")
	}

	var values []int
	var err error
	if passed["seed"] {
		values, err = f1laps.GenerateWithSeed(*count, driver, *seed)
	} else {
		values, err = f1laps.Generate(*count, driver)
	}
	if err != nil {
		return dataError("генерація", err)
	}

	session, err := analyzer.NewLapSession(driver, values)
	if err != nil {
		return dataError("аналіз", err)
	}

	printResult(session, analyzer.Analyze(session))
	return exitOK
}

func printResult(session analyzer.LapSession, s analyzer.LapStatistics) {
	fmt.Println("Пілот:", session.Driver())
	func printResult(session analyzer.LapSession, s analyzer.LapStatistics) {
	fmt.Println("Пілот:", session.Driver())
	fmt.Println("Часи кіл:")
	for _, v := range session.Laps() {
		lap, err := analyzer.SetLapDuration(v)
		if err != nil {
			fmt.Printf(" [%d мс: помилка: %v]", v, err)
			continue
		}
		fmt.Printf(" %s", analyzer.FormatLapDuration(lap))
	}
	fmt.Println()
	fmt.Printf("Кількість: %d, сума: %d мс\n", s.Count, s.Sum)
	fmt.Printf("Мінімум: %d мс, максимум: %d мс, середнє: %.2f мс\n", s.Min, s.Max, s.Average)
	for i, n := range s.Categories {
		fmt.Printf("%s: %d\n", analyzer.Category(i), n)
	}
	for _, r := range s.Repeats {
		fmt.Printf("Повтор %d мс, кількість: %d\n", r.Value, r.Count)
	}
}
