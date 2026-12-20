package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var fixedLaps = []int{74820, 151230, 89540, 108760, 89540}

type fake struct{ plain, seeded int }

func (f *fake) generator() generator {
	return generator{
		plain:  func(int, string) ([]int, error) { f.plain++; return append([]int(nil), fixedLaps...), nil },
		seeded: func(int, string, int64) ([]int, error) { f.seeded++; return append([]int(nil), fixedLaps...), nil },
	}
}

func newApp(t *testing.T) (*app, *bytes.Buffer, *bytes.Buffer, *fake) {
	t.Helper()
	var out, errb bytes.Buffer
	f := &fake{}
	a := &app{stdout: &out, stderr: &errb, gen: f.generator(),
		now: func() time.Time { return time.Date(2026, 12, 19, 14, 30, 0, 0, time.FixedZone("EET", 2*3600)) }}
	return a, &out, &errb, f
}

func analysis(out string) string {
	i := strings.Index(out, "Пілот:")
	if i < 0 {
		return ""
	}
	b := out[i:]
	if k := strings.Index(b, "JSON збережено"); k >= 0 {
		b = b[:k]
	}
	if k := strings.Index(b, "HTML-звіт створено"); k >= 0 {
		b = b[:k]
	}
	return b
}

func TestOldOnlineCallWithoutMode(t *testing.T) {
	t.Chdir(t.TempDir())
	a, out, errb, f := newApp(t)
	if code := a.run([]string{"--", "analyze", "--count", "5", "--subject", "hamilton"}); code != 0 {
		t.Fatal(code, errb.String())
	}
	if f.plain != 1 || !strings.Contains(out.String(), "Кількість: 5, сума: 513890 мс") {
		t.Fatal(out.String())
	}
	entries, _ := os.ReadDir(".")
	if len(entries) != 0 {
		t.Fatal("без --save/--report файли не створюються")
	}
}

func TestOnlineSaveThenOfflineSameResultWithoutGenerator(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	a, out1, errb, _ := newApp(t)
	args := []string{"analyze", "--mode", "online", "--count", "5", "--subject", "hamilton", "--seed", "0",
		"--save", "dataset.json", "--report", "report-online.html"}
	if code := a.run(args); code != 0 {
		t.Fatal(code, errb.String())
	}
	raw, _ := os.ReadFile("dataset.json")
	if !strings.Contains(string(raw), `"seed": 0`) {
		t.Fatalf("seed 0 не збережено: %s", raw)
	}

	// «Новий процес»: новий app із генератором, який не можна викликати.
	b, out2, errb2, g := newApp(t)
	if code := b.run([]string{"analyze", "--mode", "offline", "--report", "report-offline.html"}); code != 0 {
		t.Fatal(code, errb2.String())
	}
	if g.plain+g.seeded != 0 {
		t.Fatal("в offline викликано генератор")
	}
	if analysis(out1.String()) != analysis(out2.String()) || analysis(out2.String()) == "" {
		t.Fatalf("результати різні:\n%s\n---\n%s", analysis(out1.String()), analysis(out2.String()))
	}
	for _, p := range []string{"report-online.html", "report-offline.html"} {
		html, err := os.ReadFile(p)
		if err != nil || !strings.Contains(string(html), "513890") || !strings.Contains(string(html), "hamilton") {
			t.Fatalf("звіт %s неповний: %v", p, err)
		}
	}
}

func TestOfflineExplicitInput(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	a, _, errb, _ := newApp(t)
	if code := a.run([]string{"analyze", "--count", "5", "--subject", "h", "--save", "x.json"}); code != 0 {
		t.Fatal(code, errb.String())
	}
	b, out, errb2, g := newApp(t)
	if code := b.run([]string{"analyze", "--mode", "offline", "--input", "x.json"}); code != 0 || g.plain != 0 {
		t.Fatal(code, errb2.String())
	}
	if !strings.Contains(out.String(), "Режим: offline") {
		t.Fatal(out.String())
	}
}

func TestUsageErrorsCreateNoFiles(t *testing.T) {
	cases := map[string][]string{
		"offline+count":   {"analyze", "--mode", "offline", "--count", "20"},
		"offline+seed":    {"analyze", "--mode", "offline", "--seed", "42"},
		"offline+subject": {"analyze", "--mode", "offline", "--subject", "h"},
		"offline+save":    {"analyze", "--mode", "offline", "--save", "a.json"},
		"online+input":    {"analyze", "--count", "5", "--subject", "h", "--input", "a.json"},
		"unknown mode":    {"analyze", "--mode", "foo", "--count", "5", "--subject", "h"},
		"empty mode":      {"analyze", "--mode", "", "--count", "5", "--subject", "h"},
		"empty save":      {"analyze", "--count", "5", "--subject", "h", "--save", ""},
		"empty report":    {"analyze", "--count", "5", "--subject", "h", "--report", " "},
		"empty input":     {"analyze", "--mode", "offline", "--input", ""},
		"same paths":      {"analyze", "--count", "5", "--subject", "h", "--save", "a.json", "--report", "./a.json"},
		"input=report":    {"analyze", "--mode", "offline", "--input", "a.json", "--report", "a.json"},
		"positional":      {"analyze", "--count", "5", "--subject", "h", "extra"},
		"unknown flag":    {"analyze", "--count", "5", "--subject", "h", "--verbose"},
		"count 4":         {"analyze", "--count", "4", "--subject", "h", "--save", "a.json"},
		"count 101":       {"analyze", "--count", "101", "--subject", "h", "--save", "a.json"},
		"no subject":      {"analyze", "--count", "5"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			a, _, _, f := newApp(t)
			if code := a.run(args); code != 2 {
				t.Fatalf("код %d, очікувався 2", code)
			}
			if f.plain+f.seeded != 0 {
				t.Fatal("генератор викликано при помилці CLI")
			}
			if entries, _ := os.ReadDir("."); len(entries) != 0 {
				t.Fatal("створено файли")
			}
		})
	}
}

func TestInputFileErrorsGiveCode1(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	os.WriteFile("broken.json", []byte("{"), 0o600)
	for name, path := range map[string]string{"missing": "missing.json", "directory": ".", "broken": "broken.json"} {
		a, _, errb, f := newApp(t)
		if code := a.run([]string{"analyze", "--mode", "offline", "--input", path}); code != 1 {
			t.Fatalf("%s: код %d", name, code)
		}
		if f.plain+f.seeded != 0 || errb.Len() == 0 {
			t.Fatalf("%s: генератор викликано або немає повідомлення", name)
		}
	}
	// типовий dataset.json відсутній
	a, _, _, _ := newApp(t)
	if code := a.run([]string{"analyze", "--mode", "offline"}); code != 1 {
		t.Fatalf("код %d", code)
	}
}

func TestExistingOutputsAreNotOverwritten(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	os.WriteFile("old.json", []byte("старе"), 0o600)
	os.WriteFile("old.html", []byte("старе"), 0o600)
	a, _, _, _ := newApp(t)
	if code := a.run([]string{"analyze", "--count", "5", "--subject", "h", "--save", "old.json"}); code != 1 {
		t.Fatalf("код %d", code)
	}
	if code := a.run([]string{"analyze", "--count", "5", "--subject", "h", "--report", "old.html"}); code != 1 {
		t.Fatalf("код %d", code)
	}
	for _, p := range []string{"old.json", "old.html"} {
		if raw, _ := os.ReadFile(p); string(raw) != "старе" {
			t.Fatalf("%s змінено", p)
		}
	}
}

func TestJSONSavedButHTMLFails(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	a, out, errb, _ := newApp(t)
	code := a.run([]string{"analyze", "--count", "5", "--subject", "h", "--save", "ok.json",
		"--report", filepath.Join("missing-dir", "r.html")})
	if code != 1 {
		t.Fatalf("код %d", code)
	}
	if _, err := os.Stat("ok.json"); err != nil {
		t.Fatal("JSON має бути створено")
	}
	if !strings.Contains(errb.String(), "JSON уже створено: ok.json") {
		t.Fatalf("немає повідомлення про створений JSON: %s", errb.String())
	}
	if strings.Contains(out.String(), "HTML-звіт створено") {
		t.Fatal("повідомлено про успіх HTML")
	}
}

func TestHelpAndVersion(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"version"}, {"analyze", "-h"}} {
		a, out, errb, _ := newApp(t)
		if code := a.run(args); code != 0 || out.Len() == 0 || errb.Len() != 0 {
			t.Fatalf("%v: код %d", args, code)
		}
	}
	a, out, _, _ := newApp(t)
	a.run([]string{"help"})
	if !strings.Contains(out.String(), "--mode") || !strings.Contains(out.String(), "dataset.json") {
		t.Fatal("довідка не описує нові режими")
	}
}
