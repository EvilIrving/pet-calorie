package nutrition

import (
	"fmt"
	"math"
)

// MacroAnalysis contains derived dry matter, NFE, and energy densities.
type MacroAnalysis struct {
	DryMatterPercent      float64 `json:"dryMatterPercent"`
	NFEPercentAsFed       float64 `json:"nfePercentAsFed"`
	NFEPercentOnDryMatter float64 `json:"nfePercentOnDryMatter"`
	KcalPer100g           float64 `json:"kcalPer100g"`
	KcalPerKg             float64 `json:"kcalPerKg"`
}

// MixedFeedingPlan splits daily kcal between dry and wet foods by calorie ratio.
type MixedFeedingPlan struct {
	DryRatio float64 `json:"dryRatio"`
	WetRatio float64 `json:"wetRatio"`
	DryKcal  float64 `json:"dryKcal"`
	WetKcal  float64 `json:"wetKcal"`
	DryGrams float64 `json:"dryGrams"`
	WetGrams float64 `json:"wetGrams"`
}

// SafeWeightLossPlan describes the fixed 0.5–1.0%/week target weight band.
type SafeWeightLossPlan struct {
	RateMin        float64 `json:"rateMin"`
	RateMax        float64 `json:"rateMax"`
	TargetMinKg    float64 `json:"targetMinKg"`
	TargetMaxKg    float64 `json:"targetMaxKg"`
	TargetWeightKg float64 `json:"targetWeightKg"`
	TotalWeeksMin  int     `json:"totalWeeksMin"`
	TotalWeeksMax  int     `json:"totalWeeksMax"`
}

// KcalRange holds an inclusive minimum and maximum daily calorie value.
type KcalRange struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

// CalcRER computes Resting Energy Requirement (kcal/day) = 70 × weightKg^0.75.
func CalcRER(weightKg float64) float64 {
	if weightKg <= 0 || math.IsNaN(weightKg) || math.IsInf(weightKg, 0) {
		return 0
	}
	return 70.0 * math.Pow(weightKg, 0.75)
}

// CalcMER computes Maintenance Energy Requirement = RER × lifeFactor × activityMultiplier.
func CalcMER(weightKg float64, lifeStage LifeStage, activity ActivityLevel, species Species) float64 {
	rer := CalcRER(weightKg)
	if rer == 0 {
		return 0
	}
	speciesFactors, ok := LifeFactor[species]
	if !ok {
		speciesFactors = LifeFactor[SpeciesCat]
	}
	lf, ok := speciesFactors[lifeStage]
	if !ok {
		lf = speciesFactors[LifeStageAdultNeutered]
	}
	act, ok := ActivityMultiplier[activity]
	if !ok {
		act = ActivityMultiplier[ActivityLow]
	}
	return rer * lf * act
}

func macroAsFedParts(macros MacroPercents) (dryMatter, nfeAsFed float64) {
	dryMatter = math.Max(0, 100-macros.Moisture)
	nfeAsFed = math.Max(0, 100-macros.Protein-macros.Fat-macros.Ash-macros.Fiber-macros.Moisture)
	return dryMatter, nfeAsFed
}

// CalcKcalFromMacros derives AAFCO modified Atwater kcal per 100g from guaranteed analysis.
func CalcKcalFromMacros(macros MacroPercents) float64 {
	dryMatter, nfeAsFed := macroAsFedParts(macros)
	if dryMatter <= 0 {
		return 0
	}
	return macros.Protein*AtwaterCoefficients.Protein +
		macros.Fat*AtwaterCoefficients.Fat +
		nfeAsFed*AtwaterCoefficients.NFE
}

// CalcMacroAnalysis computes dry matter, as-fed NFE, dry-matter NFE, kcal/100g, and kcal/kg.
func CalcMacroAnalysis(macros MacroPercents) MacroAnalysis {
	dryMatter, nfeAsFed := macroAsFedParts(macros)
	if dryMatter <= 0 {
		return MacroAnalysis{}
	}
	kcalPer100g := CalcKcalFromMacros(macros)
	return MacroAnalysis{
		DryMatterPercent:      dryMatter,
		NFEPercentAsFed:       nfeAsFed,
		NFEPercentOnDryMatter: (nfeAsFed / dryMatter) * 100,
		KcalPer100g:           kcalPer100g,
		KcalPerKg:             kcalPer100g * 10,
	}
}

// CalcDailyGrams converts daily kcal target and food energy density (kcal/kg) into grams.
func CalcDailyGrams(dailyKcal, kcalPerKg float64) float64 {
	if kcalPerKg <= 0 || dailyKcal <= 0 {
		return 0
	}
	return (dailyKcal / kcalPerKg) * 1000
}

func clampRatio(value float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0.5
	}
	return math.Min(1, math.Max(0, value))
}

// CalcMixedFeedingPlan divides dailyKcal by dry calorie ratio (not gram ratio).
func CalcMixedFeedingPlan(dailyKcal, dryKcalPerKg, wetKcalPerKg, dryRatio float64) MixedFeedingPlan {
	safeDailyKcal := math.Max(0, dailyKcal)
	safeDryRatio := clampRatio(dryRatio)
	wetRatio := 1 - safeDryRatio
	dryKcal := safeDailyKcal * safeDryRatio
	wetKcal := safeDailyKcal * wetRatio
	return MixedFeedingPlan{
		DryRatio: safeDryRatio,
		WetRatio: wetRatio,
		DryKcal:  dryKcal,
		WetKcal:  wetKcal,
		DryGrams: CalcDailyGrams(dryKcal, dryKcalPerKg),
		WetGrams: CalcDailyGrams(wetKcal, wetKcalPerKg),
	}
}

func calcWeeksToWeight(startWeightKg, idealWeightKg, rate float64) int {
	if startWeightKg <= idealWeightKg || rate <= 0 || rate >= 1 {
		return 0
	}
	weeks := int(math.Ceil(math.Log(idealWeightKg/startWeightKg) / math.Log(1-rate)))
	if weeks < 1 {
		return 1
	}
	return weeks
}

// CalcSafeWeightLossPlan calculates the fixed 0.5–1.0%/week target weight range for a given week.
func CalcSafeWeightLossPlan(startWeightKg float64, idealWeightKg *float64, week int, species Species) SafeWeightLossPlan {
	rate, ok := SafeWeightLossRate[species]
	if !ok {
		rate = SafeWeightLossRate[SpeciesCat]
	}
	safeWeek := week
	if safeWeek < 1 {
		safeWeek = 1
	}
	safeStart := math.Max(0, startWeightKg)
	safeIdeal := safeStart
	if idealWeightKg != nil && *idealWeightKg > 0 {
		safeIdeal = math.Min(*idealWeightKg, safeStart)
	}

	if safeStart <= 0 || safeIdeal >= safeStart {
		return SafeWeightLossPlan{
			RateMin:        rate.Min,
			RateMax:        rate.Max,
			TargetMinKg:    safeStart,
			TargetMaxKg:    safeStart,
			TargetWeightKg: safeStart,
			TotalWeeksMin:  0,
			TotalWeeksMax:  0,
		}
	}

	targetMinKg := math.Max(safeIdeal, safeStart*math.Pow(1-rate.Max, float64(safeWeek)))
	targetMaxKg := math.Max(safeIdeal, safeStart*math.Pow(1-rate.Min, float64(safeWeek)))
	return SafeWeightLossPlan{
		RateMin:        rate.Min,
		RateMax:        rate.Max,
		TargetMinKg:    targetMinKg,
		TargetMaxKg:    targetMaxKg,
		TargetWeightKg: targetMaxKg,
		TotalWeeksMin:  calcWeeksToWeight(safeStart, safeIdeal, rate.Max),
		TotalWeeksMax:  calcWeeksToWeight(safeStart, safeIdeal, rate.Min),
	}
}

// CalcDietCalorieDeficitRange converts weekly weight loss into daily kcal deficit bounds.
func CalcDietCalorieDeficitRange(referenceWeightKg, targetMinWeightKg, targetMaxWeightKg float64) KcalRange {
	lossMinKg := math.Max(0, referenceWeightKg-targetMaxWeightKg)
	lossMaxKg := math.Max(0, referenceWeightKg-targetMinWeightKg)
	return KcalRange{
		Min: (lossMinKg * WeightLossEnergyKcalPerKg) / 7.0,
		Max: (lossMaxKg * WeightLossEnergyKcalPerKg) / 7.0,
	}
}

// CalcDietDailyKcalRange subtracts the daily deficit range from MER, clamped at 0.
func CalcDietDailyKcalRange(maintenanceKcal, referenceWeightKg, targetMinWeightKg, targetMaxWeightKg float64) KcalRange {
	deficit := CalcDietCalorieDeficitRange(referenceWeightKg, targetMinWeightKg, targetMaxWeightKg)
	lo := math.Max(0, maintenanceKcal-deficit.Max)
	hi := math.Max(0, maintenanceKcal-deficit.Min)
	return KcalRange{
		Min: math.Min(lo, hi),
		Max: math.Max(lo, hi),
	}
}

// ToDisplayWeight converts an internal kg weight into the user's preferred display unit.
func ToDisplayWeight(kg float64, unit WeightUnit) float64 {
	if unit == WeightUnitLb {
		return kg * KgToLb
	}
	return kg
}

// FromDisplayWeight converts a user-entered weight in unit back to internal kg.
func FromDisplayWeight(val float64, unit WeightUnit) float64 {
	if unit == WeightUnitLb {
		return val / KgToLb
	}
	return val
}

// FormatWeight formats a kg value in the requested unit with fixed decimal places.
func FormatWeight(kg float64, unit WeightUnit, decimals int) string {
	u := unit
	if u != WeightUnitLb {
		u = WeightUnitKg
	}
	return fmt.Sprintf("%.*f %s", decimals, ToDisplayWeight(kg, u), u)
}
