package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo-ui/pkg/alertdialog"
	"github.com/nsgo-dev/nsgo-ui/pkg/toast"

	"github.com/EvilIrving/pet-calorie/internal/i18n"
	"github.com/EvilIrving/pet-calorie/internal/nutrition"
	"github.com/EvilIrving/pet-calorie/internal/store"
)

type appState struct {
	cx    *core.Scope
	store *store.Store

	// Persisted domain state mirrored into signals for reactive rendering
	pets        *core.Signal[[]nutrition.PetProfile]
	activePet   *core.Signal[nutrition.PetProfile]
	foods       *core.Signal[[]nutrition.SavedFood]
	weightLogs  *core.Signal[[]nutrition.WeightLog]
	feedingLogs *core.Signal[[]nutrition.FeedingLog]

	// UI preferences
	locale    *core.Signal[string]
	unit      *core.Signal[nutrition.WeightUnit]
	dark      *core.Signal[bool]
	activeTab *core.Signal[string]

	// Profile tab draft fields
	nameInput       *core.Signal[string]
	speciesInput    *core.Signal[nutrition.Species]
	weightInput     *core.Signal[string]
	idealInput      *core.Signal[string]
	lifeStageInput  *core.Signal[nutrition.LifeStage]
	neuteredInput   *core.Signal[bool]
	activityInput   *core.Signal[nutrition.ActivityLevel]
	bcsInput        *core.Signal[float64]

	// Calculator tab draft fields
	modeInput      *core.Signal[nutrition.FeedingMode]
	dryRatioInput  *core.Signal[float64]
	dryKcalInput   *core.Signal[string]
	wetKcalInput   *core.Signal[string]
	proteinInput   *core.Signal[string]
	fatInput       *core.Signal[string]
	ashInput       *core.Signal[string]
	fiberInput     *core.Signal[string]
	moistureInput  *core.Signal[string]
	foodNameInput  *core.Signal[string]
	foodTypeInput  *core.Signal[nutrition.FoodType]

	// Diet tab draft fields
	actualDryInput *core.Signal[string]
	actualWetInput *core.Signal[string]

	// Weight Log tab draft fields
	logDateInput       *core.Signal[string]
	logWeightInput     *core.Signal[string]
	editingLogID       *core.Signal[int]
	hoverChartIndex    *core.Signal[int]
	lastChartHover     *core.Signal[int]
	deleteLogConfirm   *alertdialog.Controller
	deletePetConfirm   *alertdialog.Controller
	pendingDeleteLogID *core.Signal[int]

	toasts *toast.Manager
}

func newAppState(cx *core.Scope, st *store.Store) *appState {
	snap := st.Snapshot()
	pet := st.ActivePet()
	foods := st.FoodsForPet(pet.ID)
	wLogs := st.WeightLogsForPet(pet.ID)
	fLogs := st.FeedingLogsForPet(pet.ID)

	isDark := snap.Preferences.Theme == "dark"
	if isDark {
		cx.SetAppearance(core.AppearanceDark)
	} else {
		cx.SetAppearance(core.AppearanceLight)
	}

	s := &appState{
		cx:                 cx,
		store:              st,
		pets:               core.NewSignalFunc(cx, snap.Pets, nil),
		activePet:          core.NewSignalFunc(cx, pet, nil),
		foods:              core.NewSignalFunc(cx, foods, nil),
		weightLogs:         core.NewSignalFunc(cx, wLogs, nil),
		feedingLogs:        core.NewSignalFunc(cx, fLogs, nil),
		locale:             core.NewSignal(cx, snap.Preferences.Locale),
		unit:               core.NewSignal(cx, snap.Preferences.WeightUnit),
		dark:               core.NewSignal(cx, isDark),
		activeTab:          core.NewSignal(cx, "profile"),
		nameInput:          core.NewSignal(cx, ""),
		speciesInput:       core.NewSignal(cx, pet.Species),
		weightInput:        core.NewSignal(cx, ""),
		idealInput:         core.NewSignal(cx, ""),
		lifeStageInput:     core.NewSignal(cx, pet.LifeStage),
		neuteredInput:      core.NewSignal(cx, pet.Neutered),
		activityInput:      core.NewSignal(cx, pet.Activity),
		bcsInput:           core.NewSignal(cx, 5.0),
		modeInput:          core.NewSignal(cx, pet.FeedingMode),
		dryRatioInput:      core.NewSignal(cx, pet.MixedDryRatio*100),
		dryKcalInput:       core.NewSignal(cx, fmt.Sprintf("%.0f", nutrition.DefaultDryKcalPerKg)),
		wetKcalInput:       core.NewSignal(cx, fmt.Sprintf("%.0f", nutrition.DefaultWetKcalPerKg)),
		proteinInput:       core.NewSignal(cx, "32"),
		fatInput:           core.NewSignal(cx, "14"),
		ashInput:           core.NewSignal(cx, "7.5"),
		fiberInput:         core.NewSignal(cx, "5"),
		moistureInput:      core.NewSignal(cx, "8"),
		foodNameInput:      core.NewSignal(cx, ""),
		foodTypeInput:      core.NewSignal(cx, nutrition.FoodTypeDry),
		actualDryInput:     core.NewSignal(cx, ""),
		actualWetInput:     core.NewSignal(cx, ""),
		logDateInput:       core.NewSignal(cx, nutrition.TodayISO()),
		logWeightInput:     core.NewSignal(cx, ""),
		editingLogID:       core.NewSignal(cx, 0),
		hoverChartIndex:    core.NewSignal(cx, -1),
		lastChartHover:     core.NewSignal(cx, 0),
		deleteLogConfirm:   alertdialog.NewController(),
		deletePetConfirm:   alertdialog.NewController(),
		pendingDeleteLogID: core.NewSignal(cx, 0),
		toasts:             toast.NewManager(cx),
	}
	s.syncDraftsFromPet(pet, foods, fLogs, snap.Preferences.WeightUnit)
	return s
}

func (s *appState) dict() i18n.Dict {
	return i18n.Get(s.locale.Get())
}

func (s *appState) dictUntracked() i18n.Dict {
	return i18n.Get(s.locale.GetUntracked())
}

func (s *appState) notify(title, desc string, typ toast.Type) {
	s.toasts.Add(toast.Message{
		Title:       title,
		Description: desc,
		Type:        typ,
		Duration:    3200 * time.Millisecond,
	})
}

func (s *appState) syncDraftsFromPet(pet nutrition.PetProfile, foods []nutrition.SavedFood, fLogs []nutrition.FeedingLog, unit nutrition.WeightUnit) {
	s.nameInput.Set(pet.Name)
	s.speciesInput.Set(pet.Species)
	s.weightInput.Set(fmt.Sprintf("%.2f", nutrition.ToDisplayWeight(pet.WeightKg, unit)))
	if pet.IdealWeightKg != nil && *pet.IdealWeightKg > 0 {
		s.idealInput.Set(fmt.Sprintf("%.2f", nutrition.ToDisplayWeight(*pet.IdealWeightKg, unit)))
	} else {
		s.idealInput.Set("")
	}
	s.lifeStageInput.Set(pet.LifeStage)
	s.neuteredInput.Set(pet.Neutered)
	s.activityInput.Set(pet.Activity)
	if pet.BCSScore != nil && *pet.BCSScore >= 1 && *pet.BCSScore <= 9 {
		s.bcsInput.Set(float64(*pet.BCSScore))
	} else {
		s.bcsInput.Set(5.0)
	}

	mode := pet.FeedingMode
	if mode == "" || mode == nutrition.FeedingModeNone {
		mode = nutrition.FeedingModeDry
	}
	s.modeInput.Set(mode)
	ratio := pet.MixedDryRatio
	if ratio <= 0 || ratio > 1 {
		ratio = 0.5
	}
	s.dryRatioInput.Set(math.Round(ratio * 100))

	if df := nutrition.LatestFood(foods, nutrition.FoodTypeDry); df != nil {
		s.dryKcalInput.Set(fmt.Sprintf("%.0f", df.KcalPerKg))
	} else {
		s.dryKcalInput.Set(fmt.Sprintf("%.0f", nutrition.DefaultDryKcalPerKg))
	}
	if wf := nutrition.LatestFood(foods, nutrition.FoodTypeWet); wf != nil {
		s.wetKcalInput.Set(fmt.Sprintf("%.0f", wf.KcalPerKg))
	} else {
		s.wetKcalInput.Set(fmt.Sprintf("%.0f", nutrition.DefaultWetKcalPerKg))
	}

	today := nutrition.TodayISO()
	s.actualDryInput.Set("")
	s.actualWetInput.Set("")
	for _, fl := range fLogs {
		if nutrition.NormalizeISODate(fl.Date) == today {
			if fl.DryGrams != nil {
				s.actualDryInput.Set(fmt.Sprintf("%.0f", *fl.DryGrams))
			}
			if fl.WetGrams != nil {
				s.actualWetInput.Set(fmt.Sprintf("%.0f", *fl.WetGrams))
			}
			break
		}
	}

	s.logDateInput.Set(today)
	s.logWeightInput.Set(fmt.Sprintf("%.2f", nutrition.ToDisplayWeight(pet.WeightKg, unit)))
	s.editingLogID.Set(0)
	s.hoverChartIndex.Set(-1)
}

func (s *appState) reloadFromStore(resyncDrafts bool) {
	snap := s.store.Snapshot()
	pet := s.store.ActivePet()
	foods := s.store.FoodsForPet(pet.ID)
	wLogs := s.store.WeightLogsForPet(pet.ID)
	fLogs := s.store.FeedingLogsForPet(pet.ID)
	unit := s.unit.GetUntracked()

	s.cx.Batch(func() {
		s.pets.Set(snap.Pets)
		s.activePet.Set(pet)
		s.foods.Set(foods)
		s.weightLogs.Set(wLogs)
		s.feedingLogs.Set(fLogs)
		if resyncDrafts {
			s.syncDraftsFromPet(pet, foods, fLogs, unit)
		}
	})
}

func (s *appState) toggleLocale() {
	next := "zh"
	if s.locale.GetUntracked() == "zh" {
		next = "en"
	}
	s.locale.Set(next)
	_ = s.store.UpdatePreferences(store.Preferences{
		Locale:     next,
		WeightUnit: s.unit.GetUntracked(),
		Theme:      themeString(s.dark.GetUntracked()),
	})
}

func (s *appState) toggleUnit() {
	next := nutrition.WeightUnitLb
	if s.unit.GetUntracked() == nutrition.WeightUnitLb {
		next = nutrition.WeightUnitKg
	}
	pet := s.activePet.GetUntracked()
	foods := s.foods.GetUntracked()
	fLogs := s.feedingLogs.GetUntracked()
	s.cx.Batch(func() {
		s.unit.Set(next)
		s.syncDraftsFromPet(pet, foods, fLogs, next)
	})
	_ = s.store.UpdatePreferences(store.Preferences{
		Locale:     s.locale.GetUntracked(),
		WeightUnit: next,
		Theme:      themeString(s.dark.GetUntracked()),
	})
}

func (s *appState) toggleTheme() {
	nextDark := !s.dark.GetUntracked()
	s.dark.Set(nextDark)
	if nextDark {
		s.cx.SetAppearance(core.AppearanceDark)
	} else {
		s.cx.SetAppearance(core.AppearanceLight)
	}
	_ = s.store.UpdatePreferences(store.Preferences{
		Locale:     s.locale.GetUntracked(),
		WeightUnit: s.unit.GetUntracked(),
		Theme:      themeString(nextDark),
	})
}

func themeString(dark bool) string {
	if dark {
		return "dark"
	}
	return "light"
}

func (s *appState) switchPet(petID int) {
	if err := s.store.SetActivePet(petID); err != nil {
		return
	}
	s.reloadFromStore(true)
}

func (s *appState) addPet() {
	count := len(s.pets.GetUntracked()) + 1
	species := nutrition.SpeciesDog
	if count%2 == 1 {
		species = nutrition.SpeciesCat
	}
	defW := nutrition.WeightRange[species].DefaultKg
	ideal := defW
	bcs := 5
	name := fmt.Sprintf("%s #%d", nutrition.DefaultPetName[species], count)
	if _, err := s.store.AddPet(nutrition.PetProfile{
		Species:       species,
		Name:          name,
		WeightKg:      defW,
		IdealWeightKg: &ideal,
		BCSScore:      &bcs,
		LifeStage:     nutrition.LifeStageAdultNeutered,
		Neutered:      true,
		Activity:      nutrition.ActivityLow,
		FeedingMode:   nutrition.FeedingModeDry,
		MixedDryRatio: 0.5,
	}); err != nil {
		s.notify(s.dictUntracked().InvalidNumber, err.Error(), toast.TypeError)
		return
	}
	s.reloadFromStore(true)
	s.activeTab.Set("profile")
	s.notify(s.dictUntracked().PetAdded, name, toast.TypeSuccess)
}

func parsePositiveFloat(raw string) (float64, bool) {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return 0, false
	}
	return v, true
}

func parseNonNegativeFloat(raw string) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0
	}
	return v
}

func (s *appState) saveProfile() {
	d := s.dictUntracked()
	unit := s.unit.GetUntracked()
	wDisp, ok := parsePositiveFloat(s.weightInput.GetUntracked())
	if !ok {
		s.notify(d.InvalidNumber, d.CurrentWeight, toast.TypeError)
		return
	}
	weightKg := nutrition.FromDisplayWeight(wDisp, unit)

	var idealKg *float64
	if strings.TrimSpace(s.idealInput.GetUntracked()) != "" {
		iDisp, ok := parsePositiveFloat(s.idealInput.GetUntracked())
		if !ok {
			s.notify(d.InvalidNumber, d.TargetWeight, toast.TypeError)
			return
		}
		v := nutrition.FromDisplayWeight(iDisp, unit)
		idealKg = &v
	}

	pet := s.activePet.GetUntracked()
	name := strings.TrimSpace(s.nameInput.GetUntracked())
	if name == "" {
		name = nutrition.DefaultPetName[s.speciesInput.GetUntracked()]
	}
	bcs := int(math.Round(s.bcsInput.GetUntracked()))
	if bcs < 1 {
		bcs = 1
	}
	if bcs > 9 {
		bcs = 9
	}

	stage := s.lifeStageInput.GetUntracked()
	neutered := s.neuteredInput.GetUntracked()
	if stage == nutrition.LifeStageAdultNeutered && !neutered {
		stage = nutrition.LifeStageAdultIntact
	} else if stage == nutrition.LifeStageAdultIntact && neutered {
		stage = nutrition.LifeStageAdultNeutered
	}

	pet.Name = name
	pet.Species = s.speciesInput.GetUntracked()
	pet.WeightKg = weightKg
	pet.IdealWeightKg = idealKg
	pet.LifeStage = stage
	pet.Neutered = neutered
	pet.Activity = s.activityInput.GetUntracked()
	pet.BCSScore = &bcs
	pet.BCSAssessedAt = time.Now().UTC().Format(time.RFC3339)

	if err := s.store.UpdatePet(pet); err != nil {
		s.notify("Error", err.Error(), toast.TypeError)
		return
	}
	s.reloadFromStore(true)
	s.notify(d.ProfileSaved, pet.Name, toast.TypeSuccess)
}

func (s *appState) deleteActivePet() {
	d := s.dictUntracked()
	pet := s.activePet.GetUntracked()
	if _, err := s.store.DeletePet(pet.ID); err != nil {
		s.notify("Error", err.Error(), toast.TypeError)
		return
	}
	s.reloadFromStore(true)
	s.notify(d.PetDeleted, pet.Name, toast.TypeInfo)
}

func (s *appState) updateFeedingMode(mode nutrition.FeedingMode) {
	s.modeInput.Set(mode)
	pet := s.activePet.GetUntracked()
	pet.FeedingMode = mode
	if err := s.store.UpdatePet(pet); err == nil {
		s.reloadFromStore(false)
	}
}

func (s *appState) updateDryRatioPct(pct float64) {
	s.dryRatioInput.Set(pct)
	pet := s.activePet.GetUntracked()
	pet.MixedDryRatio = math.Min(1, math.Max(0, pct/100.0))
	if err := s.store.UpdatePet(pet); err == nil {
		s.reloadFromStore(false)
	}
}

func (s *appState) currentMacroAnalysis() nutrition.MacroAnalysis {
	return nutrition.CalcMacroAnalysis(nutrition.MacroPercents{
		Protein:  parseNonNegativeFloat(s.proteinInput.Get()),
		Fat:      parseNonNegativeFloat(s.fatInput.Get()),
		Ash:      parseNonNegativeFloat(s.ashInput.Get()),
		Fiber:    parseNonNegativeFloat(s.fiberInput.Get()),
		Moisture: parseNonNegativeFloat(s.moistureInput.Get()),
	})
}

func (s *appState) applyMacrosTo(ft nutrition.FoodType) {
	a := nutrition.CalcMacroAnalysis(nutrition.MacroPercents{
		Protein:  parseNonNegativeFloat(s.proteinInput.GetUntracked()),
		Fat:      parseNonNegativeFloat(s.fatInput.GetUntracked()),
		Ash:      parseNonNegativeFloat(s.ashInput.GetUntracked()),
		Fiber:    parseNonNegativeFloat(s.fiberInput.GetUntracked()),
		Moisture: parseNonNegativeFloat(s.moistureInput.GetUntracked()),
	})
	if a.KcalPerKg <= 0 {
		return
	}
	if ft == nutrition.FoodTypeWet {
		s.wetKcalInput.Set(fmt.Sprintf("%.0f", a.KcalPerKg))
		s.foodTypeInput.Set(nutrition.FoodTypeWet)
	} else {
		s.dryKcalInput.Set(fmt.Sprintf("%.0f", a.KcalPerKg))
		s.foodTypeInput.Set(nutrition.FoodTypeDry)
	}
}

func (s *appState) saveFavoriteFood() {
	d := s.dictUntracked()
	ft := s.foodTypeInput.GetUntracked()
	rawDensity := s.dryKcalInput.GetUntracked()
	if ft == nutrition.FoodTypeWet {
		rawDensity = s.wetKcalInput.GetUntracked()
	}
	density, ok := parsePositiveFloat(rawDensity)
	if !ok {
		s.notify(d.InvalidNumber, "kcal/kg", toast.TypeError)
		return
	}
	name := strings.TrimSpace(s.foodNameInput.GetUntracked())
	if name == "" {
		if ft == nutrition.FoodTypeWet {
			name = d.ModeWet
		} else {
			name = d.ModeDry
		}
	}
	macros := &nutrition.MacroPercents{
		Protein:  parseNonNegativeFloat(s.proteinInput.GetUntracked()),
		Fat:      parseNonNegativeFloat(s.fatInput.GetUntracked()),
		Ash:      parseNonNegativeFloat(s.ashInput.GetUntracked()),
		Fiber:    parseNonNegativeFloat(s.fiberInput.GetUntracked()),
		Moisture: parseNonNegativeFloat(s.moistureInput.GetUntracked()),
	}
	pet := s.activePet.GetUntracked()
	if _, err := s.store.SaveFood(nutrition.SavedFood{
		PetID:     pet.ID,
		Name:      name,
		FoodType:  ft,
		KcalPerKg: density,
		Macros:    macros,
	}); err != nil {
		s.notify("Error", err.Error(), toast.TypeError)
		return
	}
	s.foodNameInput.Set("")
	s.reloadFromStore(false)
	s.notify(d.FoodSaved, fmt.Sprintf("%s (%.0f kcal/kg)", name, density), toast.TypeSuccess)
}

func (s *appState) applySavedFood(food nutrition.SavedFood) {
	if food.FoodType == nutrition.FoodTypeWet {
		s.wetKcalInput.Set(fmt.Sprintf("%.0f", food.KcalPerKg))
	} else {
		s.dryKcalInput.Set(fmt.Sprintf("%.0f", food.KcalPerKg))
	}
	if food.Macros != nil {
		s.proteinInput.Set(fmt.Sprintf("%.1f", food.Macros.Protein))
		s.fatInput.Set(fmt.Sprintf("%.1f", food.Macros.Fat))
		s.ashInput.Set(fmt.Sprintf("%.1f", food.Macros.Ash))
		s.fiberInput.Set(fmt.Sprintf("%.1f", food.Macros.Fiber))
		s.moistureInput.Set(fmt.Sprintf("%.1f", food.Macros.Moisture))
	}
}

func (s *appState) deleteSavedFood(foodID int) {
	if err := s.store.DeleteFood(foodID); err == nil {
		s.reloadFromStore(false)
	}
}

func (s *appState) startDietPlan() {
	d := s.dictUntracked()
	pet := s.activePet.GetUntracked()
	foods := s.foods.GetUntracked()
	if !nutrition.CanStartDietPlan(pet, foods) {
		s.notify(d.DietPlanStatus, d.DietNeedsFoodAndBCS, toast.TypeWarning)
		return
	}
	today := nutrition.TodayISO()
	startWeight := pet.WeightKg
	if sum := nutrition.SummarizeWeightLogs(s.weightLogs.GetUntracked()); sum != nil {
		startWeight = sum.CurrentKg
	}
	pet.DietStartDate = today
	pet.DietStartWeightKg = &startWeight
	if err := s.store.UpdatePet(pet); err != nil {
		s.notify("Error", err.Error(), toast.TypeError)
		return
	}
	s.reloadFromStore(false)
	s.notify(d.DietPlanStarted, today, toast.TypeSuccess)
}

func (s *appState) saveTodayFeeding() {
	d := s.dictUntracked()
	pet := s.activePet.GetUntracked()
	var dryPtr, wetPtr *float64
	if strings.TrimSpace(s.actualDryInput.GetUntracked()) != "" {
		v, ok := parsePositiveFloat(s.actualDryInput.GetUntracked())
		if !ok {
			s.notify(d.InvalidNumber, d.ActualDryGrams, toast.TypeError)
			return
		}
		dryPtr = &v
	}
	if strings.TrimSpace(s.actualWetInput.GetUntracked()) != "" {
		v, ok := parsePositiveFloat(s.actualWetInput.GetUntracked())
		if !ok {
			s.notify(d.InvalidNumber, d.ActualWetGrams, toast.TypeError)
			return
		}
		wetPtr = &v
	}
	if _, err := s.store.UpsertFeedingLog(pet.ID, nutrition.TodayISO(), dryPtr, wetPtr); err != nil {
		s.notify("Error", err.Error(), toast.TypeError)
		return
	}
	s.reloadFromStore(false)
	s.notify(d.FeedingLogged, nutrition.TodayISO(), toast.TypeSuccess)
}

func (s *appState) saveWeightLog() {
	d := s.dictUntracked()
	unit := s.unit.GetUntracked()
	dateStr := strings.TrimSpace(s.logDateInput.GetUntracked())
	if _, err := nutrition.ParseISODate(dateStr); err != nil {
		s.notify(d.InvalidDate, dateStr, toast.TypeError)
		return
	}
	wDisp, ok := parsePositiveFloat(s.logWeightInput.GetUntracked())
	if !ok {
		s.notify(d.InvalidNumber, d.WeightLabel, toast.TypeError)
		return
	}
	weightKg := nutrition.FromDisplayWeight(wDisp, unit)
	pet := s.activePet.GetUntracked()
	editID := s.editingLogID.GetUntracked()

	if editID > 0 {
		if err := s.store.EditWeightLog(editID, dateStr, weightKg); err != nil {
			s.notify("Error", err.Error(), toast.TypeError)
			return
		}
		s.editingLogID.Set(0)
	} else {
		if _, err := s.store.UpsertWeightLog(pet.ID, dateStr, weightKg); err != nil {
			s.notify("Error", err.Error(), toast.TypeError)
			return
		}
	}
	s.reloadFromStore(true)
	s.notify(d.WeightLogged, fmt.Sprintf("%s · %s", dateStr, nutrition.FormatWeight(weightKg, unit, 2)), toast.TypeSuccess)
}

func (s *appState) beginEditWeightLog(log nutrition.WeightLog) {
	unit := s.unit.GetUntracked()
	s.cx.Batch(func() {
		s.editingLogID.Set(log.ID)
		s.logDateInput.Set(log.Date)
		s.logWeightInput.Set(fmt.Sprintf("%.2f", nutrition.ToDisplayWeight(log.WeightKg, unit)))
	})
}

func (s *appState) deleteWeightLog(logID int) {
	d := s.dictUntracked()
	if logID <= 0 {
		return
	}
	if err := s.store.DeleteWeightLog(logID); err != nil {
		s.notify("Error", err.Error(), toast.TypeError)
		return
	}
	s.pendingDeleteLogID.Set(0)
	s.reloadFromStore(false)
	s.notify(d.LogDeleted, "", toast.TypeInfo)
}

func (s *appState) exportPlan(asHTML bool) {
	d := s.dictUntracked()
	pet := s.activePet.GetUntracked()
	foods := s.foods.GetUntracked()
	wLogs := s.weightLogs.GetUntracked()
	unit := s.unit.GetUntracked()
	lang := s.locale.GetUntracked()

	plan := nutrition.BuildPrintPlanData(nutrition.BuildPrintPlanInput{
		Pet:        pet,
		Foods:      foods,
		WeightLogs: wLogs,
	})

	safeName := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, strings.TrimSpace(pet.Name))
	if safeName == "" {
		safeName = "pet"
	}

	var data []byte
	var fileName, mime string
	if asHTML {
		data = []byte(nutrition.RenderPlanHTML(plan, unit, lang))
		fileName = fmt.Sprintf("pet-calorie-%s-%s.html", safeName, plan.GeneratedDate)
		mime = "text/html"
	} else {
		data = []byte(nutrition.RenderPlanMarkdown(plan, unit, lang))
		fileName = fmt.Sprintf("pet-calorie-%s-%s.md", safeName, plan.GeneratedDate)
		mime = "text/markdown"
	}

	s.cx.SaveFile(core.SaveOptions{
		Name: fileName,
		MIME: mime,
		Data: data,
	}, func(saved bool, path string, err error) {
		if err != nil {
			s.notify("Export Error", err.Error(), toast.TypeError)
			return
		}
		if !saved {
			return
		}
		dest := path
		if dest == "" {
			dest = fileName
		}
		s.notify(d.ExportSection, fmt.Sprintf(d.ExportSaved, dest), toast.TypeSuccess)
	})
}
