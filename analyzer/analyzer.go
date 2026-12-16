package analyzer

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

type Category int

const (
	VeryFast Category = iota
	Fast
	Medium
	Slow
)

func (c Category) String() string {
	switch c {
	case VeryFast:
		return "дуже швидке"
	case Fast:
		return "швидке"
	case Medium:
		return "середнє"
	case Slow:
		return "повільне"
	default:
		return "невідомо"
	}
}

type Repeat struct {
	Value int
	Count int
}

type LapSession struct {
	driver string
	laps   []int
}

func NewLapSession(driver string, laps []int) (LapSession, error) {
	trimmed := strings.TrimSpace(driver)
	if trimmed == "" {
		return LapSession{}, errors.New("ім'я пілота не може бути порожнім")
	}
	if utf8.RuneCountInString(trimmed) > 100 {
		return LapSession{}, errors.New("ім'я пілота не може перевищувати 100 символів")
	}
	if len(laps) < 5 || len(laps) > 100 {
		return LapSession{}, fmt.Errorf("кількість значень має бути від 5 до 100, отримано %d", len(laps))
	}

	copied := make([]int, len(laps))
	for i, v := range laps {
		if v < 60000 || v > 180000 {
			return LapSession{}, fmt.Errorf("значення %d мс виходить за межі 60000–180000 мс", v)
		}
		copied[i] = v
	}

	return LapSession{
		driver: trimmed,
		laps:   copied,
	}, nil
}

func (s LapSession) Driver() string {
	return s.driver
}

func (s LapSession) Laps() []int {
	out := make([]int, len(s.laps))
	copy(out, s.laps)
	return out
}

type LapStatistics struct {
	Count      int
	Sum        int
	Min        int
	Max        int
	Average    float64
	Categories [4]int
	Repeats    []Repeat
}

func ClassifyLap(ms int) Category {
	switch {
	case ms <= 79999:
		return VeryFast
	case ms <= 99999:
		return Fast
	case ms <= 129999:
		return Medium
	default:
		return Slow
	}
}

func Analyze(s LapSession) LapStatistics {
	laps := s.laps
	if len(laps) == 0 {
		return LapStatistics{}
	}

	stats := LapStatistics{
		Count: len(laps),
		Min:   laps[0],
		Max:   laps[0],
	}

	counts := make(map[int]int, len(laps))
	var order []int

	for _, v := range laps {
		stats.Sum += v
		if v < stats.Min {
			stats.Min = v
		}
		if v > stats.Max {
			stats.Max = v
		}
		cat := ClassifyLap(v)
		stats.Categories[cat]++

		if counts[v] == 0 {
			order = append(order, v)
		}
		counts[v]++
	}

	stats.Average = float64(stats.Sum) / float64(stats.Count)

	for _, v := range order {
		if counts[v] >= 2 {
			stats.Repeats = append(stats.Repeats, Repeat{
				Value: v,
				Count: counts[v],
			})
		}
	}

	return stats
}

const (
	minLapMillis = 60_000  // 1 хвилина
	maxLapMillis = 180_000 // 3 хвилини
)

var ErrInvalidLapDuration = errors.New("lap duration must be between 60000 and 180000 ms")

type LapDuration struct {
	Minutes int
	Seconds int
	Millis  int
}

func SetLapDuration(totalMillis int) (LapDuration, error) {
	if totalMillis < minLapMillis || totalMillis > maxLapMillis {
		return LapDuration{}, ErrInvalidLapDuration
	}

	minutes := totalMillis / 60_000
	remAfterMin := totalMillis % 60_000
	seconds := remAfterMin / 1_000
	millis := remAfterMin % 1_000

	return LapDuration{
		Minutes: minutes,
		Seconds: seconds,
		Millis:  millis,
	}, nil
}

func FormatLapDuration(d LapDuration) string {
	return fmt.Sprintf("%d:%02d.%03d", d.Minutes, d.Seconds, d.Millis)
}
