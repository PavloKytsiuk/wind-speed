package analyzer

import (
	"math"
	"testing"
)

func almostEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestWindSeriesAnalyze(t *testing.T) {
	tests := []struct {
		name           string
		city           string
		speeds         []float64
		wantCity       string
		wantCount      int
		wantMin        float64
		wantMax        float64
		wantSum        float64
		wantAverage    float64
		wantCategories []CategoryStat
		wantRepeats    []RepeatStat
	}{
		{
			name:        "стандартна вибірка з граничними значеннями та повтором",
			city:        "  Вінниця  ",
			speeds:      []float64{0.0, 5.0, 18.5, 30.0, 45.5, 18.5},
			wantCity:    "Вінниця",
			wantCount:   6,
			wantMin:     0.0,
			wantMax:     45.5,
			wantSum:     117.5,
			wantAverage: 117.5 / 6.0,
			wantCategories: []CategoryStat{
				{Name: "Штиль", RangeLabel: "<= 5", Count: 2},
				{Name: "Слабкий", RangeLabel: "5.1 - 30", Count: 3},
				{Name: "Помірний", RangeLabel: "30.1 - 60", Count: 1},
				{Name: "Сильний", RangeLabel: "> 60", Count: 0},
			},
			wantRepeats: []RepeatStat{
				{Value: 18.5, Count: 2},
			},
		},
		{
			name:        "вибірка без повторів із верхньою межею 150 км/год",
			city:        "Київ",
			speeds:      []float64{10.0, 25.0, 60.0, 75.0, 150.0},
			wantCity:    "Київ",
			wantCount:   5,
			wantMin:     10.0,
			wantMax:     150.0,
			wantSum:     320.0,
			wantAverage: 64.0,
			wantCategories: []CategoryStat{
				{Name: "Штиль", RangeLabel: "<= 5", Count: 0},
				{Name: "Слабкий", RangeLabel: "5.1 - 30", Count: 2},
				{Name: "Помірний", RangeLabel: "30.1 - 60", Count: 1},
				{Name: "Сильний", RangeLabel: "> 60", Count: 2},
			},
			wantRepeats: nil,
		},
		{
			name:        "кілька повторів зі збереженням порядку першої появи",
			city:        "Львів",
			speeds:      []float64{65.0, 12.0, 65.0, 12.0, 65.0},
			wantCity:    "Львів",
			wantCount:   5,
			wantMin:     12.0,
			wantMax:     65.0,
			wantSum:     219.0,
			wantAverage: 43.8,
			wantCategories: []CategoryStat{
				{Name: "Штиль", RangeLabel: "<= 5", Count: 0},
				{Name: "Слабкий", RangeLabel: "5.1 - 30", Count: 2},
				{Name: "Помірний", RangeLabel: "30.1 - 60", Count: 0},
				{Name: "Сильний", RangeLabel: "> 60", Count: 3},
			},
			wantRepeats: []RepeatStat{
				{Value: 65.0, Count: 3},
				{Value: 12.0, Count: 2},
			},
		},
	}

	const eps = 1e-9

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			series, err := NewWindSeries(tc.city, tc.speeds)
			if err != nil {
				t.Fatalf("неочікувана помилка NewWindSeries: %v", err)
			}

			report := series.Analyze()

			if report.City != tc.wantCity {
				t.Errorf("City = %q, очікувалося %q", report.City, tc.wantCity)
			}
			if report.Count != tc.wantCount {
				t.Errorf("Count = %d, очікувалося %d", report.Count, tc.wantCount)
			}
			if !almostEqual(report.Min, tc.wantMin, eps) {
				t.Errorf("Min = %.6f, очікувалося %.6f", report.Min, tc.wantMin)
			}
			if !almostEqual(report.Max, tc.wantMax, eps) {
				t.Errorf("Max = %.6f, очікувалося %.6f", report.Max, tc.wantMax)
			}
			if !almostEqual(report.Sum, tc.wantSum, eps) {
				t.Errorf("Sum = %.6f, очікувалося %.6f", report.Sum, tc.wantSum)
			}
			if !almostEqual(report.Average, tc.wantAverage, eps) {
				t.Errorf("Average = %.6f, очікувалося %.6f", report.Average, tc.wantAverage)
			}

			if len(report.Categories) != len(tc.wantCategories) {
				t.Fatalf("кількість категорій = %d, очікувалося %d", len(report.Categories), len(tc.wantCategories))
			}
			for i, gotCat := range report.Categories {
				wantCat := tc.wantCategories[i]
				if gotCat != wantCat {
					t.Errorf("Categories[%d] = %+v, очікувалося %+v", i, gotCat, wantCat)
				}
			}

			if len(report.Repeats) != len(tc.wantRepeats) {
				t.Fatalf("кількість повторів = %d, очікувалося %d", len(report.Repeats), len(tc.wantRepeats))
			}
			for i, gotRep := range report.Repeats {
				wantRep := tc.wantRepeats[i]
				if !almostEqual(gotRep.Value, wantRep.Value, eps) || gotRep.Count != wantRep.Count {
					t.Errorf("Repeats[%d] = %+v, очікувалося %+v", i, gotRep, wantRep)
				}
			}
		})
	}
}

func TestNewWindSeriesValidation(t *testing.T) {
	runes := make([]rune, MaxCityLength+1)
	for i := range runes {
		runes[i] = 'А'
	}
	tooLongCity := string(runes)

	tests := []struct {
		name   string
		city   string
		speeds []float64
	}{
		{
			name:   "порожня назва міста",
			city:   "   ",
			speeds: []float64{10.0, 20.0, 30.0},
		},
		{
			name:   "перевищення довжини назви міста понад 100 символів",
			city:   tooLongCity,
			speeds: []float64{10.0, 20.0, 30.0},
		},
		{
			name:   "порожній зріз швидкостей",
			city:   "Вінниця",
			speeds: []float64{},
		},
		{
			name:   "від'ємна швидкість вітру",
			city:   "Вінниця",
			speeds: []float64{12.0, -0.1, 25.0},
		},
		{
			name:   "швидкість більша за 150 км/год",
			city:   "Вінниця",
			speeds: []float64{12.0, 150.1, 25.0},
		},
		{
			name:   "нечислове значення NaN",
			city:   "Вінниця",
			speeds: []float64{12.0, math.NaN(), 25.0},
		},
		{
			name:   "нескінченність Inf",
			city:   "Вінниця",
			speeds: []float64{12.0, math.Inf(1), 25.0},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			series, err := NewWindSeries(tc.city, tc.speeds)
			if err == nil {
				t.Errorf("очікувалася помилка валідації, але отримано серію: %+v", series)
			}
		})
	}
}

func TestWindSeriesDefensiveCopy(t *testing.T) {
	input := []float64{5.0, 15.0, 25.0, 35.0, 45.0}
	series, err := NewWindSeries("Вінниця", input)
	if err != nil {
		t.Fatalf("неочікувана помилка: %v", err)
	}

	input[0] = 140.0
	got := series.Speeds()
	if got[0] != 5.0 {
		t.Fatalf("внутрішній зріз змінився після модифікації вхідного масиву: got[0] = %.1f", got[0])
	}

	got[1] = 130.0
	if series.Speeds()[1] != 15.0 {
		t.Fatalf("внутрішній зріз змінився через повернену копію Speeds()")
	}
}
