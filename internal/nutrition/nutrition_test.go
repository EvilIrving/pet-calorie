package nutrition

import (
	"math"
	"strings"
	"testing"
)

func assertClose(t *testing.T, got, want, tol float64, label string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s: got %.6f, want %.6f (tol %.6f)", label, got, want, tol)
	}
}

func intPtr(v int) *int           { return &v }
func floatPtr(v float64) *float64 { return &v }

// --- calculator.test.ts parity ---

func TestCalcRER(t *testing.T) {
	if got := CalcRER(0); got != 0 {
		t.Fatalf("CalcRER(0) = %v, want 0", got)
	}
	if got := CalcRER(-3); got != 0 {
		t.Fatalf("CalcRER(-3) = %v, want 0", got)
	}
	got := CalcRER(4.2)
	want := 70 * math.Pow(4.2, 0.75)
	assertClose(t, got, want, 0.05, "CalcRER(4.2)")
}

func TestCalcMER(t *testing.T) {
	catLow := CalcMER(4.2, LifeStageAdultNeutered, ActivityLow, SpeciesCat)
	assertClose(t, catLow, CalcRER(4.2)*1.2, 0.05, "cat adult_neutered low")

	catMod := CalcMER(4.2, LifeStageAdultNeutered, ActivityModerate, SpeciesCat)
	assertClose(t, catMod, CalcRER(4.2)*1.2*1.2, 0.05, "cat adult_neutered moderate")

	dogLow := CalcMER(12, LifeStageAdultNeutered, ActivityLow, SpeciesDog)
	assertClose(t, dogLow, CalcRER(12)*1.6, 0.05, "dog adult_neutered low")

	// Verify all species × life stages
	assertClose(t, CalcMER(4.0, LifeStageKitten, ActivityLow, SpeciesCat), CalcRER(4.0)*2.0, 0.01, "cat kitten")
	assertClose(t, CalcMER(4.0, LifeStageAdultIntact, ActivityLow, SpeciesCat), CalcRER(4.0)*1.4, 0.01, "cat intact")
	assertClose(t, CalcMER(4.0, LifeStageSenior, ActivityLow, SpeciesCat), CalcRER(4.0)*1.1, 0.01, "cat senior")
	assertClose(t, CalcMER(12.0, LifeStageKitten, ActivityLow, SpeciesDog), CalcRER(12.0)*2.0, 0.01, "dog kitten")
	assertClose(t, CalcMER(12.0, LifeStageAdultIntact, ActivityLow, SpeciesDog), CalcRER(12.0)*1.8, 0.01, "dog intact")
	assertClose(t, CalcMER(12.0, LifeStageSenior, ActivityHigh, SpeciesDog), CalcRER(12.0)*1.4*1.4, 0.01, "dog senior high")
}

func TestCalcKcalFromMacrosAndAnalysis(t *testing.T) {
	macros := MacroPercents{
		Protein:  30,
		Fat:      15,
		Ash:      8,
		Fiber:    4,
		Moisture: 10,
	}
	kcal := CalcKcalFromMacros(macros)
	assertClose(t, kcal, 348.0, 0.05, "CalcKcalFromMacros")

	analysis := CalcMacroAnalysis(macros)
	assertClose(t, analysis.DryMatterPercent, 90.0, 0.05, "dryMatterPercent")
	assertClose(t, analysis.NFEPercentAsFed, 33.0, 0.05, "nfePercentAsFed")
	assertClose(t, analysis.NFEPercentOnDryMatter, 36.67, 0.01, "nfePercentOnDryMatter")
	assertClose(t, analysis.KcalPerKg, kcal*10, 0.001, "kcalPerKg")

	// Zero dry matter guard
	zero := CalcMacroAnalysis(MacroPercents{Moisture: 100})
	if zero.KcalPerKg != 0 || zero.DryMatterPercent != 0 {
		t.Fatalf("expected zero analysis when moisture=100, got %+v", zero)
	}
}

func TestCalcDailyGrams(t *testing.T) {
	assertClose(t, CalcDailyGrams(210, 3500), 60.0, 0.5, "CalcDailyGrams(210, 3500)")
	if got := CalcDailyGrams(210, 0); got != 0 {
		t.Fatalf("CalcDailyGrams(210, 0) = %v, want 0", got)
	}
}

func TestCalcMixedFeedingPlan(t *testing.T) {
	plan := CalcMixedFeedingPlan(200, 3500, 900, 0.5)
	assertClose(t, plan.DryKcal, 100, 0.01, "dryKcal")
	assertClose(t, plan.WetKcal, 100, 0.01, "wetKcal")
	assertClose(t, plan.DryGrams, 28.57, 0.01, "dryGrams")
	assertClose(t, plan.WetGrams, 111.11, 0.01, "wetGrams")

	clamped := CalcMixedFeedingPlan(200, 0, 1000, 1.5)
	if clamped.DryRatio != 1 || clamped.WetRatio != 0 || clamped.DryGrams != 0 || clamped.WetGrams != 0 {
		t.Fatalf("unexpected clamped mixed plan: %+v", clamped)
	}
}

func TestCalcSafeWeightLossPlan(t *testing.T) {
	catPlan := CalcSafeWeightLossPlan(6, floatPtr(5), 1, SpeciesCat)
	if catPlan.RateMin != 0.005 || catPlan.RateMax != 0.01 {
		t.Fatalf("unexpected cat rates: %+v", catPlan)
	}
	assertClose(t, catPlan.TargetMinKg, 5.94, 0.005, "cat week 1 targetMinKg")
	assertClose(t, catPlan.TargetMaxKg, 5.97, 0.005, "cat week 1 targetMaxKg")
	assertClose(t, catPlan.TargetWeightKg, catPlan.TargetMaxKg, 0.005, "cat targetWeightKg")

	dogPlan := CalcSafeWeightLossPlan(20, floatPtr(19.7), 2, SpeciesDog)
	if dogPlan.RateMin != 0.005 || dogPlan.RateMax != 0.01 {
		t.Fatalf("unexpected dog rates: %+v", dogPlan)
	}
	assertClose(t, dogPlan.TargetMinKg, 19.7, 0.005, "dog clamped targetMinKg")
	assertClose(t, dogPlan.TargetMaxKg, 19.8, 0.005, "dog week 2 targetMaxKg")
}

func TestDietTargetCalories(t *testing.T) {
	deficit := CalcDietCalorieDeficitRange(5.5, 5.445, 5.4725)
	assertClose(t, deficit.Min, 30.25, 0.01, "deficit min")
	assertClose(t, deficit.Max, 60.5, 0.01, "deficit max")

	daily := CalcDietDailyKcalRange(300, 5.5, 5.445, 5.4725)
	assertClose(t, daily.Min, 239.5, 0.01, "daily kcal min")
	assertClose(t, daily.Max, 269.75, 0.01, "daily kcal max")
}

func TestWeightUnitConversion(t *testing.T) {
	lb := ToDisplayWeight(5.0, WeightUnitLb)
	assertClose(t, lb, 5.0*KgToLb, 0.0001, "kg to lb")
	kg := FromDisplayWeight(lb, WeightUnitLb)
	assertClose(t, kg, 5.0, 0.0001, "lb back to kg")
	if got := FormatWeight(4.2, WeightUnitKg, 1); got != "4.2 kg" {
		t.Fatalf("FormatWeight kg = %q", got)
	}
	if got := FormatWeight(5.0, WeightUnitLb, 1); got != "11.0 lb" {
		t.Fatalf("FormatWeight lb = %q", got)
	}
}

// --- bcs.test.ts parity ---

func TestGetBCSRisk(t *testing.T) {
	if GetBCSRisk(nil) != BCSRiskUnknown {
		t.Fatalf("nil should be unknown")
	}
	if GetBCSRisk(intPtr(0)) != BCSRiskUnknown || GetBCSRisk(intPtr(10)) != BCSRiskUnknown {
		t.Fatalf("out-of-range should be unknown")
	}
	if GetBCSRisk(intPtr(1)) != BCSRiskThin || GetBCSRisk(intPtr(3)) != BCSRiskThin {
		t.Fatalf("1..3 should be thin")
	}
	if GetBCSRisk(intPtr(4)) != BCSRiskIdeal || GetBCSRisk(intPtr(5)) != BCSRiskIdeal {
		t.Fatalf("4..5 should be ideal")
	}
	if GetBCSRisk(intPtr(6)) != BCSRiskMild {
		t.Fatalf("6 should be mild")
	}
	if GetBCSRisk(intPtr(7)) != BCSRiskHigh || GetBCSRisk(intPtr(9)) != BCSRiskHigh {
		t.Fatalf("7..9 should be high")
	}
}

// --- feeding.test.ts parity ---

func TestFeedingHelpers(t *testing.T) {
	if DeriveFeedingMode(true, false) != FeedingModeDry ||
		DeriveFeedingMode(false, true) != FeedingModeWet ||
		DeriveFeedingMode(true, true) != FeedingModeMixed ||
		DeriveFeedingMode(false, false) != FeedingModeNone {
		t.Fatalf("DeriveFeedingMode mismatch")
	}

	dryOnly := []SavedFood{{FoodType: FoodTypeDry, KcalPerKg: 3500}}
	wetOnly := []SavedFood{{FoodType: FoodTypeWet, KcalPerKg: 900}}
	both := append([]SavedFood{}, dryOnly...)
	both = append(both, wetOnly...)

	if !IsFoodConfiguredForMode(FeedingModeDry, dryOnly) ||
		IsFoodConfiguredForMode(FeedingModeDry, wetOnly) ||
		!IsFoodConfiguredForMode(FeedingModeWet, wetOnly) ||
		!IsFoodConfiguredForMode(FeedingModeMixed, both) ||
		IsFoodConfiguredForMode(FeedingModeMixed, dryOnly) ||
		IsFoodConfiguredForMode(FeedingModeDry, []SavedFood{{FoodType: FoodTypeDry, KcalPerKg: 0}}) ||
		IsFoodConfiguredForMode(FeedingModeDry, nil) {
		t.Fatalf("IsFoodConfiguredForMode failed")
	}

	assertClose(t, CalcFeedingKcal(floatPtr(60), floatPtr(50), 3500, 1000), 260, 0.01, "dry+wet")
	assertClose(t, CalcFeedingKcal(nil, floatPtr(0), 3500, 1000), 0, 0.001, "null/zero")
	assertClose(t, CalcFeedingKcal(floatPtr(100), floatPtr(100), 4000, 0), 400, 0.01, "ignore 0 density")

	if SummarizeFeeding(nil, 3500, 1000, 200) != nil {
		t.Fatalf("expected nil summary for nil log")
	}
	s1 := SummarizeFeeding(&FeedingLog{DryGrams: floatPtr(60)}, 3500, 1000, 200)
	if s1 == nil || s1.ActualKcal != 210 || s1.DeltaKcal != 10 {
		t.Fatalf("unexpected summary s1: %+v", s1)
	}
	s2 := SummarizeFeeding(&FeedingLog{DryGrams: floatPtr(50)}, 3500, 1000, 200)
	if s2 == nil || s2.ActualKcal != 175 || s2.DeltaKcal != -25 {
		t.Fatalf("unexpected summary s2: %+v", s2)
	}
}

// --- weightLog.test.ts parity ---

func TestWeightLogsAndReference(t *testing.T) {
	logs := []WeightLog{
		{ID: 1, PetID: 1, Date: "2026-06-01", WeightKg: 4.5},
		{ID: 2, PetID: 1, Date: "2026-05-25", WeightKg: 4.7},
	}

	if SummarizeWeightLogs(nil) != nil {
		t.Fatalf("expected nil for empty logs")
	}
	one := SummarizeWeightLogs([]WeightLog{logs[0]})
	if one == nil || one.CurrentKg != 4.5 || one.PreviousKg != nil || one.DeltaKg != nil {
		t.Fatalf("unexpected single summary: %+v", one)
	}
	two := SummarizeWeightLogs(logs)
	if two == nil || two.CurrentKg != 4.5 || two.PreviousKg == nil || *two.PreviousKg != 4.7 || two.DeltaKg == nil || *two.DeltaKg != -0.2 {
		t.Fatalf("unexpected two-log summary: %+v", two)
	}

	if got := CalcDietReferenceWeightKg(logs, "2026-05-25T00:00:00.000Z", 1, 4.8); got != 4.8 {
		t.Fatalf("week 1 ref weight = %v, want 4.8", got)
	}
	weeklyLogs := []WeightLog{
		{PetID: 1, Date: "2026-06-02", WeightKg: 5.4},
		{PetID: 1, Date: "2026-06-04", WeightKg: 5.5},
		{PetID: 1, Date: "2026-06-09", WeightKg: 5.3},
	}
	assertClose(t, CalcDietReferenceWeightKg(weeklyLogs, "2026-06-01T00:00:00.000Z", 2, 5.6), 5.45, 0.005, "week 2 prev-week avg")

	if got := CalcDietReferenceWeightKg(logs, "2026-06-02T00:00:00.000Z", 3, 5.6); got != 5.6 {
		t.Fatalf("missing prev week should fallback to 5.6, got %v", got)
	}
}

// --- age.test.ts parity ---

func TestAgeHelpers(t *testing.T) {
	if MonthsToAgeBand(SpeciesCat, 6) != AgeBandKitten ||
		MonthsToAgeBand(SpeciesCat, 24) != AgeBandAdult ||
		MonthsToAgeBand(SpeciesCat, 100) != AgeBandSenior {
		t.Fatalf("MonthsToAgeBand mismatch")
	}
	if MonthsToLifeStage(SpeciesCat, 6, true) != LifeStageKitten ||
		MonthsToLifeStage(SpeciesCat, 36, true) != LifeStageAdultNeutered ||
		MonthsToLifeStage(SpeciesCat, 36, false) != LifeStageAdultIntact ||
		MonthsToLifeStage(SpeciesCat, 100, false) != LifeStageSenior {
		t.Fatalf("MonthsToLifeStage mismatch")
	}
	months := LifeStageToMonths(SpeciesDog, LifeStageAdultNeutered)
	if MonthsToAgeBand(SpeciesDog, months) != AgeBandAdult {
		t.Fatalf("LifeStageToMonths round-trip failed: %d", months)
	}
	if FormatPetAge(8, "zh") != "8 个月" ||
		FormatPetAge(24, "zh") != "2 岁" ||
		FormatPetAge(27, "zh") != "2 岁 3 个月" {
		t.Fatalf("FormatPetAge zh mismatch")
	}
}

// --- date.test.ts & calendar.test.ts parity ---

func TestDateAndCalendar(t *testing.T) {
	if GetLocalWeekKey("2026-06-03") != "2026-06-01" ||
		GetLocalWeekKey("2026-06-01") != "2026-06-01" ||
		GetLocalWeekKey("2026-06-07") != "2026-06-01" {
		t.Fatalf("GetLocalWeekKey failed")
	}

	grid := BuildMonthMatrix(2026, 6)
	if len(grid) != 6 || len(grid[0]) != 7 {
		t.Fatalf("expected 6x7 calendar grid")
	}
	if grid[0][0].ISO != "2026-06-01" || grid[0][0].Day != 1 || !grid[0][0].InMonth {
		t.Fatalf("unexpected June 2026 first cell: %+v", grid[0][0])
	}

	july := BuildMonthMatrix(2026, 7)
	if july[0][0].ISO != "2026-06-29" || july[0][0].InMonth || july[0][2].ISO != "2026-07-01" || !july[0][2].InMonth {
		t.Fatalf("unexpected July 2026 leading cells: %+v, %+v", july[0][0], july[0][2])
	}

	y1, m1 := ShiftMonth(2026, 12, 1)
	if y1 != 2027 || m1 != 1 {
		t.Fatalf("ShiftMonth forward = %d-%d", y1, m1)
	}
	y2, m2 := ShiftMonth(2026, 1, -1)
	if y2 != 2025 || m2 != 12 {
		t.Fatalf("ShiftMonth backward = %d-%d", y2, m2)
	}
}

// --- planTips.test.ts parity ---

func TestGetPlanTips(t *testing.T) {
	hasKey := func(tips []PlanTip, key PlanTipKey) bool {
		for _, tip := range tips {
			if tip.MessageKey == key {
				return true
			}
		}
		return false
	}

	t1 := GetPlanTips(PlanTipsInput{
		BCSScore:   nil,
		WeightLogs: []WeightLog{{PetID: 1, Date: "2026-05-20", WeightKg: 5}},
		TargetKcal: 200,
		Today:      "2026-06-04",
	})
	if !hasKey(t1, TipFeedingMissingToday) || !hasKey(t1, TipWeightStale) {
		t.Fatalf("expected missing feeding and stale weight, got %+v", t1)
	}

	t2 := GetPlanTips(PlanTipsInput{
		BCSScore:    intPtr(8),
		FeedingLogs: []FeedingLog{{PetID: 1, Date: "2026-06-04", DryGrams: floatPtr(40)}},
		TargetKcal:  200,
		Today:       "2026-06-04",
	})
	if len(t2) == 0 || t2[0].MessageKey != TipPlanBCSHigh {
		t.Fatalf("expected plan.bcsHigh first, got %+v", t2)
	}

	t3 := GetPlanTips(PlanTipsInput{
		BCSScore: intPtr(5),
		WeightLogs: []WeightLog{
			{PetID: 1, Date: "2026-06-04", WeightKg: 4.8},
			{PetID: 1, Date: "2026-05-28", WeightKg: 4.9},
			{PetID: 1, Date: "2026-05-21", WeightKg: 5.0},
		},
		FeedingLogs: []FeedingLog{{PetID: 1, Date: "2026-06-04", DryGrams: floatPtr(40)}},
		TargetKcal:  200,
		Today:       "2026-06-04",
	})
	if !hasKey(t3, TipPlanLossFast) {
		t.Fatalf("expected plan.lossFast, got %+v", t3)
	}
}

// --- printPlan.test.ts parity + export verification ---

func TestBuildPrintPlanDataAndExports(t *testing.T) {
	basePet := PetProfile{
		ID:                1,
		Species:           SpeciesCat,
		Name:              "Mikan",
		WeightKg:          6,
		IdealWeightKg:     floatPtr(5),
		BCSScore:          intPtr(7),
		LifeStage:         LifeStageAdultNeutered,
		Neutered:          true,
		Activity:          ActivityLow,
		FeedingMode:       FeedingModeMixed,
		MixedDryRatio:     0.4,
		DietStartDate:     "2026-06-01T00:00:00.000Z",
		DietStartWeightKg: floatPtr(6),
		OnboardingDone:    true,
	}
	dryFood := SavedFood{ID: 1, PetID: 1, Name: "dry", FoodType: FoodTypeDry, KcalPerKg: 3500}
	wetFood := SavedFood{ID: 2, PetID: 1, Name: "wet", FoodType: FoodTypeWet, KcalPerKg: 900}

	data := BuildPrintPlanData(BuildPrintPlanInput{
		Pet:           basePet,
		Foods:         []SavedFood{dryFood, wetFood},
		GeneratedDate: "2026-06-04",
	})
	if len(data.DailyChecks) <= 14 {
		t.Fatalf("expected >14 daily checks, got %d", len(data.DailyChecks))
	}
	if data.DailyChecks[0].Index != 1 || data.DailyChecks[0].Date != "2026-06-04" {
		t.Fatalf("unexpected first daily check: %+v", data.DailyChecks[0])
	}
	if data.DailyChecks[len(data.DailyChecks)-1].Date != data.PlanEndDate {
		t.Fatalf("last daily check date mismatch")
	}
	if len(data.WeeklyWeights) < 4 || data.WeeklyWeights[0].Week != 1 {
		t.Fatalf("unexpected weekly weights: %+v", data.WeeklyWeights)
	}
	if data.DryRatioPercent == nil || *data.DryRatioPercent != 40 || data.WetRatioPercent == nil || *data.WetRatioPercent != 60 {
		t.Fatalf("unexpected ratios: dry=%v wet=%v", data.DryRatioPercent, data.WetRatioPercent)
	}

	// Latest weight log overrides profile weight
	dataWithLogs := BuildPrintPlanData(BuildPrintPlanInput{
		Pet:   basePet,
		Foods: []SavedFood{dryFood, wetFood},
		WeightLogs: []WeightLog{
			{PetID: 1, Date: "2026-06-04", WeightKg: 5.8},
			{PetID: 1, Date: "2026-06-02", WeightKg: 5.9},
		},
		GeneratedDate: "2026-06-04",
	})
	if dataWithLogs.CurrentWeightKg != 5.8 {
		t.Fatalf("currentWeightKg = %v, want 5.8", dataWithLogs.CurrentWeightKg)
	}

	// Missing wet food stays nil instead of zero grams
	dataMissingWet := BuildPrintPlanData(BuildPrintPlanInput{
		Pet:           basePet,
		Foods:         []SavedFood{dryFood},
		GeneratedDate: "2026-06-04",
	})
	if !dataMissingWet.DryLine.Configured || dataMissingWet.DryLine.Grams == nil || *dataMissingWet.DryLine.Grams <= 0 {
		t.Fatalf("expected configured dry line: %+v", dataMissingWet.DryLine)
	}
	if !dataMissingWet.WetLine.Planned || dataMissingWet.WetLine.Configured || dataMissingWet.WetLine.Grams != nil {
		t.Fatalf("expected unconfigured nil wet line: %+v", dataMissingWet.WetLine)
	}

	// Nil idealWeightKg falls back to 90% of current weight
	petNoTarget := basePet
	petNoTarget.IdealWeightKg = nil
	dataNoTarget := BuildPrintPlanData(BuildPrintPlanInput{
		Pet:           petNoTarget,
		Foods:         []SavedFood{dryFood, wetFood},
		GeneratedDate: "2026-06-04",
	})
	if dataNoTarget.TargetWeightKg != 5.4 {
		t.Fatalf("fallback targetWeightKg = %v, want 5.4", dataNoTarget.TargetWeightKg)
	}

	// Markdown & HTML export sanity
	mdEN := RenderPlanMarkdown(data, WeightUnitKg, "en")
	if !strings.Contains(mdEN, "Mikan") || !strings.Contains(mdEN, "14-Day Daily Feeding Checklist") || !strings.Contains(mdEN, "Dry 40%") {
		t.Fatalf("unexpected EN markdown export:\n%s", mdEN)
	}
	mdZH := RenderPlanMarkdown(data, WeightUnitLb, "zh")
	if !strings.Contains(mdZH, "Mikan") || !strings.Contains(mdZH, "连续 14 天喂食打卡") || !strings.Contains(mdZH, "lb") {
		t.Fatalf("unexpected ZH markdown export:\n%s", mdZH)
	}
	htmlOut := RenderPlanHTML(data, WeightUnitKg, "en")
	if !strings.Contains(htmlOut, "<!doctype html>") || !strings.Contains(htmlOut, "A4 portrait") || !strings.Contains(htmlOut, "Mikan") {
		t.Fatalf("unexpected HTML export")
	}
}
