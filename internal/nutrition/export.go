package nutrition

import (
	"fmt"
	"html"
	"math"
	"strings"
)

// PrintPlanFoodLine represents one planned food line (dry or wet).
type PrintPlanFoodLine struct {
	FoodType   FoodType `json:"foodType"`
	Planned    bool     `json:"planned"`
	Configured bool     `json:"configured"`
	Grams      *int     `json:"grams,omitempty"`
	KcalPerKg  *float64 `json:"kcalPerKg,omitempty"`
}

// PrintPlanDailyCheck represents a single checkbox day on the fridge plan.
type PrintPlanDailyCheck struct {
	Index int    `json:"index"`
	Date  string `json:"date"`
}

// PrintPlanWeeklyWeightRow represents one weekly weigh-in target band row.
type PrintPlanWeeklyWeightRow struct {
	Week          int     `json:"week"`
	WeekStartDate string  `json:"weekStartDate"`
	TargetMinKg   float64 `json:"targetMinKg"`
	TargetMaxKg   float64 `json:"targetMaxKg"`
}

// PrintPlanData is the complete frozen snapshot for printable Markdown/HTML export.
type PrintPlanData struct {
	GeneratedDate   string                     `json:"generatedDate"`
	PetName         string                     `json:"petName"`
	Species         Species                    `json:"species"`
	CurrentWeightKg float64                    `json:"currentWeightKg"`
	TargetWeightKg  float64                    `json:"targetWeightKg"`
	BCSScore        *int                       `json:"bcsScore,omitempty"`
	PlanStartDate   string                     `json:"planStartDate"`
	CurrentWeek     int                        `json:"currentWeek"`
	DailyKcalMin    float64                    `json:"dailyKcalMin"`
	DailyKcalMax    float64                    `json:"dailyKcalMax"`
	PlanEndDate     string                     `json:"planEndDate"`
	DryLine         PrintPlanFoodLine          `json:"dryLine"`
	WetLine         PrintPlanFoodLine          `json:"wetLine"`
	DryRatioPercent *int                       `json:"dryRatioPercent,omitempty"`
	WetRatioPercent *int                       `json:"wetRatioPercent,omitempty"`
	WeighEveryDays  int                        `json:"weighEveryDays"`
	DailyChecks     []PrintPlanDailyCheck      `json:"dailyChecks"`
	WeeklyWeights   []PrintPlanWeeklyWeightRow `json:"weeklyWeights"`
}

// BuildPrintPlanInput provides inputs for building a printable plan snapshot.
type BuildPrintPlanInput struct {
	Pet           PetProfile
	Foods         []SavedFood
	WeightLogs    []WeightLog
	GeneratedDate string
}

// GetDietWeek returns the 1-indexed plan week between planStartDate and today.
func GetDietWeek(planStartDate, currentDate string) int {
	days := DiffDays(planStartDate, currentDate)
	week := int(math.Floor(float64(days)/7.0)) + 1
	if week < 1 {
		return 1
	}
	return week
}

func makeFoodLine(foodType FoodType, planned bool, food *SavedFood, grams int) PrintPlanFoodLine {
	line := PrintPlanFoodLine{
		FoodType:   foodType,
		Planned:    planned,
		Configured: planned && food != nil,
	}
	if planned && food != nil {
		g := grams
		k := food.KcalPerKg
		line.Grams = &g
		line.KcalPerKg = &k
	}
	return line
}

// BuildPrintPlanData computes the complete diet schedule, daily checklist, and weekly weight targets.
func BuildPrintPlanData(in BuildPrintPlanInput) PrintPlanData {
	genDate := in.GeneratedDate
	if genDate == "" {
		genDate = TodayISO()
	}
	planStartDate := genDate
	if in.Pet.DietStartDate != "" {
		planStartDate = NormalizeISODate(in.Pet.DietStartDate)
	}
	currentWeek := GetDietWeek(planStartDate, genDate)

	latestWeight := in.Pet.WeightKg
	if summary := SummarizeWeightLogs(in.WeightLogs); summary != nil {
		latestWeight = summary.CurrentKg
	}
	startWeightKg := in.Pet.WeightKg
	if in.Pet.DietStartWeightKg != nil && *in.Pet.DietStartWeightKg > 0 {
		startWeightKg = *in.Pet.DietStartWeightKg
	}
	referenceWeightKg := CalcDietReferenceWeightKg(in.WeightLogs, in.Pet.DietStartDate, currentWeek, startWeightKg)

	var planIdealWeightKg float64
	if in.Pet.IdealWeightKg != nil && *in.Pet.IdealWeightKg > 0 && *in.Pet.IdealWeightKg < in.Pet.WeightKg {
		planIdealWeightKg = *in.Pet.IdealWeightKg
	} else {
		planIdealWeightKg = math.Round(in.Pet.WeightKg*0.9*10.0) / 10.0
	}

	safePlan := CalcSafeWeightLossPlan(referenceWeightKg, &planIdealWeightKg, 1, in.Pet.Species)
	mer := CalcMER(in.Pet.WeightKg, in.Pet.LifeStage, in.Pet.Activity, in.Pet.Species)
	dailyKcalRange := CalcDietDailyKcalRange(mer, referenceWeightKg, safePlan.TargetMinKg, safePlan.TargetMaxKg)

	remPlan := CalcSafeWeightLossPlan(latestWeight, &planIdealWeightKg, 1, in.Pet.Species)
	totalRemainingWeeks := remPlan.TotalWeeksMax
	if totalRemainingWeeks < 4 {
		totalRemainingWeeks = 4
	}
	totalDays := totalRemainingWeeks * 7
	planEndDate := AddDays(genDate, totalDays-1)

	dailyKcal := dailyKcalRange.Max
	dryFood := LatestFood(in.Foods, FoodTypeDry)
	wetFood := LatestFood(in.Foods, FoodTypeWet)
	dryPlanned := CanRecordDry(in.Pet.FeedingMode)
	wetPlanned := CanRecordWet(in.Pet.FeedingMode)

	var dryKcalPerKg, wetKcalPerKg float64
	if dryFood != nil {
		dryKcalPerKg = dryFood.KcalPerKg
	}
	if wetFood != nil {
		wetKcalPerKg = wetFood.KcalPerKg
	}

	mixed := CalcMixedFeedingPlan(dailyKcal, dryKcalPerKg, wetKcalPerKg, in.Pet.MixedDryRatio)
	var dryGrams, wetGrams int
	if in.Pet.FeedingMode == FeedingModeMixed {
		dryGrams = int(math.Round(mixed.DryGrams))
		wetGrams = int(math.Round(mixed.WetGrams))
	} else {
		dryGrams = int(math.Round(CalcDailyGrams(dailyKcal, dryKcalPerKg)))
		wetGrams = int(math.Round(CalcDailyGrams(dailyKcal, wetKcalPerKg)))
	}

	var dryRatioPct, wetRatioPct *int
	if in.Pet.FeedingMode == FeedingModeMixed {
		d := int(math.Round(in.Pet.MixedDryRatio * 100))
		w := int(math.Round((1 - in.Pet.MixedDryRatio) * 100))
		dryRatioPct = &d
		wetRatioPct = &w
	}

	dailyChecks := make([]PrintPlanDailyCheck, totalDays)
	for i := 0; i < totalDays; i++ {
		dailyChecks[i] = PrintPlanDailyCheck{
			Index: i + 1,
			Date:  AddDays(genDate, i),
		}
	}

	weeklyWeights := make([]PrintPlanWeeklyWeightRow, totalRemainingWeeks)
	for i := 0; i < totalRemainingWeeks; i++ {
		wk := currentWeek + i
		p := CalcSafeWeightLossPlan(latestWeight, &planIdealWeightKg, i+1, in.Pet.Species)
		weeklyWeights[i] = PrintPlanWeeklyWeightRow{
			Week:          wk,
			WeekStartDate: AddDays(planStartDate, (wk-1)*7),
			TargetMinKg:   p.TargetMinKg,
			TargetMaxKg:   p.TargetMaxKg,
		}
	}

	return PrintPlanData{
		GeneratedDate:   genDate,
		PetName:         in.Pet.Name,
		Species:         in.Pet.Species,
		CurrentWeightKg: latestWeight,
		TargetWeightKg:  planIdealWeightKg,
		BCSScore:        in.Pet.BCSScore,
		PlanStartDate:   planStartDate,
		CurrentWeek:     currentWeek,
		DailyKcalMin:    dailyKcalRange.Min,
		DailyKcalMax:    dailyKcalRange.Max,
		PlanEndDate:     planEndDate,
		DryLine:         makeFoodLine(FoodTypeDry, dryPlanned, dryFood, dryGrams),
		WetLine:         makeFoodLine(FoodTypeWet, wetPlanned, wetFood, wetGrams),
		DryRatioPercent: dryRatioPct,
		WetRatioPercent: wetRatioPct,
		WeighEveryDays:  7,
		DailyChecks:     dailyChecks,
		WeeklyWeights:   weeklyWeights,
	}
}

func formatFoodLineText(line PrintPlanFoodLine, zh bool) string {
	if !line.Planned {
		if zh {
			return "未包含"
		}
		return "Not included"
	}
	if !line.Configured || line.Grams == nil || line.KcalPerKg == nil {
		if zh {
			return "未配置"
		}
		return "Not configured"
	}
	return fmt.Sprintf("%d g (%.0f kcal/kg)", *line.Grams, *line.KcalPerKg)
}

// RenderPlanMarkdown generates a clean, printable Markdown feeding and weight-loss plan.
func RenderPlanMarkdown(data PrintPlanData, unit WeightUnit, lang string) string {
	zh := lang == "zh"
	var b strings.Builder

	speciesText := string(data.Species)
	if zh {
		if data.Species == SpeciesCat {
			speciesText = "猫"
		} else {
			speciesText = "狗"
		}
	} else if data.Species == SpeciesCat {
		speciesText = "Cat"
	} else {
		speciesText = "Dog"
	}

	bcsText := "—"
	if data.BCSScore != nil {
		bcsText = fmt.Sprintf("%d / 9", *data.BCSScore)
	}

	if zh {
		fmt.Fprintf(&b, "# 宠物饮食与减重执行计划 — %s\n\n", data.PetName)
		fmt.Fprintf(&b, "- **生成日期**：%s\n", data.GeneratedDate)
		fmt.Fprintf(&b, "- **物种**：%s\n", speciesText)
		fmt.Fprintf(&b, "- **当前体重**：%s\n", FormatWeight(data.CurrentWeightKg, unit, 2))
		fmt.Fprintf(&b, "- **目标体重**：%s\n", FormatWeight(data.TargetWeightKg, unit, 2))
		fmt.Fprintf(&b, "- **BCS 体况评分**：%s\n", bcsText)
		fmt.Fprintf(&b, "- **计划开始日**：%s（第 %d 周，预计至 %s）\n", data.PlanStartDate, data.CurrentWeek, data.PlanEndDate)
		fmt.Fprintf(&b, "- **每日目标热量**：%.0f – %.0f kcal/天（固定减重速率 0.5–1.0%%/周）\n", data.DailyKcalMin, data.DailyKcalMax)
		fmt.Fprintf(&b, "- **建议称重频率**：每 %d 天一次\n\n", data.WeighEveryDays)

		b.WriteString("## 每日喂食克数\n\n")
		b.WriteString("| 食物类型 | 每日计划量 |\n| --- | --- |\n")
		fmt.Fprintf(&b, "| 干粮 | %s |\n", formatFoodLineText(data.DryLine, true))
		fmt.Fprintf(&b, "| 湿粮 | %s |\n", formatFoodLineText(data.WetLine, true))
		if data.DryRatioPercent != nil && data.WetRatioPercent != nil {
			fmt.Fprintf(&b, "\n> 干湿热量比例：干粮 %d%% · 湿粮 %d%%\n", *data.DryRatioPercent, *data.WetRatioPercent)
		}

		b.WriteString("\n## 连续 14 天喂食打卡\n\n")
		limit := len(data.DailyChecks)
		if limit > 14 {
			limit = 14
		}
		for i := 0; i < limit; i++ {
			c := data.DailyChecks[i]
			fmt.Fprintf(&b, "- [ ] 第 %02d 天（%s）\n", c.Index, c.Date)
		}

		b.WriteString("\n## 每周体重目标区间\n\n")
		fmt.Fprintf(&b, "| 周次 | 周起始日 | 目标区间（%s） | 实际体重（%s） |\n| --- | --- | --- | --- |\n", unit, unit)
		for _, w := range data.WeeklyWeights {
			fmt.Fprintf(&b, "| 第 %d 周 | %s | %.2f – %.2f | ________ |\n",
				w.Week, w.WeekStartDate, ToDisplayWeight(w.TargetMinKg, unit), ToDisplayWeight(w.TargetMaxKg, unit))
		}

		b.WriteString("\n## 注意事项与免责声明\n\n")
		b.WriteString("- 若体重下降过快（>1%/周）、食欲明显下降或 BCS ≥ 7/9，请先与兽医确认目标与热量。\n")
		b.WriteString("- 算法来源：RER = 70 × kg^0.75（PNA/APOP）；MER = RER × 生命阶段系数 × 活动系数（PNA/AAHA）；成分反算采用 AAFCO 修正 Atwater（蛋白 3.5 / 脂肪 8.5 / NFE 3.5）。\n")
		b.WriteString("- 本计划仅用于家庭喂食估算与体重记录，不替代兽医诊疗。\n")
	} else {
		fmt.Fprintf(&b, "# Pet Feeding & Weight-Loss Plan — %s\n\n", data.PetName)
		fmt.Fprintf(&b, "- **Generated**: %s\n", data.GeneratedDate)
		fmt.Fprintf(&b, "- **Species**: %s\n", speciesText)
		fmt.Fprintf(&b, "- **Current Weight**: %s\n", FormatWeight(data.CurrentWeightKg, unit, 2))
		fmt.Fprintf(&b, "- **Target Weight**: %s\n", FormatWeight(data.TargetWeightKg, unit, 2))
		fmt.Fprintf(&b, "- **BCS Score**: %s\n", bcsText)
		fmt.Fprintf(&b, "- **Plan Start**: %s (Week %d, projected end %s)\n", data.PlanStartDate, data.CurrentWeek, data.PlanEndDate)
		fmt.Fprintf(&b, "- **Daily Target Calories**: %.0f – %.0f kcal/day (fixed 0.5–1.0%%/week)\n", data.DailyKcalMin, data.DailyKcalMax)
		fmt.Fprintf(&b, "- **Weigh-in Frequency**: Every %d days\n\n", data.WeighEveryDays)

		b.WriteString("## Daily Feeding Amounts\n\n")
		b.WriteString("| Food Type | Planned Daily Amount |\n| --- | --- |\n")
		fmt.Fprintf(&b, "| Dry Food | %s |\n", formatFoodLineText(data.DryLine, false))
		fmt.Fprintf(&b, "| Wet Food | %s |\n", formatFoodLineText(data.WetLine, false))
		if data.DryRatioPercent != nil && data.WetRatioPercent != nil {
			fmt.Fprintf(&b, "\n> Calorie Ratio: Dry %d%% · Wet %d%%\n", *data.DryRatioPercent, *data.WetRatioPercent)
		}

		b.WriteString("\n## 14-Day Daily Feeding Checklist\n\n")
		limit := len(data.DailyChecks)
		if limit > 14 {
			limit = 14
		}
		for i := 0; i < limit; i++ {
			c := data.DailyChecks[i]
			fmt.Fprintf(&b, "- [ ] Day %02d (%s)\n", c.Index, c.Date)
		}

		b.WriteString("\n## Weekly Weight Target Schedule\n\n")
		fmt.Fprintf(&b, "| Week | Start Date | Target Band (%s) | Actual Weight (%s) |\n| --- | --- | --- | --- |\n", unit, unit)
		for _, w := range data.WeeklyWeights {
			fmt.Fprintf(&b, "| Week %d | %s | %.2f – %.2f | ________ |\n",
				w.Week, w.WeekStartDate, ToDisplayWeight(w.TargetMinKg, unit), ToDisplayWeight(w.TargetMaxKg, unit))
		}

		b.WriteString("\n## Notes & Veterinary Disclaimer\n\n")
		b.WriteString("- If weight drops faster than 1%/week, appetite decreases noticeably, or BCS is 7–9, consult your veterinarian.\n")
		b.WriteString("- Formulas: RER = 70 × kg^0.75 (PNA/APOP); MER = RER × life stage × activity (PNA/AAHA); AAFCO modified Atwater (3.5/8.5/3.5).\n")
		b.WriteString("- For home feeding estimates and weight logging only—not a substitute for veterinary diagnosis or care.\n")
	}
	return b.String()
}

// RenderPlanHTML generates a standalone A4 portrait printable HTML document for fridge display.
func RenderPlanHTML(data PrintPlanData, unit WeightUnit, lang string) string {
	zh := lang == "zh"
	title := fmt.Sprintf("Pet Calorie Plan — %s", data.PetName)
	heading := fmt.Sprintf("Feeding & Weight-Loss Plan — %s", data.PetName)
	species := "Cat"
	if data.Species == SpeciesDog {
		species = "Dog"
	}
	if zh {
		title = fmt.Sprintf("宠物减重执行表 — %s", data.PetName)
		heading = fmt.Sprintf("冰箱执行计划表 — %s", data.PetName)
		if data.Species == SpeciesCat {
			species = "猫"
		} else {
			species = "狗"
		}
	}
	bcsText := "—"
	if data.BCSScore != nil {
		bcsText = fmt.Sprintf("%d / 9", *data.BCSScore)
	}

	var checkRows strings.Builder
	limit := len(data.DailyChecks)
	if limit > 14 {
		limit = 14
	}
	for i := 0; i < limit; i++ {
		c := data.DailyChecks[i]
		fmt.Fprintf(&checkRows, `<div class="check-cell"><span class="box"></span><span>%02d · %s</span></div>`, c.Index, html.EscapeString(c.Date))
	}

	var weekRows strings.Builder
	for _, w := range data.WeeklyWeights {
		fmt.Fprintf(&weekRows, `<tr><td>W%d</td><td>%s</td><td>%.2f – %.2f %s</td><td></td></tr>`,
			w.Week, html.EscapeString(w.WeekStartDate),
			ToDisplayWeight(w.TargetMinKg, unit), ToDisplayWeight(w.TargetMaxKg, unit), html.EscapeString(string(unit)))
	}

	ratioRow := ""
	if data.DryRatioPercent != nil && data.WetRatioPercent != nil {
		if zh {
			ratioRow = fmt.Sprintf(`<p class="meta">干湿热量比例：干粮 %d%% · 湿粮 %d%%</p>`, *data.DryRatioPercent, *data.WetRatioPercent)
		} else {
			ratioRow = fmt.Sprintf(`<p class="meta">Calorie ratio: Dry %d%% · Wet %d%%</p>`, *data.DryRatioPercent, *data.WetRatioPercent)
		}
	}

	lblFood, lblDry, lblWet, lblCheck, lblWeekly, lblNotes := "Daily Feeding", "Dry Food", "Wet Food", "14-Day Feeding Checklist", "Weekly Weight Targets", "Notes & Disclaimer"
	noteBody := "If weight drops faster than 1%/week, appetite drops, or BCS ≥ 7/9, consult your veterinarian. Formulas: RER = 70 × kg^0.75 (PNA/APOP), MER = RER × life stage × activity (PNA/AAHA), AAFCO modified Atwater (3.5/8.5/3.5). For home feeding estimates only—not a substitute for veterinary care."
	if zh {
		lblFood, lblDry, lblWet, lblCheck, lblWeekly, lblNotes = "每日喂食计划", "干粮", "湿粮", "连续 14 天完成打勾", "每周体重目标区间", "注意事项与非兽医声明"
		noteBody = "若体重下降过快（>1%/周）、食欲明显下降或 BCS ≥ 7/9，请先与兽医确认目标与热量。算法依据：RER = 70 × kg^0.75（PNA/APOP），MER = RER × 生命阶段 × 活动系数（PNA/AAHA），AAFCO 修正 Atwater（3.5/8.5/3.5）。本表仅用于家庭喂食与称重记录，不替代兽医诊疗。"
	}

	return fmt.Sprintf(`<!doctype html>
<html lang="%s">
<head>
<meta charset="utf-8">
<title>%s</title>
<style>
@page { size: A4 portrait; margin: 14mm; }
body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; color: #111827; max-width: 740px; margin: 0 auto; line-height: 1.45; }
h1 { font-size: 20px; margin: 0 0 6px; color: #065f46; }
h2 { font-size: 14px; margin: 16px 0 8px; border-bottom: 1px solid #d1d5db; padding-bottom: 4px; color: #047857; }
.summary { display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px; background: #ecfdf5; border: 1px solid #a7f3d0; border-radius: 8px; padding: 10px; font-size: 12px; }
.meta { font-size: 12px; color: #4b5563; margin: 4px 0 10px; }
table { width: 100%%; border-collapse: collapse; font-size: 12px; }
th, td { border: 1px solid #d1d5db; padding: 6px 8px; text-align: left; }
th { background: #f3f4f6; }
.checks { display: grid; grid-template-columns: repeat(2, 1fr); gap: 6px; font-size: 12px; }
.check-cell { display: flex; align-items: center; gap: 8px; border: 1px solid #e5e7eb; border-radius: 6px; padding: 5px 8px; }
.box { display: inline-block; width: 13px; height: 13px; border: 1.5px solid #059669; border-radius: 3px; }
.note { font-size: 11px; color: #4b5563; background: #f9fafb; border: 1px solid #e5e7eb; border-radius: 6px; padding: 8px 10px; }
</style>
</head>
<body>
<h1>%s</h1>
<p class="meta">%s · %s · BCS %s · %s → %s</p>
<div class="summary">
  <div><strong>Weight:</strong> %s → %s</div>
  <div><strong>Daily kcal:</strong> %.0f – %.0f kcal</div>
  <div><strong>Week:</strong> #%d (weigh every %dd)</div>
</div>
<h2>%s</h2>
<table>
  <tr><th>%s</th><td>%s</td></tr>
  <tr><th>%s</th><td>%s</td></tr>
</table>
%s
<h2>%s</h2>
<div class="checks">%s</div>
<h2>%s</h2>
<table>
  <thead><tr><th>Week</th><th>Start</th><th>Target Range</th><th>Actual</th></tr></thead>
  <tbody>%s</tbody>
</table>
<h2>%s</h2>
<div class="note">%s</div>
</body>
</html>
`,
		html.EscapeString(lang),
		html.EscapeString(title),
		html.EscapeString(heading),
		html.EscapeString(species),
		html.EscapeString(data.GeneratedDate),
		html.EscapeString(bcsText),
		html.EscapeString(data.PlanStartDate),
		html.EscapeString(data.PlanEndDate),
		html.EscapeString(FormatWeight(data.CurrentWeightKg, unit, 2)),
		html.EscapeString(FormatWeight(data.TargetWeightKg, unit, 2)),
		data.DailyKcalMin,
		data.DailyKcalMax,
		data.CurrentWeek,
		data.WeighEveryDays,
		html.EscapeString(lblFood),
		html.EscapeString(lblDry),
		html.EscapeString(formatFoodLineText(data.DryLine, zh)),
		html.EscapeString(lblWet),
		html.EscapeString(formatFoodLineText(data.WetLine, zh)),
		ratioRow,
		html.EscapeString(lblCheck),
		checkRows.String(),
		html.EscapeString(lblWeekly),
		weekRows.String(),
		html.EscapeString(lblNotes),
		html.EscapeString(noteBody),
	)
}
