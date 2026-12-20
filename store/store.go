// Package store відповідає за JSON-контракт набору: читання, перевірку,
// серіалізацію та безпечний запис нового файла. Пакет не друкує й не викликає os.Exit.
package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/yaapolinari/f1-lap-times/analyzer"
)

const (
	SchemaVersion = 1
	VariantID     = 17
	UnitMS        = "ms"
	MaxBytes      = 1 << 20 // 1 MiB
)

// Source описує походження набору. Seed — вказівник, щоб відрізняти
// «seed не задано» (nil, поле відсутнє) від значення 0.
type Source struct {
	Generator  string `json:"generator"`
	ObtainedAt string `json:"obtainedAt"`
	Seed       *int64 `json:"seed,omitempty"`
}

// Dataset — первинні дані. Кількість, сума, середнє тощо не зберігаються.
type Dataset struct {
	SchemaVersion int    `json:"schemaVersion"`
	Variant       int    `json:"variant"`
	Subject       string `json:"subject"`
	Unit          string `json:"unit"`
	Source        Source `json:"source"`
	Laps          []int  `json:"laps"`
}

// New створює набір; значення копіюються.
func New(subject string, laps []int, generator string, obtainedAt time.Time, seed *int64) Dataset {
	var s *int64
	if seed != nil {
		v := *seed
		s = &v
	}
	return Dataset{
		SchemaVersion: SchemaVersion,
		Variant:       VariantID,
		Subject:       subject,
		Unit:          UnitMS,
		Source:        Source{Generator: generator, ObtainedAt: obtainedAt.Format(time.RFC3339), Seed: s},
		Laps:          append([]int(nil), laps...),
	}
}

// ObtainedTime розбирає час отримання набору (RFC 3339 із часовим поясом).
func (d Dataset) ObtainedTime() (time.Time, error) {
	return time.Parse(time.RFC3339, d.Source.ObtainedAt)
}

// Session застосовує предметні правила ЛР №3 (конструктор пакета analyzer).
func (d Dataset) Session() (analyzer.LapSession, error) {
	return analyzer.NewLapSession(d.Subject, d.Laps)
}

// Validate перевіряє схему, метадані та предметні правила.
func (d Dataset) Validate() error {
	if d.SchemaVersion != SchemaVersion {
		return fmt.Errorf("непідтримувана версія схеми %d (потрібна %d)", d.SchemaVersion, SchemaVersion)
	}
	if d.Variant != VariantID {
		return fmt.Errorf("набір іншого варіанта: %d (потрібен %d)", d.Variant, VariantID)
	}
	if d.Unit != UnitMS {
		return fmt.Errorf("непідтримувана одиниця %q (потрібна %q)", d.Unit, UnitMS)
	}
	if strings.TrimSpace(d.Source.Generator) == "" {
		return errors.New("source.generator не може бути порожнім")
	}
	if _, err := d.ObtainedTime(); err != nil {
		return fmt.Errorf("source.obtainedAt має бути RFC 3339 із часовим поясом: %w", err)
	}
	if _, err := d.Session(); err != nil {
		return fmt.Errorf("предметні правила: %w", err)
	}
	return nil
}

// Marshal перевіряє набір і повертає JSON у пам'яті (файл не створюється).
func Marshal(d Dataset) ([]byte, error) {
	if err := d.Validate(); err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("серіалізація JSON: %w", err)
	}
	return append(data, '\n'), nil
}

// Decode читає не більше MaxBytes, вимагає один JSON-документ,
// відхиляє невідомі поля й виконує повну валідацію.
func Decode(r io.Reader) (Dataset, error) {
	raw, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return Dataset{}, fmt.Errorf("читання даних: %w", err)
	}
	if len(raw) > MaxBytes {
		return Dataset{}, fmt.Errorf("файл перевищує ліміт %d байтів", MaxBytes)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var d Dataset
	if err := dec.Decode(&d); err != nil {
		return Dataset{}, fmt.Errorf("декодування JSON: %w", err)
	}
	var extra json.RawMessage
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return Dataset{}, errors.New("після набору дозволено лише пробіли: знайдено другий документ або сторонній текст")
	}
	if err := d.Validate(); err != nil {
		return Dataset{}, err
	}
	return d, nil
}

// Load читає явно вказаний файл. Генератор не викликається.
func Load(path string) (Dataset, error) {
	f, err := os.Open(path)
	if err != nil {
		return Dataset{}, fmt.Errorf("відкриття %q: %w", path, err)
	}
	if info, statErr := f.Stat(); statErr == nil && info.IsDir() {
		_ = f.Close()
		return Dataset{}, fmt.Errorf("%q є каталогом, а не файлом", path)
	}
	d, decErr := Decode(f)
	closeErr := f.Close()
	if decErr != nil {
		return Dataset{}, fmt.Errorf("читання %q: %w", path, decErr)
	}
	if closeErr != nil {
		return Dataset{}, fmt.Errorf("закриття %q: %w", path, closeErr)
	}
	return d, nil
}

// WriteNew створює НОВИЙ файл (O_EXCL: наявний не замінюється), перевіряє
// запис і закриття; неповний файл, створений цим викликом, прибирає.
// Батьківські каталоги не створюються. Це не гарантія атомарності на всіх ОС.
func WriteNew(path string, content []byte) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("порожній шлях")
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("створення %q: %w", path, err)
	}
	n, writeErr := f.Write(content)
	if writeErr == nil && n != len(content) {
		writeErr = io.ErrShortWrite
	}
	if err := errors.Join(writeErr, f.Close()); err != nil {
		cleanupErr := os.Remove(path)
		if cleanupErr != nil {
			cleanupErr = fmt.Errorf("прибирання %q: %w", path, cleanupErr)
		}
		return fmt.Errorf("запис %q: %w", path, errors.Join(err, cleanupErr))
	}
	return nil
}
