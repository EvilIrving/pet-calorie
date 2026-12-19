package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLICalcAndSummaryAndExport(t *testing.T) {
	// 1. -calc with AAFCO macros and weight loss
	var stdout, stderr bytes.Buffer
	handled, code := runCLI([]string{
		"-calc",
		"-species", "cat",
		"-weight", "6",
		"-ideal", "5",
		"-stage", "adult_neutered",
		"-activity", "low",
		"-bcs", "7",
		"-mode", "dry",
		"-protein", "30",
		"-fat", "15",
		"-ash", "8",
		"-fiber", "4",
		"-moisture", "10",
	}, &stdout, &stderr)
	if !handled || code != 0 {
		t.Fatalf("calc failed: handled=%v code=%d stderr=%s", handled, code, stderr.String())
	}
	var calc cliCalcOutput
	if err := json.Unmarshal(stdout.Bytes(), &calc); err != nil {
		t.Fatalf("unmarshal calc output: %v\n%s", err, stdout.String())
	}
	if calc.DryKcalPerKg != 3480 {
		t.Fatalf("expected AAFCO dryKcalPerKg=3480, got %.1f", calc.DryKcalPerKg)
	}
	if calc.BCSRisk != "high" {
		t.Fatalf("expected high BCS risk for 7, got %s", calc.BCSRisk)
	}
	if calc.WeightLossWeek1 == nil || calc.DietDailyKcal == nil {
		t.Fatalf("expected weight loss week 1 and daily kcal range")
	}

	// 2. -summary against temp data file
	dir := t.TempDir()
	dataFile := filepath.Join(dir, "pet-data.json")
	stdout.Reset()
	stderr.Reset()
	handled, code = runCLI([]string{"-summary", "-data", dataFile}, &stdout, &stderr)
	if !handled || code != 0 {
		t.Fatalf("summary failed: handled=%v code=%d stderr=%s", handled, code, stderr.String())
	}
	var summary cliSummaryOutput
	if err := json.Unmarshal(stdout.Bytes(), &summary); err != nil {
		t.Fatalf("unmarshal summary: %v\n%s", err, stdout.String())
	}
	if len(summary.Pets) != 1 || summary.Pets[0].Pet.Name == "" {
		t.Fatalf("unexpected summary pets: %+v", summary.Pets)
	}

	// 3. -export-md and -export-html
	mdPath := filepath.Join(dir, "plan.md")
	htmlPath := filepath.Join(dir, "plan.html")
	stdout.Reset()
	stderr.Reset()
	handled, code = runCLI([]string{"-data", dataFile, "-export-md", mdPath, "-export-html", htmlPath, "-lang", "zh"}, &stdout, &stderr)
	if !handled || code != 0 {
		t.Fatalf("export failed: handled=%v code=%d stderr=%s", handled, code, stderr.String())
	}
	mdBytes, err := os.ReadFile(mdPath)
	if err != nil || !strings.Contains(string(mdBytes), "宠物饮食与减重执行计划") {
		t.Fatalf("markdown export invalid: err=%v", err)
	}
	htmlBytes, err := os.ReadFile(htmlPath)
	if err != nil || !strings.Contains(string(htmlBytes), "<!doctype html>") {
		t.Fatalf("html export invalid: err=%v", err)
	}
}
