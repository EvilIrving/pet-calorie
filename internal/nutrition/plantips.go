package nutrition

import "sort"

// PlanTipKind groups contextual adherence hints by surface.
type PlanTipKind string

const (
	PlanTipKindFeeding PlanTipKind = "feeding"
	PlanTipKindWeight  PlanTipKind = "weight"
	PlanTipKindPlan    PlanTipKind = "plan"
)

// PlanTipKey identifies a localized contextual hint.
type PlanTipKey string

const (
	TipFeedingMissingToday PlanTipKey = "feeding.missingToday"
	TipWeightStale         PlanTipKey = "weight.stale"
	TipPlanBCSUnknown      PlanTipKey = "plan.bcsUnknown"
	TipPlanBCSHigh         PlanTipKey = "plan.bcsHigh"
	TipPlanLossFast        PlanTipKey = "plan.lossFast"
	TipPlanStalled         PlanTipKey = "plan.stalled"
)

// PlanTip is a single prioritized contextual recommendation.
type PlanTip struct {
	Kind       PlanTipKind `json:"kind"`
	MessageKey PlanTipKey  `json:"messageKey"`
	Priority   int         `json:"priority"`
}

// PlanTipsInput supplies pet state and logs for tip evaluation.
type PlanTipsInput struct {
	BCSScore    *int
	WeightLogs  []WeightLog
	FeedingLogs []FeedingLog
	TargetKcal  float64
	Today       string
}

// GetPlanTipMessage returns the localized short message for key.
func GetPlanTipMessage(key PlanTipKey, lang string) string {
	zh := lang == "zh"
	switch key {
	case TipFeedingMissingToday:
		if zh {
			return "今天还没记录实际喂食"
		}
		return "No actual feeding logged today."
	case TipWeightStale:
		if zh {
			return "距离上次称重已超过 10 天"
		}
		return "Last weigh-in was over 10 days ago."
	case TipPlanBCSUnknown:
		if zh {
			return "未记录体况，目标体重仅按用户输入估算"
		}
		return "BCS not recorded; target weight relies on manual entry."
	case TipPlanBCSHigh:
		if zh {
			return "建议先与兽医确认目标与热量"
		}
		return "Confirm target weight and calories with a veterinarian first."
	case TipPlanLossFast:
		if zh {
			return "下降偏快，请复核喂食量"
		}
		return "Weight is dropping faster than 1%/week; review portions."
	case TipPlanStalled:
		if zh {
			return "趋势停滞，先核对零食与热量密度"
		}
		return "Weight trend stalled; check treats and food kcal/kg."
	default:
		return string(key)
	}
}

func hasTodayFeeding(logs []FeedingLog, today string) bool {
	for _, l := range logs {
		if NormalizeISODate(l.Date) == today {
			dry := 0.0
			if l.DryGrams != nil {
				dry = *l.DryGrams
			}
			wet := 0.0
			if l.WetGrams != nil {
				wet = *l.WetGrams
			}
			if dry > 0 || wet > 0 {
				return true
			}
		}
	}
	return false
}

func hasFastConsecutiveLoss(logs []WeightLog) bool {
	if len(logs) < 3 {
		return false
	}
	sorted := SortWeightLogsDesc(logs)
	pairs := [2][2]WeightLog{
		{sorted[0], sorted[1]},
		{sorted[1], sorted[2]},
	}
	for _, p := range pairs {
		cur, prev := p[0], p[1]
		if prev.WeightKg <= 0 {
			return false
		}
		days := DiffDays(prev.Date, cur.Date)
		if days < 1 {
			days = 1
		}
		weeklyLossRate := ((prev.WeightKg - cur.WeightKg) / prev.WeightKg) * (7.0 / float64(days))
		if weeklyLossRate <= 0.01 {
			return false
		}
	}
	return true
}

func hasStalledTrend(weightLogs []WeightLog, feedingLogs []FeedingLog, today string) bool {
	if len(weightLogs) < 2 {
		return false
	}
	recentFeedingDays := make(map[string]struct{})
	for _, l := range feedingLogs {
		d := NormalizeISODate(l.Date)
		delta := DiffDays(d, today)
		if delta >= 0 && delta <= 13 {
			dry := 0.0
			if l.DryGrams != nil {
				dry = *l.DryGrams
			}
			wet := 0.0
			if l.WetGrams != nil {
				wet = *l.WetGrams
			}
			if dry > 0 || wet > 0 {
				recentFeedingDays[d] = struct{}{}
			}
		}
	}
	if len(recentFeedingDays) < 14 {
		return false
	}
	sorted := SortWeightLogsDesc(weightLogs)
	latest := sorted[0]
	for _, log := range sorted[1:] {
		if DiffDays(log.Date, latest.Date) >= 13 {
			return latest.WeightKg >= log.WeightKg
		}
	}
	return false
}

// GetPlanTips evaluates adherence & safety tips ordered highest priority first.
func GetPlanTips(input PlanTipsInput) []PlanTip {
	today := input.Today
	if today == "" {
		today = TodayISO()
	}
	var tips []PlanTip

	if !hasTodayFeeding(input.FeedingLogs, today) {
		tips = append(tips, PlanTip{Kind: PlanTipKindFeeding, MessageKey: TipFeedingMissingToday, Priority: 10})
	}

	if len(input.WeightLogs) > 0 {
		sorted := SortWeightLogsDesc(input.WeightLogs)
		if DiffDays(sorted[0].Date, today) > 10 {
			tips = append(tips, PlanTip{Kind: PlanTipKindWeight, MessageKey: TipWeightStale, Priority: 20})
		}
	}

	risk := GetBCSRisk(input.BCSScore)
	switch risk {
	case BCSRiskHigh:
		tips = append(tips, PlanTip{Kind: PlanTipKindPlan, MessageKey: TipPlanBCSHigh, Priority: 50})
	case BCSRiskUnknown:
		tips = append(tips, PlanTip{Kind: PlanTipKindPlan, MessageKey: TipPlanBCSUnknown, Priority: 30})
	}

	if hasFastConsecutiveLoss(input.WeightLogs) {
		tips = append(tips, PlanTip{Kind: PlanTipKindPlan, MessageKey: TipPlanLossFast, Priority: 45})
	} else if hasStalledTrend(input.WeightLogs, input.FeedingLogs, today) {
		tips = append(tips, PlanTip{Kind: PlanTipKindPlan, MessageKey: TipPlanStalled, Priority: 40})
	}

	sort.SliceStable(tips, func(i, j int) bool {
		return tips[i].Priority > tips[j].Priority
	})
	return tips
}

// HighestTipForKind picks the highest-priority tip matching kind, if any.
func HighestTipForKind(tips []PlanTip, kind PlanTipKind) *PlanTip {
	for i := range tips {
		if tips[i].Kind == kind {
			return &tips[i]
		}
	}
	return nil
}
