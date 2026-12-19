package main

import (
	"fmt"
	"math"

	"github.com/nsgo-dev/nsgo/base/plot"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/nsgo-ui/pkg/agent"
	"github.com/nsgo-dev/nsgo-ui/pkg/alertdialog"
	"github.com/nsgo-dev/nsgo-ui/pkg/field"
	"github.com/nsgo-dev/nsgo-ui/pkg/nsgoui"

	"github.com/EvilIrving/pet-calorie/internal/nutrition"
)

func weightTab(cx *core.Scope, s *appState, colors ui.Colors) core.Node {
	series := func() nutrition.WeightChartSeries {
		return nutrition.BuildWeightChartSeries(s.activePet.Get(), s.weightLogs.Get(), s.unit.Get())
	}

	summary := func() *nutrition.WeightSummary {
		return nutrition.SummarizeWeightLogs(s.weightLogs.Get())
	}

	return agent.Section{
		Label: "Weight Log",
		Style: core.Style{Width: core.Pct(100), Gap: 16},
		Children: []core.Node{
			// Weight Trend Card with base/plot smooth curve
			cardBox(colors, "weight-chart-card",
				core.View{
					Style: core.Style{Direction: core.Row, Wrap: core.Wrap, JustifyContent: core.JustifySpaceBetween, AlignItems: core.AlignCenter, Gap: 10},
					Children: []core.Node{
						cardTitleRow(colors, lucide.TrendingDown, func() string { return s.dict().WeightTrendTitle }),
						core.View{
							Style: core.Style{Direction: core.Row, Gap: 14, AlignItems: core.AlignCenter},
							Children: []core.Node{
								core.Text{
									TestID: "weight-latest-text",
									ContentFunc: func() string {
										sum := summary()
										if sum == nil {
											return nutrition.FormatWeight(s.activePet.Get().WeightKg, s.unit.Get(), 2)
										}
										return nutrition.FormatWeight(sum.CurrentKg, s.unit.Get(), 2)
									},
									Style:     core.Style{FontSize: 20, FontWeight: ui.Bold, FontVariant: core.FontTabularNums},
									StyleFunc: ui.Colored(colors.Text),
								},
								core.Text{
									TestID: "weight-delta-text",
									ContentFunc: func() string {
										sum := summary()
										if sum == nil || sum.DeltaKg == nil {
											return ""
										}
										u := s.unit.Get()
										d := nutrition.ToDisplayWeight(*sum.DeltaKg, u)
										if math.Abs(d) < 0.005 {
											return "±0.0 " + string(u)
										}
										return fmt.Sprintf("%+.2f %s", d, u)
									},
									Style: core.Style{FontSize: 13, FontWeight: ui.Semibold, FontVariant: core.FontTabularNums, Color: emeraldPrimary},
								},
							},
						},
					},
				},
				// Legend strip
				core.View{
					Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 14},
					Children: []core.Node{
						legendChip(emeraldPrimary, func() string { return s.dict().ActualWeightLine }, colors),
						legendChip(tealSecondary, func() string { return s.dict().TargetRangeLine }, colors),
						legendChip(amberText, func() string { return s.dict().IdealWeightLine }, colors),
					},
				},
				core.Show{
					When: func() bool { return len(s.weightLogs.Get()) == 0 },
					Then: func(cx *core.Scope) core.Node {
						return core.View{
							Style: core.Style{
								Height:         core.Pt(160),
								AlignItems:     core.AlignCenter,
								JustifyContent: core.JustifyCenter,
								CornerRadius:   10,
							},
							StyleFunc: func() core.Style { return core.Style{Background: colors.Inset()} },
							Children: []core.Node{
								core.Text{
									ContentFunc: func() string { return s.dict().WeightTrendEmpty },
									Style:       core.Style{FontSize: 13},
									StyleFunc:   ui.Colored(colors.Muted),
								},
							},
						}
					},
					Else: func(cx *core.Scope) core.Node {
						return weightPlotView(cx, s, series, colors)
					},
				},
			),

			// Log / Edit Weigh-in Form
			cardBox(colors, "weight-form-card",
				cardTitleRow(colors, lucide.Calendar, func() string { return s.dict().LogWeightTitle }),
				core.View{
					Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignEnd, Gap: 12},
					Children: []core.Node{
						field.Root{
							LabelFunc: func() string { return s.dict().DateLabel },
							View: core.View{
								Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(160), Gap: 5},
								Children: []core.Node{
									field.Label{View: core.View{Style: core.Style{FontSize: 12}, StyleFunc: ui.Colored(colors.Muted)}},
									nsgoui.Input{
										TestID:   "weight-date-input",
										Value:    s.logDateInput.Get,
										OnChange: s.logDateInput.Set,
									},
								},
							},
						},
						field.Root{
							LabelFunc: func() string { return fmt.Sprintf("%s (%s)", s.dict().WeightLabel, s.unit.Get()) },
							View: core.View{
								Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(140), Gap: 5},
								Children: []core.Node{
									field.Label{View: core.View{Style: core.Style{FontSize: 12}, StyleFunc: ui.Colored(colors.Muted)}},
									nsgoui.Input{
										TestID:       "weight-value-input",
										KeyboardType: core.KeyboardDecimal,
										Value:        s.logWeightInput.Get,
										OnChange:     s.logWeightInput.Set,
									},
								},
							},
						},
						nsgoui.Button{
							TestID:    "save-weight-log-btn",
							Variant:   ui.ButtonPrimary,
							Icon:      lucide.Plus,
							TextFunc:  func() string { return s.dict().SaveWeightLog },
							LabelFunc: func() string { return s.dict().SaveWeightLog },
							OnPress:   s.saveWeightLog,
						},
					},
				},
			),

			// Weight Log History + Destructive Delete Confirmation (agent.Confirm)
			cardBox(colors, "weight-history-card",
				core.View{
					Style: core.Style{Direction: core.Row, JustifyContent: core.JustifySpaceBetween, AlignItems: core.AlignCenter},
					Children: []core.Node{
						cardTitleRow(colors, lucide.Scale, func() string {
							return fmt.Sprintf("%s (%d)", s.dict().WeightHistoryTitle, len(s.weightLogs.Get()))
						}),
					},
				},
				core.View{
					Style: core.Style{Gap: 8},
					Children: []core.Node{
						core.Each(s.weightLogs.Get, func(l nutrition.WeightLog) int { return l.ID },
							func(cx *core.Scope, item func() nutrition.WeightLog, _ func() int) core.Node {
								return core.View{
									Style: core.Style{
										Direction:      core.Row,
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
											Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12},
											Children: []core.Node{
												core.Text{
													ContentFunc: func() string { return item().Date },
													Style:       core.Style{FontSize: 13, FontFamily: ui.Mono},
													StyleFunc:   ui.Colored(colors.Muted),
												},
												core.Text{
													ContentFunc: func() string {
														return nutrition.FormatWeight(item().WeightKg, s.unit.Get(), 2)
													},
													Style:     core.Style{FontSize: 14, FontWeight: ui.Semibold, FontVariant: core.FontTabularNums},
													StyleFunc: ui.Colored(colors.Text),
												},
											},
										},
										core.View{
											Style: core.Style{Direction: core.Row, Gap: 6},
											Children: []core.Node{
												nsgoui.Button{
													Variant: ui.ButtonSecondary,
													Size:    ui.SizeSmall,
													Icon:    lucide.Pencil,
													TextFunc: func() string { return s.dict().Edit },
													LabelFunc: func() string {
														return fmt.Sprintf("%s %s", s.dict().Edit, item().Date)
													},
													OnPress: func() { s.beginEditWeightLog(item()) },
												},
												nsgoui.Button{
													Variant: ui.ButtonDanger,
													Size:    ui.SizeSmall,
													Icon:    lucide.Trash,
													LabelFunc: func() string {
														return fmt.Sprintf("%s %s", s.dict().Delete, item().Date)
													},
													OnPress: func() {
														l := item()
														s.pendingDeleteLogID.Set(l.ID)
														_ = s.deleteLogConfirm.Open(l.Date, nil)
													},
												},
											},
										},
									},
								}
							}),
					},
				},
				// Shared AlertDialog for Weight Log Deletion wrapped in agent.Confirm
				agent.Confirm{
					Message: "Permanently deletes the selected weight log entry.",
					Children: []core.Node{
						alertdialog.Root{
							Label:      "Delete Weight Log",
							Controller: s.deleteLogConfirm,
							Children: []core.Node{
								alertdialog.Backdrop{
									View: core.View{Style: core.Style{Background: core.RGBA(0x000000, 0.45)}},
								},
								alertdialog.Content{
									View: core.View{
										TestID: "delete-log-dialog",
										Style: core.Style{
											Width:        core.Pt(340),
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
															ContentFunc: func() string { return s.dict().Delete },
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
															ContentFunc: func() string { return s.dict().DeleteLogConfirm },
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
															TestID: "delete-log-cancel",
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
															TestID: "delete-log-confirm",
															OnPress: func(core.PressEvent) {
																s.deleteWeightLog(s.pendingDeleteLogID.GetUntracked())
															},
															Style: core.Style{Padding: core.Edges{Top: 8, Right: 14, Bottom: 8, Left: 14}, CornerRadius: 8, Background: dangerRed},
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
			),
		},
	}
}

func legendChip(c core.Color, label func() string, colors ui.Colors) core.Node {
	return core.View{
		Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
		Children: []core.Node{
			core.View{Style: core.Style{Width: core.Pt(10), Height: core.Pt(10), CornerRadius: 5, Background: c}},
			core.Text{
				ContentFunc: label,
				Style:       core.Style{FontSize: 11},
				StyleFunc:   ui.Colored(colors.Muted),
			},
		},
	}
}

func weightPlotView(cx *core.Scope, s *appState, series func() nutrition.WeightChartSeries, colors ui.Colors) core.Node {
	return core.View{
		Style: core.Style{Width: core.Pct(100), Padding: core.Edges{Top: 8, Right: 12, Bottom: 4, Left: 4}},
		Children: []core.Node{
			plot.Plot{
				TestID: "weight-trend-plot",
				Label:  "Weight Trend Chart",
				Count:  func() int { return len(series().ActualValues) },
				Y:      func() []float64 { return series().ActualValues },
				YScale: func() plot.Scale {
					sr := series()
					return plot.LinearScale(sr.MinY, sr.MaxY)
				},
				CrossLineStyleFunc: func() core.Style {
					return core.Style{Width: core.Pt(1), Background: colors.Border()}
				},
				DotStyle: core.Style{
					Width:        core.Pt(10),
					Height:       core.Pt(10),
					CornerRadius: 5,
					Background:   emeraldPrimary,
					BorderWidth:  2,
					BorderColor:  core.RGB(0xFFFFFF),
				},
				TooltipPlacement: plot.TooltipTop,
				TooltipOffset:    10,
				Tooltip: core.View{
					Style: core.Style{
						Padding:      core.Edges{Top: 6, Right: 10, Bottom: 6, Left: 10},
						CornerRadius: 8,
						BorderWidth:  1,
						Gap:          2,
					},
					StyleFunc: func() core.Style {
						return core.Style{Background: colors.Raised(), BorderColor: colors.Border()}
					},
					Children: []core.Node{
						core.Text{
							ContentFunc: func() string {
								sr := series()
								idx := s.lastChartHover.Get()
								if idx < 0 || idx >= len(sr.Dates) {
									return ""
								}
								return sr.Dates[idx]
							},
							Style:     core.Style{FontSize: 10, FontFamily: ui.Mono},
							StyleFunc: ui.Colored(colors.Muted),
						},
						core.Text{
							ContentFunc: func() string {
								sr := series()
								idx := s.lastChartHover.Get()
								if idx < 0 || idx >= len(sr.ActualValues) {
									return ""
								}
								return fmt.Sprintf("%.2f %s", sr.ActualValues[idx], s.unit.Get())
							},
							Style: core.Style{FontSize: 13, FontWeight: ui.Bold, FontVariant: core.FontTabularNums, Color: emeraldPrimary},
						},
					},
				},
				OnHoverChange: func(i int) {
					s.hoverChartIndex.Set(i)
					if i >= 0 {
						s.lastChartHover.Set(i)
					}
				},
				Style: core.Style{
					Width:  core.Pct(100),
					Height: core.Pt(210),
					Margin: core.Edges{Left: 42, Right: 10, Bottom: 24, Top: 6},
				},
				Children: []core.Node{
					plot.Grid{
						Ticks: 4,
						StyleFunc: func() core.Style {
							return core.Style{Stroke: core.PaintColor(colors.Border()), StrokeWidth: 1}
						},
					},
					plot.Area{
						Y1:    func() []float64 { return series().ActualValues },
						Curve: plot.CurveNatural,
						Style: core.Style{
							Fill: core.PaintColor(core.RGBA(0x10B981, 0.14)),
						},
					},
					plot.Line{
						TestID: "weight-target-upper-line",
						Y:      func() []float64 { return series().TargetMax },
						Curve:  plot.CurveNatural,
						Style: core.Style{
							Stroke:      core.PaintColor(tealSecondary),
							StrokeWidth: 1.5,
							StrokeDash:  []core.Points{4, 4},
						},
					},
					plot.Line{
						TestID: "weight-ideal-line",
						Y:      func() []float64 { return series().IdealLine },
						Curve:  plot.CurveLinear,
						Style: core.Style{
							Stroke:      core.PaintColor(amberText),
							StrokeWidth: 1.5,
							StrokeDash:  []core.Points{6, 4},
						},
					},
					plot.Line{
						TestID: "weight-actual-line",
						Y:      func() []float64 { return series().ActualValues },
						Curve:  plot.CurveNatural,
						Dot:    true,
						DotStyle: core.Style{
							Width:        core.Pt(8),
							Height:       core.Pt(8),
							CornerRadius: 4,
							Background:   emeraldPrimary,
							BorderWidth:  2,
							BorderColor:  core.RGB(0xFFFFFF),
						},
						Style: core.Style{
							Stroke:      core.PaintColor(emeraldPrimary),
							StrokeWidth: 2.5,
						},
					},
					plot.Axis{
						Placement: plot.AxisLeft,
						Ticks:     4,
						Format: func(v float64, _ int) string {
							return fmt.Sprintf("%.1f", v)
						},
						LabelStyle: core.Style{
							FontSize:    10,
							FontFamily:  ui.Mono,
							Padding:     core.Edges{Right: 6},
						},
						LabelStyleFunc: ui.Colored(colors.Muted),
					},
					plot.Axis{
						Placement: plot.AxisBottom,
						Ticks:     5,
						Format: func(v float64, _ int) string {
							sr := series()
							idx := int(math.Round(v))
							if idx >= 0 && idx < len(sr.Labels) {
								return sr.Labels[idx]
							}
							return ""
						},
						LabelStyle: core.Style{
							FontSize:   10,
							FontFamily: ui.Mono,
							Padding:    core.Edges{Top: 6},
						},
						LabelStyleFunc: ui.Colored(colors.Muted),
					},
				},
			},
		},
	}
}
