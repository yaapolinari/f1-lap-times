package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/f1laps"
	"github.com/yaapolinari/f1-lap-times/analyzer"
	"github.com/yaapolinari/f1-lap-times/report"
	"github.com/yaapolinari/f1-lap-times/store"
)

const version = "1.1.0"

const (
	exitOK    = 0
	exitData  = 1
	exitUsage = 2
)

const (
	modeOnline    = "online"
	modeOffline   = "offline"
	defaultInput  = "dataset.json"
	generatorName = "f1laps.Generate"
)

const helpText = `f1-lap-times: варіант 17 «Час кола у Формулі 1»

Підкоманди:
  analyze        аналіз часів кіл
  export-fastest експорт усіх кіл із мінімальним часом у JSON
  help           довідка
  version        версія програми

Прапорці analyze:
  --mode     online (типово) або offline
  --count    кількість кіл, від 5 до 100 (online, обов'язковий)
  --subject  ім'я пілота, до 100 символів (online, обов'язковий)
  --seed     початкове значення генератора (online, необов'язковий)
  --save     новий JSON-файл із набором (online)
  --input    JSON-файл для читання (offline, типово dataset.json)
  --report   новий HTML-звіт (online та offline)

Прапорці export-fastest:
  --input    JSON-файл для читання (типово dataset.json)
  --output   новий JSON-файл для збереження (обов'язковий)

Наявні файли не перезаписуються: для повторного запуску вкажіть нове ім'я.
Типовий шлях dataset.json відраховується від поточного робочого каталогу.
`

const analyzeHelpText = `Використання:
  analyze [--mode online] --count N --subject ІМ'Я [--seed S] [--save PATH] [--report PATH]
  analyze --mode offline [--input PATH] [--report PATH]

  --mode     online (типово) або offline
  --count    кількість кіл, від 5 до 100 (лише online, обов'язковий)
  --subject  ім'я пілота, до 100 символів (лише online, обов'язковий)
  --seed     початкове значення генератора (лише online, необов'язковий)
  --save     шлях НОВОГО JSON-файла (лише online)
  --input    шлях JSON-файла (лише offline, типово dataset.json)
  --report   шлях НОВОГО HTML-файла (обидва режими)

У режимі offline генератор не викликається, а --count, --subject, --seed і --save заборонені.
Наявні файли не перезаписуються.

Приклади:
  analyze --count 20 --subject hamilton
  analyze --mode online --count 20 --subject hamilton --seed 42 --save dataset.json --report report-online.html
  analyze --mode offline
  analyze --mode offline --input dataset.json --report report-offline.html
`

const exportFastestHelpText = `Використання:
  export-fastest [--input PATH] --output PATH

  --input    JSON-файл для читання (типово dataset.json)
  --output   новий JSON-файл для збереження (обов'язковий)

Наявні файли не перезаписуються.
`

type fastestLapEntry struct {
	LapNumber int `json:"lapNumber"`
	TimeMs    int `json:"timeMs"`
}

type fastestExportPayload struct {
	SchemaVersion int               `json:"schemaVersion"`
	Variant       int               `json:"variant"`
	Subject       string            `json:"subject"`
	Unit          string            `json:"unit"`
	MinTimeMs     int               `json:"minTimeMs"`
	Count         int               `json:"count"`
	Laps          []fastestLapEntry `json:"laps"`
}

// generator — джерело даних; у тестах підміняється функцією з лічильником викликів.
type generator struct {
	plain  func(count int, driver string) ([]int, error)
	seeded func(count int, driver string, seed int64) ([]int, error)
}

type app struct {
	stdout, stderr io.Writer
	gen            generator
	now            func() time.Time
}

func main() {
	a := &app{
		stdout: os.Stdout,
		stderr: os.Stderr,
		gen:    generator{plain: f1laps.Generate, seeded: f1laps.GenerateWithSeed},
		now:    time.Now,
	}
	os.Exit(a.run(os.Args[1:]))
}

func (a *app) usageError(msg string) int {
	fmt.Fprintln(a.stderr, "Помилка:", msg)
	fmt.Fprintln(a.stderr, "Довідка: запустіть програму з підкомандою help")
	return exitUsage
}

func (a *app) dataError(stage string, err error) int {
	fmt.Fprintf(a.stderr, "Помилка (%s): %v\n", stage, err)
	return exitData
}

func (a *app) run(args []string) int {
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		return a.usageError("не вказано підкоманду")
	}
	switch args[0] {
	case "analyze":
		return a.runAnalyze(args[1:])
	case "export-fastest":
		return a.runExportFastest(args[1:])
	case "help":
		if len(args) > 1 {
			return a.usageError("help не приймає аргументів")
		}
		fmt.Fprint(a.stdout, helpText)
		return exitOK
	case "version":
		if len(args) > 1 {
			return a.usageError("version не приймає аргументів")
		}
		fmt.Fprintln(a.stdout, "f1-lap-times", version)
		return exitOK
	default:
		return a.usageError(fmt.Sprintf("невідома підкоманда %q", args[0]))
	}
}

func (a *app) runExportFastest(args []string) int {
	fs := flag.NewFlagSet("export-fastest", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	inputPath := fs.String("input", defaultInput, "вхідний JSON")
	outputPath := fs.String("output", "", "вихідний JSON")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(a.stdout, exportFastestHelpText)
			return exitOK
		}
		return a.usageError(err.Error())
	}
	if fs.NArg() > 0 {
		return a.usageError(fmt.Sprintf("зайвий аргумент %q", fs.Arg(0)))
	}

	passed := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { passed[f.Name] = true })

	if passed["input"] && strings.TrimSpace(*inputPath) == "" {
		return a.usageError("--input не може бути порожнім шляхом")
	}
	if !passed["output"] || strings.TrimSpace(*outputPath) == "" {
		return a.usageError("--output є обов'язковим і не може бути порожнім шляхом")
	}
	if samePath(*inputPath, *outputPath) {
		return a.usageError("--input і --output не можуть збігатися")
	}

	ds, err := store.Load(*inputPath)
	if err != nil {
		return a.dataError("читання набору", err)
	}
	if err := ds.Validate(); err != nil {
		return a.dataError("валідація", err)
	}
	session, err := ds.Session()
	if err != nil {
		return a.dataError("аналіз", err)
	}
	stats := analyzer.Analyze(session)

	fastest := make([]fastestLapEntry, 0)
	for i, ms := range ds.Laps {
		if ms == stats.Min {
			fastest = append(fastest, fastestLapEntry{
				LapNumber: i + 1,
				TimeMs:    ms,
			})
		}
	}

	payload := fastestExportPayload{
		SchemaVersion: ds.SchemaVersion,
		Variant:       ds.Variant,
		Subject:       ds.Subject,
		Unit:          ds.Unit,
		MinTimeMs:     stats.Min,
		Count:         len(fastest),
		Laps:          fastest,
	}

	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return a.dataError("підготовка JSON", err)
	}
	data = append(data, '\n')

	if err := store.WriteNew(*outputPath, data); err != nil {
		return a.dataError("запис JSON", err)
	}

	fmt.Fprintf(a.stdout, "Експортовано найшвидших кіл: %d (мінімум: %d мс) -> %s\n", len(fastest), stats.Min, *outputPath)
	return exitOK
}

func (a *app) runAnalyze(args []string) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	count := fs.Int("count", 0, "кількість кіл")
	subject := fs.String("subject", "", "ім'я пілота")
	seed := fs.Int64("seed", 0, "seed генератора")
	mode := fs.String("mode", modeOnline, "режим")
	save := fs.String("save", "", "новий JSON")
	input := fs.String("input", defaultInput, "вхідний JSON")
	reportPath := fs.String("report", "", "новий HTML")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(a.stdout, analyzeHelpText)
			return exitOK
		}
		return a.usageError(err.Error())
	}
	if fs.NArg() > 0 {
		return a.usageError(fmt.Sprintf("зайвий аргумент %q", fs.Arg(0)))
	}

	// Перевіряємо саме факт передавання прапорця, а не лише його значення.
	passed := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { passed[f.Name] = true })

	if passed["mode"] && *mode != modeOnline && *mode != modeOffline {
		return a.usageError(fmt.Sprintf("невідомий режим %q (потрібно online або offline)", *mode))
	}
	for name, value := range map[string]string{"save": *save, "input": *input, "report": *reportPath} {
		if passed[name] && strings.TrimSpace(value) == "" {
			return a.usageError("--" + name + " не може бути порожнім шляхом")
		}
	}

	if *mode == modeOffline {
		for _, name := range []string{"count", "subject", "seed", "save"} {
			if passed[name] {
				return a.usageError("--" + name + " заборонений у режимі offline")
			}
		}
		if passed["report"] && samePath(*input, *reportPath) {
			return a.usageError("--input і --report не можуть збігатися")
		}
		ds, err := store.Load(*input)
		if err != nil {
			return a.dataError("читання набору", err)
		}
		return a.present(modeOffline, ds, "", *reportPath)
	}

	// online
	if passed["input"] {
		return a.usageError("--input заборонений у режимі online")
	}
	if passed["save"] && passed["report"] && samePath(*save, *reportPath) {
		return a.usageError("--save і --report не можуть збігатися")
	}
	if !passed["count"] {
		return a.usageError("не передано --count")
	}
	if *count < 5 || *count > 100 {
		return a.usageError("--count має бути від 5 до 100")
	}
	if !passed["subject"] {
		return a.usageError("не передано --subject")
	}
	driver := strings.TrimSpace(*subject)
	if driver == "" {
		return a.usageError("--subject не може бути порожнім")
	}
	if utf8.RuneCountInString(driver) > 100 {
		return a.usageError("--subject не може бути довшим за 100 символів")
	}

	var values []int
	var err error
	var seedPtr *int64
	if passed["seed"] {
		s := *seed
		seedPtr = &s
		values, err = a.gen.seeded(*count, driver, s)
	} else {
		values, err = a.gen.plain(*count, driver)
	}
	if err != nil {
		return a.dataError("генерація", err)
	}
	ds := store.New(driver, values, generatorName, a.now(), seedPtr)
	return a.present(modeOnline, ds, *save, *reportPath)
}

// present — спільний шлях обох режимів: валідація → аналіз → представлення.
// Спершу файли повністю готуються в пам'яті; JSON записується першим.
func (a *app) present(mode string, ds store.Dataset, savePath, reportPath string) int {
	if err := ds.Validate(); err != nil {
		return a.dataError("валідація", err)
	}
	session, err := ds.Session()
	if err != nil {
		return a.dataError("аналіз", err)
	}
	stats := analyzer.Analyze(session)

	var jsonData, htmlData []byte
	if savePath != "" {
		if jsonData, err = store.Marshal(ds); err != nil {
			return a.dataError("підготовка JSON", err)
		}
	}
	if reportPath != "" {
		htmlData, err = report.Render(report.Build(report.Input{
			Mode:        mode,
			Generator:   ds.Source.Generator,
			ObtainedAt:  ds.Source.ObtainedAt,
			Seed:        ds.Source.Seed,
			Session:     session,
			Stats:       stats,
			GeneratedAt: a.now(),
		}))
		if err != nil {
			return a.dataError("підготовка HTML", err)
		}
	}

	a.printHeader(mode, ds)
	printAnalysis(a.stdout, session, stats)

	if savePath != "" {
		if err := store.WriteNew(savePath, jsonData); err != nil {
			return a.dataError("запис JSON", err)
		}
		fmt.Fprintf(a.stdout, "JSON збережено: %s\n", savePath)
	}
	if reportPath != "" {
		if err := store.WriteNew(reportPath, htmlData); err != nil {
			code := a.dataError("запис HTML", err)
			if savePath != "" {
				fmt.Fprintf(a.stderr, "Увага: JSON уже створено: %s; HTML не створено.\n", savePath)
			}
			return code
		}
		fmt.Fprintf(a.stdout, "HTML-звіт створено: %s\n", reportPath)
	}
	return exitOK
}

func (a *app) printHeader(mode string, ds store.Dataset) {
	seed := "не задано"
	if ds.Source.Seed != nil {
		seed = fmt.Sprint(*ds.Source.Seed)
	}
	fmt.Fprintln(a.stdout, "Режим:", mode)
	fmt.Fprintf(a.stdout, "Походження: %s, отримано %s, seed: %s\n", ds.Source.Generator, ds.Source.ObtainedAt, seed)
}

func printAnalysis(w io.Writer, session analyzer.LapSession, s analyzer.LapStatistics) {
	fmt.Fprintln(w, "Пілот:", session.Driver())
	fmt.Fprintln(w, "Часи кіл (c):")
	for _, v := range session.Laps() {
		lap, err := analyzer.SetLapDuration(v)
		if err != nil {
			fmt.Fprintf(w, " [%d мс: помилка: %v]", v, err)
			continue
		}
		fmt.Fprintf(w, " %s", analyzer.FormatLapDuration(lap))
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "Кількість: %d, сума: %d мс\n", s.Count, s.Sum)
	fmt.Fprintf(w, "Мінімум: %d мс, максимум: %d мс, середнє: %.2f мс\n", s.Min, s.Max, s.Average)
	for i, n := range s.Categories {
		fmt.Fprintf(w, "%s: %d\n", analyzer.Category(i), n)
	}
	for _, r := range s.Repeats {
		fmt.Fprintf(w, "Повтор %d мс, кількість: %d\n", r.Value, r.Count)
	}
}

func samePath(a, b string) bool {
	pa, errA := filepath.Abs(a)
	pb, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(pa, pb)
	}
	return pa == pb
}
