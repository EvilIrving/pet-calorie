package nutrition

import "math"

// FeedingSummary compares actual recorded daily intake against the target kcal.
type FeedingSummary struct {
	ActualKcal int `json:"actualKcal"`
	DeltaKcal  int `json:"deltaKcal"`
}

// DeriveFeedingMode determines mode from available dry/wet configurations.
func DeriveFeedingMode(hasDry, hasWet bool) FeedingMode {
	switch {
	case hasDry && hasWet:
		return FeedingModeMixed
	case hasDry:
		return FeedingModeDry
	case hasWet:
		return FeedingModeWet
	default:
		return FeedingModeNone
	}
}

// HasFoodDensity reports whether at least one saved food of foodType has kcalPerKg > 0.
func HasFoodDensity(foods []SavedFood, foodType FoodType) bool {
	for _, f := range foods {
		if f.FoodType == foodType && f.KcalPerKg > 0 {
			return true
		}
	}
	return false
}

// LatestFood returns the first saved food matching foodType with positive density.
func LatestFood(foods []SavedFood, foodType FoodType) *SavedFood {
	for i := range foods {
		if foods[i].FoodType == foodType && foods[i].KcalPerKg > 0 {
			return &foods[i]
		}
	}
	return nil
}

// IsFoodConfiguredForMode checks whether saved foods cover the active feeding mode.
func IsFoodConfiguredForMode(mode FeedingMode, foods []SavedFood) bool {
	hasDry := HasFoodDensity(foods, FoodTypeDry)
	hasWet := HasFoodDensity(foods, FoodTypeWet)
	switch mode {
	case FeedingModeMixed:
		return hasDry && hasWet
	case FeedingModeDry:
		return hasDry
	case FeedingModeWet:
		return hasWet
	default:
		return false
	}
}

// CanRecordDry reports whether the feeding mode includes dry food.
func CanRecordDry(mode FeedingMode) bool {
	return mode == FeedingModeDry || mode == FeedingModeMixed
}

// CanRecordWet reports whether the feeding mode includes wet food.
func CanRecordWet(mode FeedingMode) bool {
	return mode == FeedingModeWet || mode == FeedingModeMixed
}

func gramsToKcal(grams *float64, kcalPerKg float64) float64 {
	if grams == nil || *grams <= 0 || kcalPerKg <= 0 {
		return 0
	}
	return (*grams / 1000.0) * kcalPerKg
}

// CalcFeedingKcal sums dry and wet calorie intake for a daily log.
func CalcFeedingKcal(dryGrams, wetGrams *float64, dryKcalPerKg, wetKcalPerKg float64) float64 {
	return gramsToKcal(dryGrams, dryKcalPerKg) + gramsToKcal(wetGrams, wetKcalPerKg)
}

// SummarizeFeeding returns rounded actual kcal and delta against targetKcal.
func SummarizeFeeding(log *FeedingLog, dryKcalPerKg, wetKcalPerKg, targetKcal float64) *FeedingSummary {
	if log == nil {
		return nil
	}
	actual := CalcFeedingKcal(log.DryGrams, log.WetGrams, dryKcalPerKg, wetKcalPerKg)
	return &FeedingSummary{
		ActualKcal: int(math.Round(actual)),
		DeltaKcal:  int(math.Round(actual - targetKcal)),
	}
}
