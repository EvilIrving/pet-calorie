package main

import (
	"fmt"
	"log"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/nsgo-ui/pkg/agent"
	"github.com/nsgo-dev/nsgo-ui/pkg/nsgoui"
	"github.com/nsgo-dev/nsgo-ui/pkg/primitive"
	"github.com/nsgo-dev/nsgo-ui/pkg/tabs"
	"github.com/nsgo-dev/nsgo-ui/pkg/toast"

	"github.com/EvilIrving/pet-calorie/internal/nutrition"
	"github.com/EvilIrving/pet-calorie/internal/store"
)

// Semantic emerald/teal accents shared across light and dark appearances.
var (
	emeraldPrimary = core.RGB(0x059669)
	emeraldBright  = core.RGB(0x10B981)
	tealSecondary  = core.RGB(0x0D9488)
	emeraldTintBg  = core.RGBA(0x10B981, 0.12)
	amberTintBg    = core.RGBA(0xF59E0B, 0.14)
	amberText      = core.RGB(0xD97706)
	dangerRed      = core.RGB(0xDC2626)
)

// App is the production root view backed by ~/.pet-calorie/data.json.
func App(cx *core.Scope) core.Node {
	st, err := store.Open(store.DefaultPath())
	if err != nil {
		log.Printf("pet-calorie: fallback to in-memory store: %v", err)
		st, _ = store.Open("")
	}
	return AppWithStore(st)(cx)
}

// AppWithStore builds the root component with an injected Store (used by tests and CLI previews).
func AppWithStore(st *store.Store) func(*core.Scope) core.Node {
	return func(cx *core.Scope) core.Node {
		bridge := agent.New(cx, agent.Options{})
		if err := bridge.RegisterMCP(cx); err != nil {
			// Ignore MCP registration errors on unsupported targets (e.g., web).
			_ = err
		}

		// Configure emerald-accented theme based on DefaultTheme.
		baseTheme := core.DefaultTheme().Clone()
		baseTheme.Light.Accent = emeraldPrimary
		baseTheme.Dark.Accent = emeraldBright
		cx.SetTheme(baseTheme)

		s := newAppState(cx, st)
		colors := ui.ColorsOf(cx)

		return core.View{
			TestID: "app-root",
			Style: core.Style{
				FlexGrow: 1,
				Width:    core.Pct(100),
				Height:   core.Pct(100),
			},
			StyleFunc: func() core.Style {
				return core.Style{Background: colors.Background()}
			},
			Children: []core.Node{
				headerBar(cx, s, colors),
				core.Scroll{
					TestID: "main-scroll",
					Style: core.Style{
						FlexGrow: 1,
						Width:    core.Pct(100),
					},
					Children: []core.Node{
						core.View{
							Style: core.Style{
								Width:      core.Pct(100),
								MaxWidth:   core.Pt(960),
								AlignSelf:  core.AlignCenter,
								Padding:    core.Edges{Top: 16, Right: 20, Bottom: 32, Left: 20},
								Gap:        16,
							},
							Children: []core.Node{
								mainTabs(cx, s, colors),
								disclaimerFooter(cx, s, colors),
							},
						},
					},
				},
				appToaster(cx, s, colors),
			},
		}
	}
}

func headerBar(cx *core.Scope, s *appState, colors ui.Colors) core.Node {
	petOptions := func() []ui.Option[int] {
		pets := s.pets.Get()
		unit := s.unit.Get()
		opts := make([]ui.Option[int], len(pets))
		for i, p := range pets {
			icon := lucide.Cat
			if p.Species == nutrition.SpeciesDog {
				icon = lucide.Dog
			}
			opts[i] = ui.Option[int]{
				Value:  p.ID,
				Label:  fmt.Sprintf("%s · %s", p.Name, nutrition.FormatWeight(p.WeightKg, unit, 1)),
				Icon:   icon,
				TestID: fmt.Sprintf("pet-opt-%d", p.ID),
			}
		}
		return opts
	}

	return core.View{
		TestID: "header-bar",
		Style: core.Style{
			Width:           core.Pct(100),
			Direction:       core.Row,
			Wrap:            core.Wrap,
			AlignItems:      core.AlignCenter,
			JustifyContent:  core.JustifySpaceBetween,
			Padding:         core.Edges{Top: 12, Right: 20, Bottom: 12, Left: 20},
			Gap:             12,
			Borders:         core.Edges{Bottom: 1},
		},
		StyleFunc: func() core.Style {
			return core.Style{
				Background:  colors.Surface(),
				BorderColor: colors.Border(),
			}
		},
		Children: []core.Node{
			// Brand + icon
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10},
				Children: []core.Node{
					core.View{
						Style: core.Style{
							Width:          core.Pt(34),
							Height:         core.Pt(34),
							CornerRadius:   10,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyCenter,
							Background:     emeraldPrimary,
						},
						Children: []core.Node{
							ui.Icon(lucide.PawPrint, 18, ui.Fixed(core.RGB(0xFFFFFF))),
						},
					},
					core.View{
						Style: core.Style{Gap: 1},
						Children: []core.Node{
							core.Text{
								TestID:      "app-title",
								ContentFunc: func() string { return s.dict().AppTitle },
								Style:       core.Style{FontSize: 16, FontWeight: ui.Bold},
								StyleFunc:   ui.Colored(colors.Text),
							},
							core.Text{
								ContentFunc: func() string { return s.dict().AppSubtitle },
								Style:       core.Style{FontSize: 11},
								StyleFunc:   ui.Colored(colors.Muted),
							},
						},
					},
				},
			},
			// Controls cluster: Pet selector, Add Pet, Unit toggle, Lang toggle, Theme toggle
			agent.Section{
				Label: "Toolbar",
				Style: core.Style{
					Direction:  core.Row,
					Wrap:       core.Wrap,
					AlignItems: core.AlignCenter,
					Gap:        8,
				},
				Children: []core.Node{
					nsgoui.Select[int]{
						TestID:      "pet-selector",
						LabelFunc:   func() string { return s.dict().PetSelectorLabel },
						OptionsFunc: petOptions,
						Value:       func() int { return s.activePet.Get().ID },
						OnChange:    s.switchPet,
						Style:       core.Style{Width: core.Pt(190)},
					},
					nsgoui.Button{
						TestID:    "add-pet-btn",
						Variant:   ui.ButtonSecondary,
						Size:      ui.SizeSmall,
						Icon:      lucide.Plus,
						TextFunc:  func() string { return s.dict().AddPet },
						LabelFunc: func() string { return s.dict().AddPet },
						OnPress:   s.addPet,
					},
					nsgoui.Button{
						TestID:  "unit-toggle",
						Variant: ui.ButtonOutline,
						Size:    ui.SizeSmall,
						Icon:    lucide.Scale,
						TextFunc: func() string {
							return string(s.unit.Get())
						},
						LabelFunc: func() string { return s.dict().UnitToggle },
						OnPress:   s.toggleUnit,
					},
					nsgoui.Button{
						TestID:  "lang-toggle",
						Variant: ui.ButtonOutline,
						Size:    ui.SizeSmall,
						Icon:    lucide.Languages,
						TextFunc: func() string {
							if s.locale.Get() == "zh" {
								return "中文"
							}
							return "EN"
						},
						LabelFunc: func() string { return s.dict().LangToggle },
						OnPress:   s.toggleLocale,
					},
					nsgoui.Button{
						TestID:  "theme-toggle",
						Variant: ui.ButtonOutline,
						Size:    ui.SizeSmall,
						Icon: func() *core.SVG {
							if s.dark.Get() {
								return lucide.Sun()
							}
							return lucide.Moon()
						},
						TextFunc: func() string {
							if s.dark.Get() {
								return s.dict().Dark
							}
							return s.dict().Light
						},
						LabelFunc: func() string { return s.dict().ThemeToggle },
						OnPress:   s.toggleTheme,
					},
				},
			},
		},
	}
}

func mainTabs(cx *core.Scope, s *appState, colors ui.Colors) core.Node {
	tabBtn := func(val, testID string, icon func() *core.SVG, title func() string) core.Node {
		return tabs.Tab{
			Value: val,
			View: core.View{
				TestID:    testID,
				LabelFunc: title,
				Style: core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Gap:            6,
					Padding:        core.Edges{Top: 8, Right: 14, Bottom: 8, Left: 14},
					CornerRadius:   8,
					FlexGrow:       1,
				},
				StyleFunc: func() core.Style {
					if s.activeTab.Get() == val {
						return core.Style{
							Background: emeraldPrimary,
						}
					}
					return core.Style{
						Background: core.Transparent,
					}
				},
				Children: []core.Node{
					ui.Icon(icon, 15, func() core.Color {
						if s.activeTab.Get() == val {
							return core.RGB(0xFFFFFF)
						}
						return colors.Muted()
					}),
					core.Text{
						ContentFunc: title,
						Style:       core.Style{FontSize: 13, FontWeight: ui.Medium},
						StyleFunc: func() core.Style {
							if s.activeTab.Get() == val {
								return core.Style{Color: core.RGB(0xFFFFFF)}
							}
							return core.Style{Color: colors.Text()}
						},
					},
				},
			},
		}
	}

	return tabs.Root{
		Value:         s.activeTab.Get,
		OnValueChange: func(v string, _ *primitive.Details) { s.activeTab.Set(v) },
		View: core.View{
			TestID: "main-tabs",
			Label:  "Workspace",
			Style:  core.Style{Width: core.Pct(100), Gap: 16},
			Children: []core.Node{
				tabs.List{
					View: core.View{
						TestID: "main-tabs-list",
						Label:  "Navigation",
						Style: core.Style{
							Direction:    core.Row,
							Wrap:         core.Wrap,
							Gap:          6,
							Padding:      core.All(4),
							CornerRadius: 12,
							BorderWidth:  1,
						},
						StyleFunc: func() core.Style {
							return core.Style{
								Background:  colors.Surface(),
								BorderColor: colors.Border(),
							}
						},
						Children: []core.Node{
							tabBtn("profile", "tab-profile", lucide.User, func() string { return s.dict().TabProfile }),
							tabBtn("calculator", "tab-calculator", lucide.Calculator, func() string { return s.dict().TabCalculator }),
							tabBtn("diet", "tab-diet", lucide.Target, func() string { return s.dict().TabDietPlan }),
							tabBtn("weight", "tab-weight", lucide.TrendingDown, func() string { return s.dict().TabWeightLog }),
						},
					},
				},
				tabs.Panel{
					Value: "profile",
					View: core.View{
						TestID:   "panel-profile",
						Style:    core.Style{Width: core.Pct(100), Gap: 16},
						Children: []core.Node{profileTab(cx, s, colors)},
					},
				},
				tabs.Panel{
					Value: "calculator",
					View: core.View{
						TestID:   "panel-calculator",
						Style:    core.Style{Width: core.Pct(100), Gap: 16},
						Children: []core.Node{calculatorTab(cx, s, colors)},
					},
				},
				tabs.Panel{
					Value: "diet",
					View: core.View{
						TestID:   "panel-diet",
						Style:    core.Style{Width: core.Pct(100), Gap: 16},
						Children: []core.Node{dietTab(cx, s, colors)},
					},
				},
				tabs.Panel{
					Value: "weight",
					View: core.View{
						TestID:   "panel-weight",
						Style:    core.Style{Width: core.Pct(100), Gap: 16},
						Children: []core.Node{weightTab(cx, s, colors)},
					},
				},
			},
		},
	}
}

func cardBox(colors ui.Colors, testID string, children ...core.Node) core.Node {
	return core.View{
		TestID: testID,
		Style: core.Style{
			Width:        core.Pct(100),
			Padding:      core.All(18),
			CornerRadius: 14,
			BorderWidth:  1,
			Gap:          14,
		},
		StyleFunc: func() core.Style {
			return core.Style{
				Background:  colors.Surface(),
				BorderColor: colors.Border(),
			}
		},
		Children: children,
	}
}

func cardTitleRow(colors ui.Colors, icon func() *core.SVG, title func() string) core.Node {
	return core.View{
		Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
		Children: []core.Node{
			ui.Icon(icon, 16, ui.Fixed(emeraldPrimary)),
			core.Text{
				ContentFunc: title,
				Style:       core.Style{FontSize: 15, FontWeight: ui.Semibold},
				StyleFunc:   ui.Colored(colors.Text),
			},
		},
	}
}

func metricTile(colors ui.Colors, testID string, labelFn func() string, valueFn func() string, accent bool) core.Node {
	return core.View{
		TestID: testID,
		Style: core.Style{
			FlexGrow:     1,
			MinWidth:     core.Pt(150),
			Padding:      core.All(12),
			CornerRadius: 10,
			BorderWidth:  1,
			Gap:          4,
		},
		StyleFunc: func() core.Style {
			if accent {
				return core.Style{
					Background:  emeraldTintBg,
					BorderColor: emeraldPrimary,
				}
			}
			return core.Style{
				Background:  colors.Inset(),
				BorderColor: colors.Border(),
			}
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: labelFn,
				Style:       core.Style{FontSize: 11, FontWeight: ui.Medium},
				StyleFunc:   ui.Colored(colors.Muted),
			},
			core.Text{
				ContentFunc: valueFn,
				Style:       core.Style{FontSize: 20, FontWeight: ui.Bold, FontVariant: core.FontTabularNums},
				StyleFunc: func() core.Style {
					if accent {
						return core.Style{Color: emeraldPrimary}
					}
					return core.Style{Color: colors.Text()}
				},
			},
		},
	}
}

func disclaimerFooter(cx *core.Scope, s *appState, colors ui.Colors) core.Node {
	return core.View{
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			Gap:        8,
			Padding:    core.Edges{Top: 8, Right: 4, Bottom: 8, Left: 4},
		},
		Children: []core.Node{
			ui.Icon(lucide.Info, 14, colors.Muted),
			core.Text{
				ContentFunc: func() string { return s.dict().VetDisclaimer },
				Style:       core.Style{FontSize: 11, FlexShrink: core.Shrink(1)},
				StyleFunc:   ui.Colored(colors.Muted),
			},
		},
	}
}

func appToaster(cx *core.Scope, s *appState, colors ui.Colors) core.Node {
	return toast.Toaster{
		Manager: s.toasts,
		Label:   "Notifications",
		Toast: func(cx *core.Scope, msg func() toast.Message) core.Node {
			return toast.Toast{
				View: core.View{
					Style: core.Style{
						MinWidth:     core.Pt(260),
						MaxWidth:     core.Pt(380),
						Padding:      core.All(12),
						CornerRadius: 10,
						BorderWidth:  1,
						Gap:          4,
					},
					StyleFunc: func() core.Style {
						bc := colors.Border()
						switch msg().Type {
						case toast.TypeSuccess:
							bc = emeraldPrimary
						case toast.TypeError:
							bc = dangerRed
						case toast.TypeWarning:
							bc = amberText
						}
						return core.Style{
							Background:  colors.Raised(),
							BorderColor: bc,
						}
					},
					Children: []core.Node{
						core.View{
							Style: core.Style{Direction: core.Row, JustifyContent: core.JustifySpaceBetween, AlignItems: core.AlignCenter, Gap: 8},
							Children: []core.Node{
								toast.Title{
									View: core.View{
										Children: []core.Node{
											core.Text{
												ContentFunc: func() string { return msg().Title },
												Style:       core.Style{FontSize: 13, FontWeight: ui.Semibold},
												StyleFunc:   ui.Colored(colors.Text),
											},
										},
									},
								},
								toast.Close{
									View: core.View{
										Style: core.Style{Padding: core.All(4), CornerRadius: 6},
										Children: []core.Node{
											ui.Icon(lucide.X, 14, colors.Muted),
										},
									},
								},
							},
						},
						core.Show{
							When: func() bool { return msg().Description != "" },
							Then: func(cx *core.Scope) core.Node {
								return toast.Description{
									View: core.View{
										Children: []core.Node{
											core.Text{
												ContentFunc: func() string { return msg().Description },
												Style:       core.Style{FontSize: 12},
												StyleFunc:   ui.Colored(colors.Muted),
											},
										},
									},
								}
							},
						},
					},
				},
			}
		},
	}
}
