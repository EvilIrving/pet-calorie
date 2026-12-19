package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"

	"github.com/EvilIrving/pet-calorie/internal/nutrition"
	"github.com/EvilIrving/pet-calorie/internal/store"
)

type cliCalcOutput struct {
	Species          nutrition.Species           `json:"species"`
	WeightKg         float64                     `json:"weightKg"`
	IdealWeightKg    *float64                    `json:"idealWeightKg,omitempty"`
	Unit             nutrition.WeightUnit        `json:"unit"`
	LifeStage        nutrition.LifeStage         `json:"lifeStage"`
	Activity         nutrition.ActivityLevel     `json:"activity"`
	BCSScore         *int                        `json:"bcsScore,omitempty"`
	BCSRisk          nutrition.BCSRisk           `json:"bcsRisk"`
	RER              float64                     `json:"rerKcal"`
	MER              float64                     `json:"merKcal"`
	FeedingMode      nutrition.FeedingMode       `json:"feedingMode"`
	DryKcalPerKg     float64                     `json:"dryKcalPerKg"`
	WetKcalPerKg     float64                     `json:"wetKcalPerKg"`
	MacroAnalysis    *nutrition.MacroAnalysis    `json:"macroAnalysis,omitempty"`
	DailyDryGrams    float64                     `json:"dailyDryGrams"`
	DailyWetGrams    float64                     `json:"dailyWetGrams"`
	WeightLossWeek1  *nutrition.SafeWeightLossPlan `json:"weightLossWeek1,omitempty"`
	DietDailyKcal    *nutrition.KcalRange        `json:"dietDailyKcal,omitempty"`
	DietDailyDeficit *nutrition.KcalRange        `json:"dietDailyDeficit,omitempty"`
}

type cliPetSummary struct {
	Pet         nutrition.PetProfile      `json:"pet"`
	RER         float64                   `json:"rerKcal"`
	MER         float64                   `json:"merKcal"`
	BCSRisk     nutrition.BCSRisk         `json:"bcsRisk"`
	CanDiet     bool                      `json:"canStartDietPlan"`
	FoodsCount  int                       `json:"foodsCount"`
	WeightCount int                       `json:"weightLogsCount"`
	LatestLog   *nutrition.WeightSummary  `json:"latestWeight,omitempty"`
	Plan        nutrition.PrintPlanData   `json:"plan"`
}

type cliSummaryOutput struct {
	StorePath   string            `json:"storePath"`
	ActivePetID int               `json:"activePetId"`
	Preferences store.Preferences `json:"preferences"`
	Pets        []cliPetSummary   `json:"pets"`
}

// runCLI parses CLI flags and executes headless commands when requested.
// Returns (handled, exitCode).
func runCLI(args []string, stdout, stderr io.Writer) (bool, int) {
	fs := flag.NewFlagSet("pet-calorie", flag.ContinueOnError)
	fs.SetOutput(stderr)

	summaryFlag := fs.Bool("summary", false, "Print JSON summary of persisted pet profiles and plans")
	calcFlag := fs.Bool("calc", false, "Run nutrition calculation from flags and print JSON")
	exportMD := fs.String("export-md", "", "Export active pet's feeding & weight-loss plan as Markdown to path")
	exportHTML := fs.String("export-html", "", "Export active pet's printable A4 HTML plan to path")
	dataPath := fs.String("data", "", "Override JSON persistence file path")

	speciesStr := fs.String("species", string(nutrition.SpeciesCat), "Species: cat or dog")
	weightVal := fs.Float64("weight", 4.2, "Current weight (in -unit)")
	idealVal := fs.Float64("ideal", 0, "Target/ideal weight (in -unit, optional)")
	stageStr := fs.String("stage", string(nutrition.LifeStageAdultNeutered), "Life stage: kitten, adult_neutered, adult_intact, senior")
	activityStr := fs.String("activity", string(nutrition.ActivityLow), "Activity: low, moderate, high")
	bcsVal := fs.Int("bcs", 0, "BCS score 1-9 (0 = unset)")
	modeStr := fs.String("mode", string(nutrition.FeedingModeDry), "Feeding mode: dry, wet, mixed")
	dryKcal := fs.Float64("dry-kcal", nutrition.DefaultDryKcalPerKg, "Dry food energy density (kcal/kg)")
	wetKcal := fs.Float64("wet-kcal", nutrition.DefaultWetKcalPerKg, "Wet food energy density (kcal/kg)")
	dryRatio := fs.Float64("dry-ratio", 0.5, "Mixed mode dry calorie ratio (0..1)")
	protein := fs.Float64("protein", 0, "AAFCO macro reverse-calc crude protein %")
	fat := fs.Float64("fat", 0, "AAFCO macro reverse-calc crude fat %")
	ash := fs.Float64("ash", 0, "AAFCO macro reverse-calc ash %")
	fiber := fs.Float64("fiber", 0, "AAFCO macro reverse-calc crude fiber %")
	moisture := fs.Float64("moisture", 0, "AAFCO macro reverse-calc moisture %")
	unitStr := fs.String("unit", string(nutrition.WeightUnitKg), "Weight unit: kg or lb")
	langStr := fs.String("lang", "en", "Language for exports: en or zh")

	if err := fs.Parse(args); err != nil {
		return true, 2
	}

	if !*summaryFlag && !*calcFlag && *exportMD == "" && *exportHTML == "" {
		return false, 0
	}

	if *calcFlag {
		unit := nutrition.WeightUnitKg
		if *unitStr == string(nutrition.WeightUnitLb) {
			unit = nutrition.WeightUnitLb
		}
		species := nutrition.SpeciesCat
		if *speciesStr == string(nutrition.SpeciesDog) {
			species = nutrition.SpeciesDog
		}
		stage := nutrition.LifeStage(*stageStr)
		activity := nutrition.ActivityLevel(*activityStr)
		mode := nutrition.FeedingMode(*modeStr)

		weightKg := nutrition.FromDisplayWeight(*weightVal, unit)
		var idealKg *float64
		if *idealVal > 0 {
			v := nutrition.FromDisplayWeight(*idealVal, unit)
			idealKg = &v
		}
		var bcs *int
		if *bcsVal >= 1 && *bcsVal <= 9 {
			v := *bcsVal
			bcs = &v
		}

		dKcal := *dryKcal
		wKcal := *wetKcal
		var macroRes *nutrition.MacroAnalysis
		if *protein > 0 || *fat > 0 || *moisture > 0 {
			a := nutrition.CalcMacroAnalysis(nutrition.MacroPercents{
				Protein:  *protein,
				Fat:      *fat,
				Ash:      *ash,
				Fiber:    *fiber,
				Moisture: *moisture,
			})
			macroRes = &a
			if mode == nutrition.FeedingModeWet {
				wKcal = a.KcalPerKg
			} else {
				dKcal = a.KcalPerKg
			}
		}

		rer := nutrition.CalcRER(weightKg)
		mer := nutrition.CalcMER(weightKg, stage, activity, species)

		var dailyDry, dailyWet float64
		switch mode {
		case nutrition.FeedingModeDry:
			dailyDry = nutrition.CalcDailyGrams(mer, dKcal)
		case nutrition.FeedingModeWet:
			dailyWet = nutrition.CalcDailyGrams(mer, wKcal)
		case nutrition.FeedingModeMixed:
			mix := nutrition.CalcMixedFeedingPlan(mer, dKcal, wKcal, *dryRatio)
			dailyDry = mix.DryGrams
			dailyWet = mix.WetGrams
		}

		out := cliCalcOutput{
			Species:       species,
			WeightKg:      math.Round(weightKg*100) / 100,
			IdealWeightKg: idealKg,
			Unit:          unit,
			LifeStage:     stage,
			Activity:      activity,
			BCSScore:      bcs,
			BCSRisk:       nutrition.GetBCSRisk(bcs),
			RER:           math.Round(rer*10) / 10,
			MER:           math.Round(mer*10) / 10,
			FeedingMode:   mode,
			DryKcalPerKg:  math.Round(dKcal*10) / 10,
			WetKcalPerKg:  math.Round(wKcal*10) / 10,
			MacroAnalysis: macroRes,
			DailyDryGrams: math.Round(dailyDry*10) / 10,
			DailyWetGrams: math.Round(dailyWet*10) / 10,
		}

		if idealKg != nil && *idealKg < weightKg {
			wl := nutrition.CalcSafeWeightLossPlan(weightKg, idealKg, 1, species)
			def := nutrition.CalcDietCalorieDeficitRange(weightKg, wl.TargetMinKg, wl.TargetMaxKg)
			kcal := nutrition.CalcDietDailyKcalRange(mer, weightKg, wl.TargetMinKg, wl.TargetMaxKg)
			out.WeightLossWeek1 = &wl
			out.DietDailyDeficit = &def
			out.DietDailyKcal = &kcal
		}

		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			fmt.Fprintf(stderr, "encode calc json: %v\n", err)
			return true, 1
		}
		return true, 0
	}

	path := *dataPath
	if path == "" {
		path = store.DefaultPath()
	}
	st, err := store.Open(path)
	if err != nil {
		fmt.Fprintf(stderr, "open store: %v\n", err)
		return true, 1
	}

	if *exportMD != "" || *exportHTML != "" {
		pet := st.ActivePet()
		foods := st.FoodsForPet(pet.ID)
		wLogs := st.WeightLogsForPet(pet.ID)
		snap := st.Snapshot()
		unit := snap.Preferences.WeightUnit
		if *unitStr == string(nutrition.WeightUnitLb) {
			unit = nutrition.WeightUnitLb
		} else if *unitStr == string(nutrition.WeightUnitKg) {
			unit = nutrition.WeightUnitKg
		}
		lang := *langStr
		if lang != "zh" {
			lang = "en"
		}
		plan := nutrition.BuildPrintPlanData(nutrition.BuildPrintPlanInput{
			Pet:        pet,
			Foods:      foods,
			WeightLogs: wLogs,
		})
		if *exportMD != "" {
			md := nutrition.RenderPlanMarkdown(plan, unit, lang)
			if err := os.WriteFile(*exportMD, []byte(md), 0o644); err != nil {
				fmt.Fprintf(stderr, "write markdown: %v\n", err)
				return true, 1
			}
			fmt.Fprintf(stdout, "Exported Markdown plan to %s\n", *exportMD)
		}
		if *exportHTML != "" {
			doc := nutrition.RenderPlanHTML(plan, unit, lang)
			if err := os.WriteFile(*exportHTML, []byte(doc), 0o644); err != nil {
				fmt.Fprintf(stderr, "write html: %v\n", err)
				return true, 1
			}
			fmt.Fprintf(stdout, "Exported HTML plan to %s\n", *exportHTML)
		}
		return true, 0
	}

	snap := st.Snapshot()
	summaries := make([]cliPetSummary, 0, len(snap.Pets))
	for _, p := range snap.Pets {
		foods := st.FoodsForPet(p.ID)
		wLogs := st.WeightLogsForPet(p.ID)
		plan := nutrition.BuildPrintPlanData(nutrition.BuildPrintPlanInput{
			Pet:        p,
			Foods:      foods,
			WeightLogs: wLogs,
		})
		summaries = append(summaries, cliPetSummary{
			Pet:         p,
			RER:         math.Round(nutrition.CalcRER(p.WeightKg)*10) / 10,
			MER:         math.Round(nutrition.CalcMER(p.WeightKg, p.LifeStage, p.Activity, p.Species)*10) / 10,
			BCSRisk:     nutrition.GetBCSRisk(p.BCSScore),
			CanDiet:     nutrition.CanStartDietPlan(p, foods),
			FoodsCount:  len(foods),
			WeightCount: len(wLogs),
			LatestLog:   nutrition.SummarizeWeightLogs(wLogs),
			Plan:        plan,
		})
	}
	out := cliSummaryOutput{
		StorePath:   st.Path(),
		ActivePetID: snap.ActivePetID,
		Preferences: snap.Preferences,
		Pets:        summaries,
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		fmt.Fprintf(stderr, "encode summary json: %v\n", err)
		return true, 1
	}
	return true, 0
}
