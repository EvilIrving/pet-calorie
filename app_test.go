package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo-ui/pkg/agent"
	"github.com/nsgo-dev/nsgo-ui/pkg/contract"

	"github.com/EvilIrving/pet-calorie/internal/store"
)

func TestAppContractAndAgentFlows(t *testing.T) {
	dataPath := filepath.Join(t.TempDir(), "data.json")
	st, err := store.Open(dataPath)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}

	var bridge *agent.Bridge
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		bridge = agent.New(cx, agent.Options{})
		return AppWithStore(st)(cx)
	}, contract.Desktop, nsgotest.Size(1100, 820))

	// 1. WAI-ARIA Tabs pattern check
	contract.CheckPattern(t, app, contract.PatternTabs, contract.PatternOptions{
		Items: []string{"id:tab-profile", "id:tab-calculator", "id:tab-diet", "id:tab-weight"},
	})
	// Return to Profile tab before agent readiness check
	app.Press("id:tab-profile")

	// 2. Agent-readiness contract check (labels, components, confirm gate, cross-tab reveal)
	contract.CheckAgentReady(t, app, bridge, contract.AgentReadyOptions{
		RequiredLabels: []string{
			"Toolbar > Active Pet",
			"Toolbar > New Pet",
			"Toolbar > Unit",
			"Toolbar > Language",
			"Toolbar > Theme",
			"Workspace",
			"Profile > Pet Name",
			"Profile > Species",
			"Profile > Neutered / Spayed",
			"Profile > BCS Body Condition Score (1–9)",
			"Profile > Save Profile",
		},
		ConfirmSteps: []agent.Step{
			{Ref: "Profile > Delete Pet", Action: "open"},
			{Ref: "Weight Log > Delete Weight Log", Action: "open"},
		},
		Components: []contract.ComponentCheck{
			{
				Ref:     "Workspace",
				Kind:    "tabs",
				Actions: []string{"setValue"},
				Items:   []string{"profile", "calculator", "diet", "weight"},
			},
			{
				Ref:     "Profile > Neutered / Spayed",
				Kind:    "switch",
				Actions: []string{"setChecked", "toggle"},
			},
			{
				Ref:     "Profile > BCS Body Condition Score (1–9)",
				Kind:    "slider",
				Actions: []string{"setValue", "increment", "decrement"},
			},
		},
		Reveals: []contract.RevealCheck{
			{
				Step:  agent.Step{Ref: "Calculator > Protein %", Action: "setValue", Args: []any{"30"}},
				Shown: []string{"id:panel-calculator"},
			},
		},
	})

	// 3. End-to-end Calculator AAFCO macro calculation via agent bridge
	var res agent.ActResult
	app.Post(func() {
		res = bridge.Act(context.Background(), []agent.Step{
			{Ref: "Calculator > Protein %", Action: "setValue", Args: []any{"30"}},
			{Ref: "Calculator > Fat %", Action: "setValue", Args: []any{"15"}},
			{Ref: "Calculator > Ash %", Action: "setValue", Args: []any{"8"}},
			{Ref: "Calculator > Fiber %", Action: "setValue", Args: []any{"4"}},
			{Ref: "Calculator > Moisture %", Action: "setValue", Args: []any{"10"}},
			{Ref: "Calculator > Use for Dry", Action: "press"},
		})
	})
	app.Settle()
	if !res.OK {
		t.Fatalf("calculator macro flow failed: %+v", res.Error)
	}
	if got := app.Find("id:macro-result-text").Text; !strings.Contains(got, "3480 kcal/kg") {
		t.Fatalf("expected 3480 kcal/kg in macro readout, got %q", got)
	}

	// 4. Switch to Weight Log tab, verify base/plot chart mounts, and log a weigh-in
	app.Press("id:tab-weight")
	if !app.Exists("id:weight-trend-plot") {
		t.Fatalf("expected base/plot weight trend chart to be mounted and visible")
	}

	app.Post(func() {
		res = bridge.Act(context.Background(), []agent.Step{
			{Ref: "Weight Log > Date (YYYY-MM-DD)", Action: "setValue", Args: []any{"2026-06-15"}},
			{Ref: "Weight Log > Weight (kg)", Action: "setValue", Args: []any{"5.42"}},
			{Ref: "Weight Log > Save Weigh-In", Action: "press"},
		})
	})
	app.Settle()
	if !res.OK {
		t.Fatalf("weight log flow failed: %+v", res.Error)
	}

	// Verify atomic persistence on disk
	reloaded, err := store.Open(dataPath)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	logs := reloaded.WeightLogsForPet(reloaded.ActivePet().ID)
	found := false
	for _, l := range logs {
		if l.Date == "2026-06-15" && l.WeightKg > 5.41 && l.WeightKg < 5.43 {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected persisted weigh-in 2026-06-15 @ 5.42kg, got %+v", logs)
	}

	// 5. Switch to Diet Plan tab and verify progress bar & controls
	app.Press("id:tab-diet")
	if !app.Exists("id:diet-progress") {
		t.Fatalf("expected diet progress bar to be visible")
	}

	// 6. Toggle Language (EN -> ZH), Unit (kg -> lb), and Theme (Light -> Dark)
	app.Press("id:lang-toggle")
	if got := app.Find("id:app-title").Text; got != "宠物热量与减重" {
		t.Fatalf("expected Chinese title after toggle, got %q", got)
	}
	app.Press("id:unit-toggle")
	app.Press("id:theme-toggle")

	reloaded2, err := store.Open(dataPath)
	if err != nil {
		t.Fatalf("reopen store after prefs: %v", err)
	}
	prefs := reloaded2.Snapshot().Preferences
	if prefs.Locale != "zh" || prefs.WeightUnit != "lb" || prefs.Theme != "dark" {
		t.Fatalf("expected persisted prefs (zh/lb/dark), got %+v", prefs)
	}
}
