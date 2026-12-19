package nutrition

import (
	"math"
	"sort"
)

// WeightSummary summarizes the most recent weigh-in and delta from the prior weigh-in.
type WeightSummary struct {
	CurrentKg  float64  `json:"currentKg"`
	PreviousKg *float64 `json:"previousKg,omitempty"`
	DeltaKg    *float64 `json:"deltaKg,omitempty"`
}

// SortWeightLogsDesc returns a copy of logs sorted newest date first.
func SortWeightLogsDesc(logs []WeightLog) []WeightLog {
	out := make([]WeightLog, len(logs))
	copy(out, logs)
	sort.Slice(out, func(i, j int) bool {
		return out[i].Date > out[j].Date
	})
	return out
}

// SortWeightLogsAsc returns a copy of logs sorted oldest date first (for plotting).
func SortWeightLogsAsc(logs []WeightLog) []WeightLog {
	out := make([]WeightLog, len(logs))
	copy(out, logs)
	sort.Slice(out, func(i, j int) bool {
		return out[i].Date < out[j].Date
	})
	return out
}

// SummarizeWeightLogs computes latest weight and 1-decimal delta; expects descending dates or sorts defensively.
func SummarizeWeightLogs(logs []WeightLog) *WeightSummary {
	if len(logs) == 0 {
		return nil
	}
	sorted := SortWeightLogsDesc(logs)
	current := sorted[0].WeightKg
	if len(sorted) == 1 {
		return &WeightSummary{CurrentKg: current}
	}
	prev := sorted[1].WeightKg
	delta := math.Round((current-prev)*10.0) / 10.0
	return &WeightSummary{
		CurrentKg:  current,
		PreviousKg: &prev,
		DeltaKg:    &delta,
	}
}

// CalcDietReferenceWeightKg returns start weight for week 1, or previous plan-week log mean for week 2+.
// Falls back to fallbackWeightKg when the previous plan week has no weigh-in logs.
func CalcDietReferenceWeightKg(logs []WeightLog, dietStartISO string, currentWeek int, fallbackWeightKg float64) float64 {
	if dietStartISO == "" || currentWeek <= 1 {
		return fallbackWeightKg
	}
	startDate := NormalizeISODate(dietStartISO)
	prevWeekStart := AddDays(startDate, (currentWeek-2)*7)
	currWeekStart := AddDays(prevWeekStart, 7)

	var sum float64
	var count int
	for _, log := range logs {
		d := NormalizeISODate(log.Date)
		if d >= prevWeekStart && d < currWeekStart {
			sum += log.WeightKg
			count++
		}
	}
	if count == 0 {
		return fallbackWeightKg
	}
	return sum / float64(count)
}

// WeightChartSeries holds chronologically ordered series ready for base/plot rendering.
type WeightChartSeries struct {
	Dates        []string
	Labels       []string
	ActualValues []float64
	TargetMax    []float64
	TargetMin    []float64
	IdealLine    []float64
	MinY         float64
	MaxY         float64
}

// BuildWeightChartSeries prepares actual weight points and target weight reference curves in unit.
func BuildWeightChartSeries(pet PetProfile, logs []WeightLog, unit WeightUnit) WeightChartSeries {
	sorted := SortWeightLogsAsc(logs)
	n := len(sorted)
	if n == 0 {
		return WeightChartSeries{}
	}

	dates := make([]string, n)
	labels := make([]string, n)
	actual := make([]float64, n)
	targetMax := make([]float64, n)
	targetMin := make([]float64, n)
	idealLine := make([]float64, n)

	startDate := NormalizeISODate(pet.DietStartDate)
	if startDate == "" {
		startDate = sorted[0].Date
	}
	startKg := pet.WeightKg
	if pet.DietStartWeightKg != nil && *pet.DietStartWeightKg > 0 {
		startKg = *pet.DietStartWeightKg
	} else {
		startKg = sorted[0].WeightKg
	}

	idealKg := pet.IdealWeightKg
	minY := math.Inf(1)
	maxY := math.Inf(-1)

	for i, l := range sorted {
		dates[i] = l.Date
		labels[i] = FormatShortDate(l.Date)
		val := ToDisplayWeight(l.WeightKg, unit)
		actual[i] = val
		if val < minY {
			minY = val
		}
		if val > maxY {
			maxY = val
		}

		days := DiffDays(startDate, l.Date)
		if days < 0 {
			days = 0
		}
		weeks := float64(days) / 7.0
		rate := SafeWeightLossRate[pet.Species]
		if rate.Min == 0 {
			rate = SafeWeightLossRate[SpeciesCat]
		}
		hiKg := startKg * math.Pow(1-rate.Min, weeks)
		loKg := startKg * math.Pow(1-rate.Max, weeks)
		if idealKg != nil && *idealKg > 0 {
			if hiKg < *idealKg {
				hiKg = *idealKg
			}
			if loKg < *idealKg {
				loKg = *idealKg
			}
			iv := ToDisplayWeight(*idealKg, unit)
			idealLine[i] = iv
			if iv < minY {
				minY = iv
			}
			if iv > maxY {
				maxY = iv
			}
		} else {
			idealLine[i] = math.NaN()
		}

		tHi := ToDisplayWeight(hiKg, unit)
		tLo := ToDisplayWeight(loKg, unit)
		targetMax[i] = tHi
		targetMin[i] = tLo
		if tLo < minY {
			minY = tLo
		}
		if tHi > maxY {
			maxY = tHi
		}
	}

	span := maxY - minY
	pad := math.Max(0.3, span*0.18)
	minY = math.Max(0, math.Floor((minY-pad)*10)/10)
	maxY = math.Ceil((maxY+pad)*10) / 10
	if maxY <= minY {
		maxY = minY + 1.0
	}

	return WeightChartSeries{
		Dates:        dates,
		Labels:       labels,
		ActualValues: actual,
		TargetMax:    targetMax,
		TargetMin:    targetMin,
		IdealLine:    idealLine,
		MinY:         minY,
		MaxY:         maxY,
	}
}
