package analyzer

import (
	"reflect"
	"strings"
	"testing"
)

func TestAnalyze(t *testing.T) {
	tests := []struct {
		name       string
		laps       []int
		wantSum    int
		wantAvg    float64
		wantMin    int
		wantMax    int
		wantCats   [4]int
		wantRepeat []Repeat
	}{
		{
			name:       "типовий набір seed 42",
			laps:       []int{74820, 151230, 89540, 108760, 89540},
			wantSum:    513890,
			wantAvg:    102778,
			wantMin:    74820,
			wantMax:    151230,
			wantCats:   [4]int{1, 2, 1, 1},
			wantRepeat: []Repeat{{Value: 89540, Count: 2}},
		},
		{
			name:       "межі категорій",
			laps:       []int{79999, 80000, 99999, 100000, 129999, 130000},
			wantSum:    619997,
			wantAvg:    619997.0 / 6.0,
			wantMin:    79999,
			wantMax:    130000,
			wantCats:   [4]int{1, 2, 2, 1},
			wantRepeat: nil,
		},
		{
			name:     "межі діапазону і нульова категорія",
			laps:     []int{60000, 180000, 60000, 180000, 120000},
			wantSum:  600000,
			wantAvg:  120000,
			wantMin:  60000,
			wantMax:  180000,
			wantCats: [4]int{2, 0, 1, 2},
			wantRepeat: []Repeat{
				{Value: 60000, Count: 2},
				{Value: 180000, Count: 2},
			},
		},
		{
			name:       "без повторів",
			laps:       []int{70000, 85000, 105000, 135000, 160000},
			wantSum:    555000,
			wantAvg:    111000,
			wantMin:    70000,
			wantMax:    160000,
			wantCats:   [4]int{1, 1, 1, 2},
			wantRepeat: nil,
		},
		{
			name:     "кілька повторів",
			laps:     []int{90000, 90000, 90000, 110000, 110000},
			wantSum:  490000,
			wantAvg:  98000,
			wantMin:  90000,
			wantMax:  110000,
			wantCats: [4]int{0, 3, 2, 0},
			wantRepeat: []Repeat{
				{Value: 90000, Count: 3},
				{Value: 110000, Count: 2},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			session, err := NewLapSession("hamilton", tc.laps)
			if err != nil {
				t.Fatalf("неочікувана помилка: %v", err)
			}
			got := Analyze(session)
			if got.Sum != tc.wantSum || got.Min != tc.wantMin || got.Max != tc.wantMax {
				t.Errorf("got sum=%d min=%d max=%d, want sum=%d min=%d max=%d",
					got.Sum, got.Min, got.Max, tc.wantSum, tc.wantMin, tc.wantMax)
			}
			if got.Average != tc.wantAvg {
				t.Errorf("got avg=%v, want %v", got.Average, tc.wantAvg)
			}
			if got.Categories != tc.wantCats {
				t.Errorf("got categories=%v, want %v", got.Categories, tc.wantCats)
			}
			if !reflect.DeepEqual(got.Repeats, tc.wantRepeat) {
				t.Errorf("got repeats=%v, want %v", got.Repeats, tc.wantRepeat)
			}
		})
	}
}

func TestNewLapSessionErrors(t *testing.T) {
	tests := []struct {
		name   string
		driver string
		laps   []int
	}{
		{"порожній набір nil", "hamilton", nil},
		{"4 значення", "hamilton", []int{70000, 80000, 90000, 100000}},
		{"101 значення", "hamilton", make([]int, 101)},
		{"значення 59999", "hamilton", []int{59999, 80000, 90000, 100000, 110000}},
		{"значення 180001", "hamilton", []int{70000, 80000, 90000, 100000, 180001}},
		{"driver з пробілів", "   ", []int{70000, 80000, 90000, 100000, 110000}},
		{"driver із 101 символу", strings.Repeat("a", 101), []int{70000, 80000, 90000, 100000, 110000}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewLapSession(tc.driver, tc.laps); err == nil {
				t.Errorf("очікувалася помилка для випадку %q, але отримано nil", tc.name)
			}
		})
	}
}
