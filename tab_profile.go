package main

import (
	"fmt"
	"math"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/nsgo-ui/pkg/agent"
	"github.com/nsgo-dev/nsgo-ui/pkg/alertdialog"
	"github.com/nsgo-dev/nsgo-ui/pkg/field"
	"github.com/nsgo-dev/nsgo-ui/pkg/nsgoui"

	"github.com/EvilIrving/pet-calorie/internal/nutrition"
)

func profileTab(cx *core.Scope, s *appState, colors ui.Colors) core.Node {
	speciesOptions := func() []ui.Option[nutrition.Species] {
		d := s.dict()
		return []ui.Option[nutrition.Species]{
			{Value: nutrition.SpeciesCat, Label: d.Cat, Icon: lucide.Cat, TestID: "species-cat"},
			{Value: nutrition.SpeciesDog, Label: d.Dog, Icon: lucide.Dog, TestID: "species-dog"},
		}
	}

	lifeStageOptions := func() []ui.Option[nutrition.LifeStage] {
		d := s.dict()
		youngLabel := d.StageKitten
		if s.speciesInput.Get() == nutrition.SpeciesDog {
			youngLabel = d.StagePuppy
		}
		return []ui.Option[nutrition.LifeStage]{
			{Value: nutrition.LifeStageKitten, Label: youngLabel},
			{Value: nutrition.LifeStageAdultNeutered, Label: d.StageAdultNeutered},
			{Value: nutrition.LifeStageAdultIntact, Label: d.StageAdultIntact},
			{Value: nutrition.LifeStageSenior, Label: d.StageSenior},
		}
	}

	activityOptions := func() []ui.Option[nutrition.ActivityLevel] {
		d := s.dict()
		return []ui.Option[nutrition.ActivityLevel]{
			{Value: nutrition.ActivityLow, Label: d.ActivityLow},
			{Value: nutrition.ActivityModerate, Label: d.ActivityModerate},
			{Value: nutrition.ActivityHigh, Label: d.ActivityHigh},
		}
	}

	bcsScoreInt := func() *int {
		v := int(math.Round(s.bcsInput.Get()))
		if v < 1 || v > 9 {
			return nil
		}
		return &v
	}

	fieldWrap := func(labelFn func() string, ctrl core.Node) core.Node {
		return field.Root{
			LabelFunc: labelFn,
			View: core.View{
				Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(200), Gap: 6},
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
		Label: "Profile",
		Style: core.Style{Width: core.Pct(100), Gap: 16},
		Children: []core.Node{
			// Live Energy Overview Banner
			cardBox(colors, "profile-energy-card",
				cardTitleRow(colors, lucide.Flame, func() string { return s.dict().DailyEnergySummary }),
				core.View{
					Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 12},
					Children: []core.Node{
						metricTile(colors, "profile-rer-tile",
							func() string { return s.dict().RERLabel },
							func() string {
								pet := s.activePet.Get()
								return fmt.Sprintf("%.0f kcal", nutrition.CalcRER(pet.WeightKg))
							}, false),
						metricTile(colors, "profile-mer-tile",
							func() string { return s.dict().MERLabel },
							func() string {
								pet := s.activePet.Get()
								return fmt.Sprintf("%.0f kcal", nutrition.CalcMER(pet.WeightKg, pet.LifeStage, pet.Activity, pet.Species))
							}, true),
						metricTile(colors, "profile-weight-tile",
							func() string { return s.dict().CurrentWeight },
							func() string {
								pet := s.activePet.Get()
								return nutrition.FormatWeight(pet.WeightKg, s.unit.Get(), 2)
							}, false),
					},
				},
			),

			// Core Profile Form
			cardBox(colors, "profile-form-card",
				cardTitleRow(colors, lucide.User, func() string { return s.dict().TabProfile }),
				core.View{
					Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 14},
					Children: []core.Node{
						fieldWrap(func() string { return s.dict().PetName },
							nsgoui.Input{
								TestID:   "profile-name-input",
								Value:    s.nameInput.Get,
								OnChange: s.nameInput.Set,
							}),
						fieldWrap(func() string { return s.dict().Species },
							nsgoui.Select[nutrition.Species]{
								TestID:      "profile-species-select",
								OptionsFunc: speciesOptions,
								Value:       s.speciesInput.Get,
								OnChange:    s.speciesInput.Set,
								Style:       core.Style{Width: core.Pct(100)},
							}),
					},
				},
				core.View{
					Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 14},
					Children: []core.Node{
						fieldWrap(func() string { return fmt.Sprintf("%s (%s)", s.dict().CurrentWeight, s.unit.Get()) },
							nsgoui.Input{
								TestID:       "profile-weight-input",
								KeyboardType: core.KeyboardDecimal,
								Value:        s.weightInput.Get,
								OnChange:     s.weightInput.Set,
							}),
						fieldWrap(func() string { return fmt.Sprintf("%s (%s)", s.dict().TargetWeight, s.unit.Get()) },
							nsgoui.Input{
								TestID:       "profile-ideal-input",
								KeyboardType: core.KeyboardDecimal,
								Value:        s.idealInput.Get,
								OnChange:     s.idealInput.Set,
							}),
					},
				},
				core.View{
					Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 14},
					Children: []core.Node{
						fieldWrap(func() string { return s.dict().LifeStage },
							nsgoui.Select[nutrition.LifeStage]{
								TestID:      "profile-stage-select",
								OptionsFunc: lifeStageOptions,
								Value:       s.lifeStageInput.Get,
								OnChange: func(v nutrition.LifeStage) {
									s.lifeStageInput.Set(v)
									if v == nutrition.LifeStageAdultNeutered {
										s.neuteredInput.Set(true)
									} else if v == nutrition.LifeStageAdultIntact {
										s.neuteredInput.Set(false)
									}
								},
								Style: core.Style{Width: core.Pct(100)},
							}),
						fieldWrap(func() string { return s.dict().ActivityLevel },
							nsgoui.Select[nutrition.ActivityLevel]{
								TestID:      "profile-activity-select",
								OptionsFunc: activityOptions,
								Value:       s.activityInput.Get,
								OnChange:    s.activityInput.Set,
								Style:       core.Style{Width: core.Pct(100)},
							}),
					},
				},
				core.View{
					Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Padding: core.Edges{Top: 4, Bottom: 4}},
					Children: []core.Node{
						core.Text{
							ContentFunc: func() string { return s.dict().Neutered },
							Style:       core.Style{FontSize: 13, FontWeight: ui.Medium},
							StyleFunc:   ui.Colored(colors.Text),
						},
						nsgoui.Switch{
							TestID:    "profile-neutered-switch",
							LabelFunc: func() string { return s.dict().Neutered },
							Checked:   s.neuteredInput.Get,
							OnChange: func(checked bool) {
								s.neuteredInput.Set(checked)
								st := s.lifeStageInput.GetUntracked()
								if st == nutrition.LifeStageAdultNeutered && !checked {
									s.lifeStageInput.Set(nutrition.LifeStageAdultIntact)
								} else if st == nutrition.LifeStageAdultIntact && checked {
									s.lifeStageInput.Set(nutrition.LifeStageAdultNeutered)
								}
							},
						},
					},
				},
			),

			// BCS Assessment Card (1-9)
			cardBox(colors, "profile-bcs-card",
				core.View{
					Style: core.Style{Direction: core.Row, JustifyContent: core.JustifySpaceBetween, AlignItems: core.AlignCenter},
					Children: []core.Node{
						cardTitleRow(colors, lucide.Heart, func() string { return s.dict().BCSScore }),
						core.View{
							Style: core.Style{Padding: core.Edges{Top: 4, Right: 10, Bottom: 4, Left: 10}, CornerRadius: 999},
							StyleFunc: func() core.Style {
								risk := nutrition.GetBCSRisk(bcsScoreInt())
								switch risk {
								case nutrition.BCSRiskHigh:
									return core.Style{Background: core.RGBA(0xDC2626, 0.14)}
								case nutrition.BCSRiskMild, nutrition.BCSRiskThin:
									return core.Style{Background: amberTintBg}
								default:
									return core.Style{Background: emeraldTintBg}
								}
							},
							Children: []core.Node{
								core.Text{
									TestID: "profile-bcs-badge",
									ContentFunc: func() string {
										return fmt.Sprintf("BCS %d / 9", int(math.Round(s.bcsInput.Get())))
									},
									Style: core.Style{FontSize: 12, FontWeight: ui.Semibold, FontVariant: core.FontTabularNums},
									StyleFunc: func() core.Style {
										risk := nutrition.GetBCSRisk(bcsScoreInt())
										switch risk {
										case nutrition.BCSRiskHigh:
											return core.Style{Color: dangerRed}
										case nutrition.BCSRiskMild, nutrition.BCSRiskThin:
											return core.Style{Color: amberText}
										default:
											return core.Style{Color: emeraldPrimary}
										}
									},
								},
							},
						},
					},
				},
				nsgoui.Slider{
					TestID:    "profile-bcs-slider",
					LabelFunc: func() string { return s.dict().BCSScore },
					Min:       1,
					Max:       9,
					Step:      1,
					Value:     s.bcsInput.Get,
					OnChange:  s.bcsInput.Set,
					ValueText: func(v float64) string { return fmt.Sprintf("BCS %d/9", int(math.Round(v))) },
					Style:     core.Style{Width: core.Pct(100)},
				},
				core.View{
					Style: core.Style{Gap: 3},
					Children: []core.Node{
						core.Text{
							TestID: "profile-bcs-summary",
							ContentFunc: func() string {
								sum, _ := nutrition.GetBCSCopy(bcsScoreInt(), s.locale.Get())
								return sum
							},
							Style:     core.Style{FontSize: 13, FontWeight: ui.Medium},
							StyleFunc: ui.Colored(colors.Text),
						},
						core.Text{
							ContentFunc: func() string {
								_, act := nutrition.GetBCSCopy(bcsScoreInt(), s.locale.Get())
								return act
							},
							Style:     core.Style{FontSize: 12},
							StyleFunc: ui.Colored(colors.Muted),
						},
					},
				},
			),

			// Actions row: Save Profile + Destructive Delete Pet (wrapped in agent.Confirm)
			core.View{
				Style: core.Style{Direction: core.Row, Wrap: core.Wrap, JustifyContent: core.JustifySpaceBetween, AlignItems: core.AlignCenter, Gap: 12},
				Children: []core.Node{
					nsgoui.Button{
						TestID:    "save-profile-btn",
						Variant:   ui.ButtonPrimary,
						Icon:      lucide.Check,
						TextFunc:  func() string { return s.dict().SaveProfile },
						LabelFunc: func() string { return s.dict().SaveProfile },
						OnPress:   s.saveProfile,
					},
					agent.Confirm{
						Message: "Permanently deletes this pet and all its foods, feeding logs, and weight logs.",
						Children: []core.Node{
							alertdialog.Root{
								Label:      "Delete Pet",
								Controller: s.deletePetConfirm,
								Children: []core.Node{
									alertdialog.Trigger{
										View: core.View{
											TestID:    "delete-pet-trigger",
											LabelFunc: func() string { return s.dict().DeletePet },
											Style: core.Style{
												Direction:    core.Row,
												AlignItems:   core.AlignCenter,
												Gap:          6,
												Padding:      core.Edges{Top: 8, Right: 14, Bottom: 8, Left: 14},
												CornerRadius: 8,
												Background:   core.RGBA(0xDC2626, 0.12),
											},
											Children: []core.Node{
												ui.Icon(lucide.Trash, 14, ui.Fixed(dangerRed)),
												core.Text{
													ContentFunc: func() string { return s.dict().DeletePet },
													Style:       core.Style{FontSize: 13, FontWeight: ui.Medium, Color: dangerRed},
												},
											},
										},
									},
									alertdialog.Backdrop{
										View: core.View{Style: core.Style{Background: core.RGBA(0x000000, 0.45)}},
									},
									alertdialog.Content{
										View: core.View{
											TestID: "delete-pet-dialog",
											Style: core.Style{
												Width:        core.Pt(360),
												Padding:      core.All(20),
												CornerRadius: 14,
												BorderWidth:  1,
												Gap:          14,
											},
											StyleFunc: func() core.Style {
												return core.Style{Background: colors.Raised(), BorderColor: colors.Border()}
											},
											Children: []core.Node{
												alertdialog.Title{
													View: core.View{
														Children: []core.Node{
															core.Text{
																ContentFunc: func() string { return s.dict().DeletePet },
																Style:       core.Style{FontSize: 16, FontWeight: ui.Bold},
																StyleFunc:   ui.Colored(colors.Text),
															},
														},
													},
												},
												alertdialog.Description{
													View: core.View{
														Children: []core.Node{
															core.Text{
																ContentFunc: func() string { return s.dict().DeletePetConfirm },
																Style:       core.Style{FontSize: 13},
																StyleFunc:   ui.Colored(colors.Muted),
															},
														},
													},
												},
												core.View{
													Style: core.Style{Direction: core.Row, JustifyContent: core.JustifyEnd, Gap: 10},
													Children: []core.Node{
														alertdialog.Cancel{
															View: core.View{
																TestID: "delete-pet-cancel",
																Style:  core.Style{Padding: core.Edges{Top: 8, Right: 14, Bottom: 8, Left: 14}, CornerRadius: 8, BorderWidth: 1},
																StyleFunc: func() core.Style {
																	return core.Style{BorderColor: colors.Border()}
																},
																Children: []core.Node{
																	core.Text{
																		ContentFunc: func() string { return s.dict().Cancel },
																		Style:       core.Style{FontSize: 13, FontWeight: ui.Medium},
																		StyleFunc:   ui.Colored(colors.Text),
																	},
																},
															},
														},
														alertdialog.Action{
															View: core.View{
																TestID:  "delete-pet-confirm",
																OnPress: func(core.PressEvent) { s.deleteActivePet() },
																Style:   core.Style{Padding: core.Edges{Top: 8, Right: 14, Bottom: 8, Left: 14}, CornerRadius: 8, Background: dangerRed},
																Children: []core.Node{
																	core.Text{
																		ContentFunc: func() string { return s.dict().ConfirmDelete },
																		Style:       core.Style{FontSize: 13, FontWeight: ui.Semibold, Color: core.RGB(0xFFFFFF)},
																	},
																},
															},
														},
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}
