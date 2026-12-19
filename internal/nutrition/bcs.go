package nutrition

// BCSRisk categorizes WSAVA/Purina 1–9 Body Condition Scores.
type BCSRisk string

const (
	BCSRiskUnknown BCSRisk = "unknown"
	BCSRiskThin    BCSRisk = "thin"
	BCSRiskIdeal   BCSRisk = "ideal"
	BCSRiskMild    BCSRisk = "mild"
	BCSRiskHigh    BCSRisk = "high"
)

// GetBCSRisk maps a 1–9 BCS score to its clinical guidance band.
func GetBCSRisk(score *int) BCSRisk {
	if score == nil {
		return BCSRiskUnknown
	}
	s := *score
	switch {
	case s >= 1 && s <= 3:
		return BCSRiskThin
	case s >= 4 && s <= 5:
		return BCSRiskIdeal
	case s == 6:
		return BCSRiskMild
	case s >= 7 && s <= 9:
		return BCSRiskHigh
	default:
		return BCSRiskUnknown
	}
}

// GetBCSCopy returns concise one-line interpretation and guidance in EN or ZH.
func GetBCSCopy(score *int, lang string) (summary, action string) {
	risk := GetBCSRisk(score)
	zh := lang == "zh"
	switch risk {
	case BCSRiskThin:
		if zh {
			return "偏瘦或存在营养风险。", "目标体重和热量建议先保守评估。"
		}
		return "Underweight or nutritional risk.", "Evaluate target weight and calories conservatively."
	case BCSRiskIdeal:
		if zh {
			return "体况处于理想范围。", "可按当前目标继续估算喂食计划。"
		}
		return "Body condition is in the ideal range.", "Continue estimating daily feeding with current targets."
	case BCSRiskMild:
		if zh {
			return "轻度超重。", "目标体重建议逐步调整并持续复盘。"
		}
		return "Mildly overweight.", "Adjust target weight gradually and review progress regularly."
	case BCSRiskHigh:
		if zh {
			return "处于高风险减重范围。", "建议先与兽医确认目标与热量。"
		}
		return "High-risk weight-loss range (BCS 7–9).", "Confirm target weight and calories with a veterinarian first."
	default:
		if zh {
			return "未记录体况评分。", "减肥计划仍可生成，但目标体重仅按用户输入估算。"
		}
		return "Body condition score not recorded.", "Record BCS (6–9) before starting a weight-loss plan."
	}
}

// CanStartDietPlan verifies the product readiness gate: BCS > 5 and food density configured.
func CanStartDietPlan(pet PetProfile, foods []SavedFood) bool {
	if pet.BCSScore == nil || *pet.BCSScore <= 5 || *pet.BCSScore > 9 {
		return false
	}
	if pet.FeedingMode == FeedingModeNone {
		return false
	}
	return IsFoodConfiguredForMode(pet.FeedingMode, foods)
}
