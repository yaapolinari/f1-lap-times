// Package report формує самодостатній HTML-звіт через html/template.
// Статистику не обчислює: лише відображає результат пакета analyzer.
package report

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"strconv"
	"time"

	"github.com/yaapolinari/f1-lap-times/analyzer"
)

//go:embed report.tmpl.html
var templateSource string

// Підписи діапазонів категорій (лише відображення, не обчислення).
var categoryRanges = [4]string{"до 79999 мс", "80000–99999 мс", "100000–129999 мс", "від 130000 мс"}

type Input struct {
	Mode        string // режим поточного запуску: online або offline
	Generator   string // походження набору
	ObtainedAt  string // RFC 3339, з JSON
	Seed        *int64
	Session     analyzer.LapSession
	Stats       analyzer.LapStatistics
	GeneratedAt time.Time // час створення звіту
}

type LapRow struct {
	Position int
	Value    int
	Seconds  string
}

type CategoryRow struct {
	Name  string
	Range string
	Count int
}

type RepeatRow struct {
	Value int
	Count int
}

// Report — структура представлення, яку отримує шаблон.
type Report struct {
	Title         string
	VariantNumber int
	VariantName   string
	Subject       string
	Mode          string
	Origin        string
	SeedText      string
	ObtainedAt    string
	GeneratedAt   string
	Count         int
	Sum           int
	Min           int
	Max           int
	Average       string
	Laps          []LapRow
	Categories    []CategoryRow
	Repeats       []RepeatRow
	HasRepeats    bool
}

func Build(in Input) Report {
	r := Report{
		Title:         "Звіт про аналіз часів кіл",
		VariantNumber: 17,
		VariantName:   "Час кола у Формулі 1",
		Subject:       in.Session.Driver(),
		Mode:          in.Mode,
		Origin:        in.Generator,
		SeedText:      "не задано",
		ObtainedAt:    in.ObtainedAt,
		GeneratedAt:   in.GeneratedAt.Format(time.RFC3339),
		Count:         in.Stats.Count,
		Sum:           in.Stats.Sum,
		Min:           in.Stats.Min,
		Max:           in.Stats.Max,
		Average:       fmt.Sprintf("%.2f", in.Stats.Average),
		HasRepeats:    len(in.Stats.Repeats) > 0,
	}
	if in.Seed != nil {
		r.SeedText = strconv.FormatInt(*in.Seed, 10)
	}
	for i, v := range in.Session.Laps() {
		r.Laps = append(r.Laps, LapRow{Position: i + 1, Value: v, Seconds: fmt.Sprintf("%.3f", float64(v)/1000)})
	}
	for i, n := range in.Stats.Categories {
		r.Categories = append(r.Categories, CategoryRow{Name: analyzer.Category(i).String(), Range: categoryRanges[i], Count: n})
	}
	for _, rp := range in.Stats.Repeats {
		r.Repeats = append(r.Repeats, RepeatRow{Value: rp.Value, Count: rp.Count})
	}
	return r
}

// Render виконує вбудований шаблон у пам'яті; файл тут не створюється.
func Render(r Report) ([]byte, error) { return render(templateSource, r) }

func render(source string, r Report) ([]byte, error) {
	tmpl, err := template.New("report").Option("missingkey=error").Parse(source)
	if err != nil {
		return nil, fmt.Errorf("розбір шаблону: %w", err)
	}
	var out bytes.Buffer
	if err := tmpl.Execute(&out, r); err != nil {
		return nil, fmt.Errorf("виконання шаблону: %w", err)
	}
	return out.Bytes(), nil
}
