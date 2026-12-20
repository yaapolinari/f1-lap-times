package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var fixed = []int{74820, 151230, 89540, 108760, 89540}

const valid = `{
  "schemaVersion": 1,
  "variant": 17,
  "subject": "hamilton",
  "unit": "ms",
  "source": {"generator": "f1laps.Generate", "obtainedAt": "2026-12-19T14:30:00+02:00", "seed": 42},
  "laps": [74820, 151230, 89540, 108760, 89540]
}`

func TestRoundTripKeepsValuesOrderRepeatsAndSeed(t *testing.T) {
	at := time.Date(2026, 12, 19, 14, 30, 0, 0, time.FixedZone("EET", 2*3600))
	zero, forty := int64(0), int64(42)
	for name, seed := range map[string]*int64{"none": nil, "zero": &zero, "42": &forty} {
		t.Run(name, func(t *testing.T) {
			data, err := Marshal(New("hamilton", fixed, "f1laps.Generate", at, seed))
			if err != nil {
				t.Fatal(err)
			}
			got, err := Decode(strings.NewReader(string(data)))
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Laps) != 5 || got.Laps[2] != 89540 || got.Laps[4] != 89540 || got.Laps[0] != 74820 {
				t.Fatalf("значення чи порядок змінено: %v", got.Laps)
			}
			if got.Source.ObtainedAt != "2026-12-19T14:30:00+02:00" || got.Subject != "hamilton" {
				t.Fatalf("метадані змінено: %+v", got)
			}
			if (seed == nil) != (got.Source.Seed == nil) || (seed != nil && *seed != *got.Source.Seed) {
				t.Fatalf("seed не збережено: %v", got.Source.Seed)
			}
			if seed == nil && strings.Contains(string(data), `"seed"`) {
				t.Fatal("відсутній seed не має потрапляти в JSON")
			}
		})
	}
}

func TestCountBounds(t *testing.T) {
	at := time.Now()
	mk := func(n int) []int {
		l := make([]int, n)
		for i := range l {
			l[i] = 70000 + i
		}
		return l
	}
	for _, n := range []int{5, 100} {
		if err := New("x", mk(n), "g", at, nil).Validate(); err != nil {
			t.Errorf("%d значень мали б прийматися: %v", n, err)
		}
	}
	for _, n := range []int{4, 101} {
		if err := New("x", mk(n), "g", at, nil).Validate(); err == nil {
			t.Errorf("%d значень мали б відхилятися", n)
		}
	}
}

func TestDecodeAcceptsValidAndTrailingWhitespace(t *testing.T) {
	if _, err := Decode(strings.NewReader(valid + " \n\t ")); err != nil {
		t.Fatal(err)
	}
}

func TestDecodeRejects(t *testing.T) {
	cases := map[string]string{
		"empty":         "",
		"broken":        "{",
		"null":          "null",
		"unknown field": strings.Replace(valid, `"variant"`, `"extra": 1, "variant"`, 1),
		"second doc":    valid + " {}",
		"trailing text": valid + " сторонній текст",
		"bad version":   strings.Replace(valid, `"schemaVersion": 1`, `"schemaVersion": 2`, 1),
		"other variant": strings.Replace(valid, `"variant": 17`, `"variant": 5`, 1),
		"bad unit":      strings.Replace(valid, `"ms"`, `"s"`, 1),
		"bad time":      strings.Replace(valid, "2026-12-19T14:30:00+02:00", "учора", 1),
		"time no zone":  strings.Replace(valid, "2026-12-19T14:30:00+02:00", "2026-12-19T14:30:00", 1),
		"wrong type":    strings.Replace(valid, `74820,`, `"74820",`, 1),
		"out of range":  strings.Replace(valid, `74820,`, `59999,`, 1),
		"too high":      strings.Replace(valid, `74820,`, `180001,`, 1),
		"empty subject": strings.Replace(valid, `"hamilton"`, `"  "`, 1),
		"missing laps":  strings.Replace(valid, `"laps": [74820, 151230, 89540, 108760, 89540]`, `"x": 0`, 1),
		"empty gen":     strings.Replace(valid, `"f1laps.Generate"`, `""`, 1),
		"too large":     strings.Repeat(" ", MaxBytes+1),
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Decode(strings.NewReader(raw)); err == nil {
				t.Fatal("некоректні дані прийнято")
			}
		})
	}
}

func TestWriteNewDoesNotOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.json")
	if err := WriteNew(path, []byte("старе")); err != nil {
		t.Fatal(err)
	}
	if err := WriteNew(path, []byte("нове")); err == nil {
		t.Fatal("перезапис дозволено")
	}
	raw, _ := os.ReadFile(path)
	if string(raw) != "старе" {
		t.Fatalf("файл змінено: %q", raw)
	}
}

func TestWriteNewMissingParentAndEmptyPath(t *testing.T) {
	dir := t.TempDir()
	if err := WriteNew(filepath.Join(dir, "no", "a.json"), []byte("x")); err == nil {
		t.Fatal("очікувалась помилка відсутнього каталогу")
	}
	if _, err := os.Stat(filepath.Join(dir, "no")); !os.IsNotExist(err) {
		t.Fatal("каталог створено неявно")
	}
	if err := WriteNew("  ", []byte("x")); err == nil {
		t.Fatal("порожній шлях прийнято")
	}
}

func TestLoadMissingAndDirectory(t *testing.T) {
	dir := t.TempDir()
	if _, err := Load(filepath.Join(dir, "missing.json")); err == nil {
		t.Fatal("відсутній файл прийнято")
	}
	if _, err := Load(dir); err == nil {
		t.Fatal("каталог прийнято як файл")
	}
	path := filepath.Join(dir, "ok.json")
	if err := os.WriteFile(path, []byte(valid), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err != nil {
		t.Fatal(err)
	}
}
