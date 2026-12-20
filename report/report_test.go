package report

import (
	"strings"
	"testing"
	"time"

	"github.com/yaapolinari/f1-lap-times/analyzer"
)

func build(t *testing.T, subject string, laps []int) Report {
	t.Helper()
	s, err := analyzer.NewLapSession(subject, laps)
	if err != nil {
		t.Fatal(err)
	}
	return Build(Input{
		Mode: "offline", Generator: "f1laps.Generate", ObtainedAt: "2026-12-19T14:30:00+02:00",
		Session: s, Stats: analyzer.Analyze(s), GeneratedAt: time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC),
	})
}

func TestRenderContent(t *testing.T) {
	r := build(t, "hamilton", []int{74820, 151230, 89540, 108760, 89540})
	html, err := Render(r)
	if err != nil {
		t.Fatal(err)
	}
	out := string(html)
	for _, want := range []string{"513890", "102778.00", "74820", "151230", "89540", "Повтори", "offline", "не задано",
		"2026-12-19T14:30:00", "2026-12-20T09:00:00Z", `lang="uk"`, "до 79999 мс", "від 130000 мс"} {
		if !strings.Contains(out, want) {
			t.Errorf("у звіті немає %q", want)
		}
	}
	if strings.Contains(out, "Повторів немає") {
		t.Error("повтори є, а звіт каже, що їх немає")
	}
	if strings.Count(out, "<tr>") < 5+4+1+3 { // значення + категорії + повтор + заголовки
		t.Error("замало рядків таблиць")
	}
}

func TestNoRepeatsZeroCategoryAndLongName(t *testing.T) {
	long := strings.Repeat("Д", 100)
	r := build(t, long, []int{70000, 85000, 105000, 135000, 160000})
	html, err := Render(r)
	if err != nil {
		t.Fatal(err)
	}
	out := string(html)
	if !strings.Contains(out, "Повторів немає") {
		t.Error("немає повідомлення про відсутність повторів")
	}
	if !strings.Contains(out, long) {
		t.Error("довга назва втрачена")
	}
	// лише 4 категорії, жодна не пропущена
	if len(r.Categories) != 4 {
		t.Fatal("мають бути 4 категорії")
	}
	r2 := build(t, "x", []int{60000, 180000, 60000, 180000, 120000})
	if r2.Categories[1].Count != 0 {
		t.Fatal("очікувалась нульова категорія")
	}
	html2, _ := Render(r2)
	if !strings.Contains(string(html2), "80000–99999 мс") {
		t.Error("нульова категорія відсутня у звіті")
	}
}

func TestEscaping(t *testing.T) {
	for _, subject := range []string{
		`<script>document.title='НЕБЕЗПЕЧНО'</script>`,
		`<b>Тест</b> & "дані"`,
	} {
		html, err := Render(build(t, subject, []int{70000, 85000, 105000, 135000, 160000}))
		if err != nil {
			t.Fatal(err)
		}
		out := string(html)
		if strings.Contains(out, "<script") || strings.Contains(out, "<b>Тест") {
			t.Fatalf("недовірена розмітка не екранована: %s", subject)
		}
		if !strings.Contains(out, "&lt;") || !strings.Contains(out, "&gt;") {
			t.Fatalf("немає екранованого тексту для %s", subject)
		}
	}
}

func TestBadTemplateGivesError(t *testing.T) {
	r := build(t, "x", []int{70000, 85000, 105000, 135000, 160000})
	for _, src := range []string{"{{", "{{.UnknownField}}"} {
		if out, err := render(src, r); err == nil || out != nil {
			t.Fatalf("помилку шаблону %q пропущено", src)
		}
	}
}
