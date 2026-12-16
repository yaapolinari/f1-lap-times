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
		return "╨┤╤Г╨╢╨╡ ╤И╨▓╨╕╨┤╨║╨╡"
	case Fast:
		return "╤И╨▓╨╕╨┤╨║╨╡"
	case Medium:
		return "╤Б╨╡╤А╨╡╨┤╨╜╤Ф"
	case Slow:
		return "╨┐╨╛╨▓╤Ц╨╗╤М╨╜╨╡"
	default:
		return "╨╜╨╡╨▓╤Ц╨┤╨╛╨╝╨╛"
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
		return LapSession{}, errors.New("╤Ц╨╝'╤П ╨┐╤Ц╨╗╨╛╤В╨░ ╨╜╨╡ ╨╝╨╛╨╢╨╡ ╨▒╤Г╤В╨╕ ╨┐╨╛╤А╨╛╨╢╨╜╤Ц╨╝")
	}
	if utf8.RuneCountInString(trimmed) > 100 {
		return LapSession{}, errors.New("╤Ц╨╝'╤П ╨┐╤Ц╨╗╨╛╤В╨░ ╨╜╨╡ ╨╝╨╛╨╢╨╡ ╨┐╨╡╤А╨╡╨▓╨╕╤Й╤Г╨▓╨░╤В╨╕ 100 ╤Б╨╕╨╝╨▓╨╛╨╗╤Ц╨▓")
	}
	if len(laps) < 5 || len(laps) > 100 {
		return LapSession{}, fmt.Errorf("╨║╤Ц╨╗╤М╨║╤Ц╤Б╤В╤М ╨╖╨╜╨░╤З╨╡╨╜╤М ╨╝╨░╤Ф ╨▒╤Г╤В╨╕ ╨▓╤Ц╨┤ 5 ╨┤╨╛ 100, ╨╛╤В╤А╨╕╨╝╨░╨╜╨╛ %d", len(laps))
	}

	copied := make([]int, len(laps))
	for i, v := range laps {
		if v < 60000 || v > 180000 {
			return LapSession{}, fmt.Errorf("╨╖╨╜╨░╤З╨╡╨╜╨╜╤П %d ╨╝╤Б ╨▓╨╕╤Е╨╛╨┤╨╕╤В╤М ╨╖╨░ ╨╝╨╡╨╢╤Ц 60000тАУ180000 ╨╝╤Б", v)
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
