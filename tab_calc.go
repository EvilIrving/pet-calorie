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

	"github.com/EvilIrving/pet-calorie/internal/nutrition"
)

func calculatorTab(cx *core.Scope, s *appState, colors ui.Colors) core.Node {
	modeOptions := func() []ui.Option[nutrition.FeedingMode] {
		d := s.dict()
		return []ui.Option[nutrition.FeedingMode]{
			{Value: nutrition.FeedingModeDry, Label: d.ModeDry},
			{Value: nutrition.FeedingModeWet, Label: d.ModeWet},
			{Value: nutrition.FeedingModeMixed, Label: d.ModeMixed},
		}
	}

	foodTypeOptions := func() []ui.Option[nutrition.FoodType] {
		d := s.dict()
		return []ui.Option[nutrition.FoodType]{
			{Value: nutrition.FoodTypeDry, Label: d.ModeDry},
			{Value: nutrition.FoodTypeWet, Label: d.ModeWet},
		}
	}

	calcDailyBreakdown := func() (mer, dryGrams, wetGrams float64) {
		pet := s.activePet.Get()
		mer = nutrition.CalcMER(pet.WeightKg, pet.LifeStage, pet.Activity, pet.Species)
		dryKcal := parseNonNegativeFloat(s.dryKcalInput.Get())
		wetKcal := parseNonNegativeFloat(s.wetKcalInput.Get())
		mode := s.modeInput.Get()
		switch mode {
		case nutrition.FeedingModeDry:
			dryGrams = nutrition.CalcDailyGrams(mer, dryKcal)
		case nutrition.FeedingModeWet:
			wetGrams = nutrition.CalcDailyGrams(mer, wetKcal)
		case nutrition.FeedingModeMixed:
			plan := nutrition.CalcMixedFeedingPlan(mer, dryKcal, wetKcal, s.dryRatioInput.Get()/100.0)
			dryGrams = plan.DryGrams
			wetGrams = plan.WetGrams
		}
		return mer, dryGrams, wetGrams
	}

	labeledField := func(labelFn func() string, ctrl core.Node, minW core.Length) core.Node {
		return field.Root{
			LabelFunc: labelFn,
			View: core.View{
				Style: core.Style{FlexGrow: 1, MinWidth: minW, Gap: 5},
				Children: []core.Node{
					field.Label{
						View: core.View{
							Style:     core.Style{FontSize: 12, FontWeight: ui.Medium},
							StyleFunc: ui.Colored(colors.Muted),
						},
					},
					ctrl,
				},
			},
		}
	}

	return agent.Section{
		Label: "Calculator",
		Style: core.Style{Width: core.Pct(100), Gap: 16},
		Children: []core.Node{
			// Daily Feeding Result Card
			cardBox(colors, "calc-result-card",
				cardTitleRow(colors, lucide.Utensils, func() string { return s.dict().DailyEnergySummary }),
				core.View{
					Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 12},
					Children: []core.Node{
						metricTile(colors, "calc-mer-tile",
							func() string { return s.dict().MERLabel },
							func() string {
								mer, _, _ := calcDailyBreakdown()
								return fmt.Sprintf("%.0f kcal/d", mer)
							}, false),
						metricTile(colors, "calc-dry-grams-tile",
							func() string { return s.dict().DailyDryGrams },
							func() string {
								_, dg, _ := calcDailyBreakdown()
								if dg <= 0 {
									return "—"
								}
								return fmt.Sprintf("%.0f g", math.Round(dg))
							}, true),
						metricTile(colors, "calc-wet-grams-tile",
							func() string { return s.dict().DailyWetGrams },
							func() string {
								_, _, wg := calcDailyBreakdown()
								if wg <= 0 {
									return "—"
								}
								return fmt.Sprintf("%.0f g", math.Round(wg))
							}, true),
					},
				},
			),

			// Feeding Mode & Direct kcal/kg
			cardBox(colors, "calc-density-card",
				cardTitleRow(colors, lucide.Calculator, func() string { return s.dict().DirectDensity }),
				core.View{
					Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 14},
					Children: []core.Node{
						labeledField(func() string { return s.dict().FeedingMode },
							nsgoui.Select[nutrition.FeedingMode]{
								TestID:      "calc-mode-select",
								OptionsFunc: modeOptions,
								Value:       s.modeInput.Get,
								OnChange:    s.updateFeedingMode,
								Style:       core.Style{Width: core.Pct(100)},
							}, core.Pt(180)),
						labeledField(func() string { return s.dict().DryKcalPerKg },
							nsgoui.Input{
								TestID:       "calc-dry-kcal-input",
								KeyboardType: core.KeyboardDecimal,
								Value:        s.dryKcalInput.Get,
								OnChange:     s.dryKcalInput.Set,
							}, core.Pt(160)),
						labeledField(func() string { return s.dict().WetKcalPerKg },
							nsgoui.Input{
								TestID:       "calc-wet-kcal-input",
								KeyboardType: core.KeyboardDecimal,
								Value:        s.wetKcalInput.Get,
								OnChange:     s.wetKcalInput.Set,
							}, core.Pt(160)),
					},
				},
				core.Show{
					When: func() bool { return s.modeInput.Get() == nutrition.FeedingModeMixed },
					Then: func(cx *core.Scope) core.Node {
						return core.View{
							Style: core.Style{Gap: 6},
							Children: []core.Node{
								core.Text{
									ContentFunc: func() string {
										pct := int(math.Round(s.dryRatioInput.Get()))
										return fmt.Sprintf("%s: %d%% / %d%%", s.dict().DryCalorieRatio, pct, 100-pct)
									},
									Style:     core.Style{FontSize: 12, FontWeight: ui.Medium, FontVariant: core.FontTabularNums},
									StyleFunc: ui.Colored(colors.Text),
								},
								nsgoui.Slider{
									TestID:    "calc-dry-ratio-slider",
									LabelFunc: func() string { return s.dict().DryCalorieRatio },
									Min:       10,
									Max:       90,
									Step:      5,
									Value:     s.dryRatioInput.Get,
									OnChange:  s.updateDryRatioPct,
									Style:     core.Style{Width: core.Pct(100)},
								},
							},
						}
					},
				},
			),

			// AAFCO Macro Reverse-Calculator
			cardBox(colors, "calc-macro-card",
				cardTitleRow(colors, lucide.Sparkles, func() string { return s.dict().MacroReverseCalc }),
				core.View{
					Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 10},
					Children: []core.Node{
						labeledField(func() string { return s.dict().ProteinPct },
							nsgoui.Input{TestID: "macro-protein-input", KeyboardType: core.KeyboardDecimal, Value: s.proteinInput.Get, OnChange: s.proteinInput.Set}, core.Pt(110)),
						labeledField(func() string { return s.dict().FatPct },
							nsgoui.Input{TestID: "macro-fat-input", KeyboardType: core.KeyboardDecimal, Value: s.fatInput.Get, OnChange: s.fatInput.Set}, core.Pt(110)),
						labeledField(func() string { return s.dict().AshPct },
							nsgoui.Input{TestID: "macro-ash-input", KeyboardType: core.KeyboardDecimal, Value: s.ashInput.Get, OnChange: s.ashInput.Set}, core.Pt(110)),
						labeledField(func() string { return s.dict().FiberPct },
							nsgoui.Input{TestID: "macro-fiber-input", KeyboardType: core.KeyboardDecimal, Value: s.fiberInput.Get, OnChange: s.fiberInput.Set}, core.Pt(110)),
						labeledField(func() string { return s.dict().MoisturePct },
							nsgoui.Input{TestID: "macro-moisture-input", KeyboardType: core.KeyboardDecimal, Value: s.moistureInput.Get, OnChange: s.moistureInput.Set}, core.Pt(110)),
					},
				},
				core.View{
					Style: core.Style{
						Direction:      core.Row,
						Wrap:           core.Wrap,
						JustifyContent: core.JustifySpaceBetween,
						AlignItems:     core.AlignCenter,
						Padding:        core.All(12),
						CornerRadius:   10,
						Gap:            12,
					},
					StyleFunc: func() core.Style { return core.Style{Background: colors.Inset()} },
					Children: []core.Node{
						core.Text{
							TestID: "macro-result-text",
							ContentFunc: func() string {
								d := s.dict()
								a := s.currentMacroAnalysis()
								return fmt.Sprintf("%s: %.0f kcal/kg (%.0f kcal/100g) · %s %.1f%% · %s %.1f%% · %s %.1f%%",
									d.EstimatedDensity, a.KcalPerKg, a.KcalPer100g,
									d.DryMatterLabel, a.DryMatterPercent,
									d.NFEAsFedLabel, a.NFEPercentAsFed,
									d.NFEDryMatterLabel, a.NFEPercentOnDryMatter)
							},
							Style:     core.Style{FontSize: 12, FontWeight: ui.Medium, FontVariant: core.FontTabularNums, FlexShrink: core.Shrink(1)},
							StyleFunc: ui.Colored(colors.Text),
						},
						core.View{
							Style: core.Style{Direction: core.Row, Gap: 8},
							Children: []core.Node{
								nsgoui.Button{
									TestID:    "apply-macro-dry-btn",
									Variant:   ui.ButtonTinted,
									Size:      ui.SizeSmall,
									TextFunc:  func() string { return s.dict().ApplyMacrosToDry },
									LabelFunc: func() string { return s.dict().ApplyMacrosToDry },
									OnPress:   func() { s.applyMacrosTo(nutrition.FoodTypeDry) },
								},
								nsgoui.Button{
									TestID:    "apply-macro-wet-btn",
									Variant:   ui.ButtonSecondary,
									Size:      ui.SizeSmall,
									TextFunc:  func() string { return s.dict().ApplyMacrosToWet },
									LabelFunc: func() string { return s.dict().ApplyMacrosToWet },
									OnPress:   func() { s.applyMacrosTo(nutrition.FoodTypeWet) },
								},
							},
						},
					},
				},
			),

			// Favorite Foods Section
			cardBox(colors, "calc-favorites-card",
				cardTitleRow(colors, lucide.Heart, func() string { return s.dict().FavoriteFoods }),
				core.View{
					Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignEnd, Gap: 10},
					Children: []core.Node{
						labeledField(func() string { return s.dict().FoodName },
							nsgoui.Input{
								TestID:   "food-name-input",
								Value:    s.foodNameInput.Get,
								OnChange: s.foodNameInput.Set,
							}, core.Pt(180)),
						labeledField(func() string { return s.dict().FoodType },
							nsgoui.Select[nutrition.FoodType]{
								TestID:      "food-type-select",
								OptionsFunc: foodTypeOptions,
								Value:       s.foodTypeInput.Get,
								OnChange:    s.foodTypeInput.Set,
								Style:       core.Style{Width: core.Pct(100)},
							}, core.Pt(140)),
						nsgoui.Button{
							TestID:    "save-favorite-food-btn",
							Variant:   ui.ButtonPrimary,
							Icon:      lucide.Plus,
							TextFunc:  func() string { return s.dict().SaveFavoriteFood },
							LabelFunc: func() string { return s.dict().SaveFavoriteFood },
							OnPress:   s.saveFavoriteFood,
						},
					},
				},
				core.Show{
					When: func() bool { return len(s.foods.Get()) == 0 },
					Then: func(cx *core.Scope) core.Node {
						return core.Text{
							ContentFunc: func() string { return s.dict().NoFavoriteFoods },
							Style:       core.Style{FontSize: 12},
							StyleFunc:   ui.Colored(colors.Muted),
						}
					},
					Else: func(cx *core.Scope) core.Node {
						return core.View{
							Style: core.Style{Gap: 8},
							Children: []core.Node{
								core.Each(s.foods.Get, func(f nutrition.SavedFood) int { return f.ID },
									func(cx *core.Scope, item func() nutrition.SavedFood, _ func() int) core.Node {
										return core.View{
											Style: core.Style{
												Direction:      core.Row,
												Wrap:           core.Wrap,
												JustifyContent: core.JustifySpaceBetween,
												AlignItems:     core.AlignCenter,
												Padding:        core.Edges{Top: 8, Right: 12, Bottom: 8, Left: 12},
												CornerRadius:   10,
												BorderWidth:    1,
												Gap:            8,
											},
											StyleFunc: func() core.Style {
												return core.Style{Background: colors.Inset(), BorderColor: colors.Border()}
											},
											Children: []core.Node{
												core.View{
													Style: core.Style{Gap: 2},
													Children: []core.Node{
														core.Text{
															ContentFunc: func() string { return item().Name },
															Style:       core.Style{FontSize: 13, FontWeight: ui.Semibold},
															StyleFunc:   ui.Colored(colors.Text),
														},
														core.Text{
															ContentFunc: func() string {
																f := item()
																ft := s.dict().ModeDry
																if f.FoodType == nutrition.FoodTypeWet {
																	ft = s.dict().ModeWet
																}
																return fmt.Sprintf("%s · %.0f kcal/kg", ft, f.KcalPerKg)
															},
															Style:     core.Style{FontSize: 11, FontVariant: core.FontTabularNums},
															StyleFunc: ui.Colored(colors.Muted),
														},
													},
												},
												core.View{
													Style: core.Style{Direction: core.Row, Gap: 6},
													Children: []core.Node{
														nsgoui.Button{
															Variant: ui.ButtonTinted,
															Size:    ui.SizeSmall,
															TextFunc: func() string { return s.dict().ApplyFood },
															LabelFunc: func() string {
																return fmt.Sprintf("%s %s", s.dict().ApplyFood, item().Name)
															},
															OnPress: func() { s.applySavedFood(item()) },
														},
														nsgoui.Button{
															Variant: ui.ButtonDanger,
															Size:    ui.SizeSmall,
															Icon:    lucide.Trash,
															LabelFunc: func() string {
																return fmt.Sprintf("%s %s", s.dict().DeleteFood, item().Name)
															},
															OnPress: func() { s.deleteSavedFood(item().ID) },
														},
													},
												},
											},
										}
									}),
							},
						}
					},
				},
			),
		},
	}
}
