package main

import (
	"fmt"
	"math"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/nsgo-ui/pkg/agent"
	"github.com/nsgo-dev/nsgo-ui/pkg/field"
	"github.com/nsgo-dev/nsgo-ui/pkg/nsgoui"
	"github.com/nsgo-dev/nsgo-ui/pkg/progress"

	"github.com/EvilIrving/pet-calorie/internal/nutrition"
)

type dietSnapshot struct {
	canStart       bool
	plan           nutrition.PrintPlanData
	mer            float64
	deficit        nutrition.KcalRange
	progressPct    float64
	totalWeeksMax  int
	tips           []nutrition.PlanTip
	todaySummary   *nutrition.FeedingSummary
}

func computeDietSnapshot(s *appState) dietSnapshot {
	pet := s.activePet.Get()
	foods := s.foods.Get()
	wLogs := s.weightLogs.Get()
	fLogs := s.feedingLogs.Get()

	today := nutrition.TodayISO()
	canStart := nutrition.CanStartDietPlan(pet, foods)
	plan := nutrition.BuildPrintPlanData(nutrition.BuildPrintPlanInput{
		Pet:           pet,
		Foods:         foods,
		WeightLogs:    wLogs,
		GeneratedDate: today,
	})

	startWeight := pet.WeightKg
	if pet.DietStartWeightKg != nil && *pet.DietStartWeightKg > 0 {
		startWeight = *pet.DietStartWeightKg
	}
	refWeight := nutrition.CalcDietReferenceWeightKg(wLogs, pet.DietStartDate, plan.CurrentWeek, startWeight)
	safe := nutrition.CalcSafeWeightLossPlan(refWeight, &plan.TargetWeightKg, 1, pet.Species)
	mer := nutrition.CalcMER(pet.WeightKg, pet.LifeStage, pet.Activity, pet.Species)
	deficit := nutrition.CalcDietCalorieDeficitRange(refWeight, safe.TargetMinKg, safe.TargetMaxKg)

	overall := nutrition.CalcSafeWeightLossPlan(startWeight, &plan.TargetWeightKg, 1, pet.Species)
	totalWeeks := overall.TotalWeeksMax
	if totalWeeks < 1 {
		totalWeeks = len(plan.WeeklyWeights)
	}
	pct := 0.0
	if totalWeeks > 0 && pet.DietStartDate != "" {
		pct = math.Min(100, math.Max(0, (float64(plan.CurrentWeek)/float64(totalWeeks))*100))
	}

	var todayLog *nutrition.FeedingLog
	for i := range fLogs {
		if nutrition.NormalizeISODate(fLogs[i].Date) == today {
			todayLog = &fLogs[i]
			break
		}
	}
	var dryDens, wetDens float64
	if df := nutrition.LatestFood(foods, nutrition.FoodTypeDry); df != nil {
		dryDens = df.KcalPerKg
	}
	if wf := nutrition.LatestFood(foods, nutrition.FoodTypeWet); wf != nil {
		wetDens = wf.KcalPerKg
	}
	todaySummary := nutrition.SummarizeFeeding(todayLog, dryDens, wetDens, plan.DailyKcalMax)

	tips := nutrition.GetPlanTips(nutrition.PlanTipsInput{
		BCSScore:    pet.BCSScore,
		WeightLogs:  wLogs,
		FeedingLogs: fLogs,
		TargetKcal:  plan.DailyKcalMax,
		Today:       today,
	})

	return dietSnapshot{
		canStart:      canStart,
		plan:          plan,
		mer:           mer,
		deficit:       deficit,
		progressPct:   pct,
		totalWeeksMax: totalWeeks,
		tips:          tips,
		todaySummary:  todaySummary,
	}
}

func dietTab(cx *core.Scope, s *appState, colors ui.Colors) core.Node {
	snap := func() dietSnapshot { return computeDietSnapshot(s) }

	return agent.Section{
		Label: "Diet Plan",
		Style: core.Style{Width: core.Pct(100), Gap: 16},
		Children: []core.Node{
			// Weekly Goal & Progress Card
			cardBox(colors, "diet-goal-card",
				core.View{
					Style: core.Style{Direction: core.Row, Wrap: core.Wrap, JustifyContent: core.JustifySpaceBetween, AlignItems: core.AlignCenter, Gap: 10},
					Children: []core.Node{
						core.View{
							Style: core.Style{Gap: 2},
							Children: []core.Node{
								cardTitleRow(colors, lucide.Target, func() string {
									return fmt.Sprintf(s.dict().WeekTargetTitle, snap().plan.CurrentWeek)
								}),
								core.Text{
									ContentFunc: func() string { return s.dict().FixedRateNote },
									Style:       core.Style{FontSize: 12},
									StyleFunc:   ui.Colored(colors.Muted),
								},
							},
						},
						nsgoui.Button{
							TestID:  "start-diet-btn",
							Variant: ui.ButtonPrimary,
							Size:    ui.SizeSmall,
							Icon:    lucide.RefreshCw,
							Disabled: func() bool {
								return !snap().canStart
							},
							TextFunc: func() string {
								if s.activePet.Get().DietStartDate != "" {
									return s.dict().RestartDietPlan
								}
								return s.dict().StartDietPlan
							},
							LabelFunc: func() string { return s.dict().StartDietPlan },
							OnPress:   s.startDietPlan,
						},
					},
				},
				core.Show{
					When: func() bool { return !snap().canStart },
					Then: func(cx *core.Scope) core.Node {
						return core.View{
							Style: core.Style{
								Direction:    core.Row,
								AlignItems:   core.AlignCenter,
								Gap:          8,
								Padding:      core.All(10),
								CornerRadius: 8,
								Background:   amberTintBg,
							},
							Children: []core.Node{
								ui.Icon(lucide.TriangleAlert, 15, ui.Fixed(amberText)),
								core.Text{
									ContentFunc: func() string { return s.dict().DietNeedsFoodAndBCS },
									Style:       core.Style{FontSize: 12, Color: amberText, FlexShrink: core.Shrink(1)},
								},
							},
						}
					},
				},
				// Emerald Progress Bar (pkg/progress)
				progress.Root{
					Value: func() float64 { return snap().progressPct },
					Max:   100,
					View: core.View{
						TestID: "diet-progress",
						Label:  "Diet Plan Progress",
						Style:  core.Style{Width: core.Pct(100), Gap: 6},
						Children: []core.Node{
							core.View{
								Style: core.Style{Direction: core.Row, JustifyContent: core.JustifySpaceBetween, AlignItems: core.AlignCenter},
								Children: []core.Node{
									progress.Label{
										View: core.View{
											Children: []core.Node{
												core.Text{
													ContentFunc: func() string { return s.dict().OverallProgress },
													Style:       core.Style{FontSize: 12, FontWeight: ui.Medium},
													StyleFunc:   ui.Colored(colors.Muted),
												},
											},
										},
									},
									progress.Value{
										Text: core.Text{
											Style:     core.Style{FontSize: 12, FontWeight: ui.Semibold, FontVariant: core.FontTabularNums, Color: emeraldPrimary},
										},
									},
								},
							},
							progress.Track{
								View: core.View{
									Style: core.Style{
										Width:        core.Pct(100),
										Height:       core.Pt(10),
										CornerRadius: 999,
										Overflow:     core.Hidden,
									},
									StyleFunc: func() core.Style { return core.Style{Background: colors.Track()} },
									Children: []core.Node{
										progress.Indicator{
											View: core.View{
												Style: core.Style{
													Height:       core.Pct(100),
													CornerRadius: 999,
													Background:   emeraldPrimary,
												},
											},
										},
									},
								},
							},
						},
					},
				},
				// Metric Tiles: Daily Kcal Range, Deficit, Target Weight Band (2 decimals)
				core.View{
					Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 12},
					Children: []core.Node{
						metricTile(colors, "diet-kcal-tile",
							func() string { return s.dict().DailyCalorieRange },
							func() string {
								sn := snap()
								return fmt.Sprintf("%.0f–%.0f kcal", sn.plan.DailyKcalMin, sn.plan.DailyKcalMax)
							}, true),
						metricTile(colors, "diet-deficit-tile",
							func() string { return s.dict().DeficitRange },
							func() string {
								sn := snap()
								return fmt.Sprintf("MER %.0f · −%.0f–%.0f", sn.mer, sn.deficit.Min, sn.deficit.Max)
							}, false),
						metricTile(colors, "diet-weight-band-tile",
							func() string { return s.dict().TargetWeightBand },
							func() string {
								sn := snap()
								u := s.unit.Get()
								if len(sn.plan.WeeklyWeights) == 0 {
									return "—"
								}
								w := sn.plan.WeeklyWeights[0]
								return fmt.Sprintf("%.2f–%.2f %s",
									nutrition.ToDisplayWeight(w.TargetMinKg, u),
									nutrition.ToDisplayWeight(w.TargetMaxKg, u), u)
							}, false),
					},
				},
				// Daily Dry / Wet Gram Recommendations
				core.View{
					Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 12},
					Children: []core.Node{
						metricTile(colors, "diet-dry-grams-tile",
							func() string { return s.dict().DailyDryGrams },
							func() string {
								line := snap().plan.DryLine
								if !line.Configured || line.Grams == nil {
									return "—"
								}
								return fmt.Sprintf("%d g", *line.Grams)
							}, false),
						metricTile(colors, "diet-wet-grams-tile",
							func() string { return s.dict().DailyWetGrams },
							func() string {
								line := snap().plan.WetLine
								if !line.Configured || line.Grams == nil {
									return "—"
								}
								return fmt.Sprintf("%d g", *line.Grams)
							}, false),
					},
				},
			),

			// Today's Actual Feeding Logger
			cardBox(colors, "diet-feeding-card",
				core.View{
					Style: core.Style{Direction: core.Row, JustifyContent: core.JustifySpaceBetween, AlignItems: core.AlignCenter},
					Children: []core.Node{
						cardTitleRow(colors, lucide.Utensils, func() string { return s.dict().TodayActualFeeding }),
						core.Text{
							TestID: "diet-feeding-delta",
							ContentFunc: func() string {
								sum := snap().todaySummary
								if sum == nil {
									return ""
								}
								if sum.DeltaKcal == 0 {
									return fmt.Sprintf("%d kcal · %s", sum.ActualKcal, s.dict().SameAsPlan)
								}
								return fmt.Sprintf("%d kcal · "+s.dict().DeltaVsPlan, sum.ActualKcal, sum.DeltaKcal)
							},
							Style:     core.Style{FontSize: 12, FontWeight: ui.Semibold, FontVariant: core.FontTabularNums, Color: tealSecondary},
						},
					},
				},
				core.View{
					Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignEnd, Gap: 12},
					Children: []core.Node{
						field.Root{
							LabelFunc: func() string { return s.dict().ActualDryGrams },
							View: core.View{
								Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(150), Gap: 5},
								Children: []core.Node{
									field.Label{View: core.View{Style: core.Style{FontSize: 12}, StyleFunc: ui.Colored(colors.Muted)}},
									nsgoui.Input{
										TestID:       "diet-actual-dry-input",
										KeyboardType: core.KeyboardDecimal,
										Value:        s.actualDryInput.Get,
										OnChange:     s.actualDryInput.Set,
									},
								},
							},
						},
						field.Root{
							LabelFunc: func() string { return s.dict().ActualWetGrams },
							View: core.View{
								Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(150), Gap: 5},
								Children: []core.Node{
									field.Label{View: core.View{Style: core.Style{FontSize: 12}, StyleFunc: ui.Colored(colors.Muted)}},
									nsgoui.Input{
										TestID:       "diet-actual-wet-input",
										KeyboardType: core.KeyboardDecimal,
										Value:        s.actualWetInput.Get,
										OnChange:     s.actualWetInput.Set,
									},
								},
							},
						},
						nsgoui.Button{
							TestID:    "save-actual-feeding-btn",
							Variant:   ui.ButtonSecondary,
							Icon:      lucide.Check,
							TextFunc:  func() string { return s.dict().SaveActualFeeding },
							LabelFunc: func() string { return s.dict().SaveActualFeeding },
							OnPress:   s.saveTodayFeeding,
						},
					},
				},
			),

			// Contextual Tips
			core.Show{
				When: func() bool { return len(snap().tips) > 0 },
				Then: func(cx *core.Scope) core.Node {
					return cardBox(colors, "diet-tips-card",
						cardTitleRow(colors, lucide.Info, func() string { return s.dict().PlanTipsTitle }),
						core.View{
							Style: core.Style{Gap: 6},
							Children: []core.Node{
								core.Each(func() []nutrition.PlanTip { return snap().tips },
									func(t nutrition.PlanTip) nutrition.PlanTipKey { return t.MessageKey },
									func(cx *core.Scope, item func() nutrition.PlanTip, _ func() int) core.Node {
										return core.View{
											Style: core.Style{
												Direction:    core.Row,
												AlignItems:   core.AlignCenter,
												Gap:          8,
												Padding:      core.Edges{Top: 6, Right: 10, Bottom: 6, Left: 10},
												CornerRadius: 8,
											},
											StyleFunc: func() core.Style { return core.Style{Background: colors.Inset()} },
											Children: []core.Node{
												ui.Icon(lucide.TriangleAlert, 14, ui.Fixed(amberText)),
												core.Text{
													ContentFunc: func() string {
														return nutrition.GetPlanTipMessage(item().MessageKey, s.locale.Get())
													},
													Style:     core.Style{FontSize: 12, FlexShrink: core.Shrink(1)},
													StyleFunc: ui.Colored(colors.Text),
												},
											},
										}
									}),
							},
						},
					)
				},
			},

			// Export Printable Plan (Markdown / HTML)
			cardBox(colors, "diet-export-card",
				cardTitleRow(colors, lucide.Printer, func() string { return s.dict().ExportSection }),
				core.View{
					Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 10},
					Children: []core.Node{
						nsgoui.Button{
							TestID:    "export-md-btn",
							Variant:   ui.ButtonSecondary,
							Icon:      lucide.FileText,
							TextFunc:  func() string { return s.dict().ExportMarkdown },
							LabelFunc: func() string { return s.dict().ExportMarkdown },
							OnPress:   func() { s.exportPlan(false) },
						},
						nsgoui.Button{
							TestID:    "export-html-btn",
							Variant:   ui.ButtonPrimary,
							Icon:      lucide.Download,
							TextFunc:  func() string { return s.dict().ExportHTML },
							LabelFunc: func() string { return s.dict().ExportHTML },
							OnPress:   func() { s.exportPlan(true) },
						},
					},
				},
			),
		},
	}
}
