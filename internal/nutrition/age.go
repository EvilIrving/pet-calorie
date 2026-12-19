package nutrition

import (
	"fmt"
	"math"
)

// ClampAgeMonths clamps age in months to the species valid range.
func ClampAgeMonths(species Species, months float64) int {
	cfg, ok := PetAgeConfig[species]
	if !ok {
		cfg = PetAgeConfig[SpeciesCat]
	}
	rounded := int(math.Round(months))
	if rounded < cfg.MinMonths {
		return cfg.MinMonths
	}
	if rounded > cfg.MaxMonths {
		return cfg.MaxMonths
	}
	return rounded
}

// MonthsToAgeBand maps age in months to kitten, adult, or senior.
func MonthsToAgeBand(species Species, months int) AgeBand {
	cfg, ok := PetAgeConfig[species]
	if !ok {
		cfg = PetAgeConfig[SpeciesCat]
	}
	m := ClampAgeMonths(species, float64(months))
	if m < cfg.KittenEndMonths {
		return AgeBandKitten
	}
	if m >= cfg.SeniorStartMonths {
		return AgeBandSenior
	}
	return AgeBandAdult
}

// MonthsToLifeStage converts months + neuter status into a MER LifeStage.
func MonthsToLifeStage(species Species, months int, neutered bool) LifeStage {
	band := MonthsToAgeBand(species, months)
	switch band {
	case AgeBandKitten:
		return LifeStageKitten
	case AgeBandSenior:
		return LifeStageSenior
	default:
		if neutered {
			return LifeStageAdultNeutered
		}
		return LifeStageAdultIntact
	}
}

// LifeStageToMonths returns a representative month age for a life stage.
func LifeStageToMonths(species Species, stage LifeStage) int {
	cfg, ok := PetAgeConfig[species]
	if !ok {
		cfg = PetAgeConfig[SpeciesCat]
	}
	switch stage {
	case LifeStageKitten:
		return int(math.Round(float64(cfg.KittenEndMonths) / 2.0))
	case LifeStageSenior:
		return cfg.SeniorStartMonths + 24
	default:
		return int(math.Round(float64(cfg.KittenEndMonths+cfg.SeniorStartMonths) / 2.0))
	}
}

// GetAgeBandSegmentWeights returns the proportional span of [kitten, adult, senior].
func GetAgeBandSegmentWeights(species Species) [3]float64 {
	cfg, ok := PetAgeConfig[species]
	if !ok {
		cfg = PetAgeConfig[SpeciesCat]
	}
	span := float64(cfg.MaxMonths - cfg.MinMonths)
	return [3]float64{
		float64(cfg.KittenEndMonths-cfg.MinMonths) / span,
		float64(cfg.SeniorStartMonths-cfg.KittenEndMonths) / span,
		float64(cfg.MaxMonths-cfg.SeniorStartMonths) / span,
	}
}

// MonthsToProgress normalizes months to [0, 1].
func MonthsToProgress(species Species, months int) float64 {
	cfg, ok := PetAgeConfig[species]
	if !ok {
		cfg = PetAgeConfig[SpeciesCat]
	}
	m := ClampAgeMonths(species, float64(months))
	return float64(m-cfg.MinMonths) / float64(cfg.MaxMonths-cfg.MinMonths)
}

// ProgressToMonths converts normalized progress [0, 1] back into clamped months.
func ProgressToMonths(species Species, progress float64) int {
	cfg, ok := PetAgeConfig[species]
	if !ok {
		cfg = PetAgeConfig[SpeciesCat]
	}
	p := math.Min(1, math.Max(0, progress))
	return ClampAgeMonths(species, float64(cfg.MinMonths)+p*float64(cfg.MaxMonths-cfg.MinMonths))
}

// FormatPetAge formats months into human-readable years and months.
func FormatPetAge(months int, lang string) string {
	zh := lang == "zh"
	if months < 12 {
		if zh {
			return fmt.Sprintf("%d 个月", months)
		}
		return fmt.Sprintf("%d mo", months)
	}
	years := months / 12
	rem := months % 12
	if rem == 0 {
		if zh {
			return fmt.Sprintf("%d 岁", years)
		}
		return fmt.Sprintf("%d yr", years)
	}
	if zh {
		return fmt.Sprintf("%d 岁 %d 个月", years, rem)
	}
	return fmt.Sprintf("%d yr %d mo", years, rem)
}
