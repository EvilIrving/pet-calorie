package store

import (
	"path/filepath"
	"testing"

	"github.com/EvilIrving/pet-calorie/internal/nutrition"
)

func TestStorePersistenceAndIsolation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.json")

	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	first := s.ActivePet()
	if first.Name == "" {
		t.Fatalf("expected default pet")
	}

	// Add second pet (dog)
	dog, err := s.AddPet(nutrition.PetProfile{
		Species:       nutrition.SpeciesDog,
		Name:          "Rex",
		WeightKg:      14.5,
		LifeStage:     nutrition.LifeStageAdultNeutered,
		Neutered:      true,
		Activity:      nutrition.ActivityModerate,
		FeedingMode:   nutrition.FeedingModeMixed,
		MixedDryRatio: 0.6,
	})
	if err != nil {
		t.Fatalf("AddPet: %v", err)
	}
	if s.ActivePet().ID != dog.ID {
		t.Fatalf("expected new pet to be active")
	}

	// Save food for dog only
	if _, err := s.SaveFood(nutrition.SavedFood{
		PetID:     dog.ID,
		Name:      "Chicken Stew",
		FoodType:  nutrition.FoodTypeWet,
		KcalPerKg: 950,
	}); err != nil {
		t.Fatalf("SaveFood: %v", err)
	}
	if got := len(s.FoodsForPet(dog.ID)); got != 1 {
		t.Fatalf("expected 1 food for dog, got %d", got)
	}
	if got := len(s.FoodsForPet(first.ID)); got != 1 {
		t.Fatalf("expected default pet foods untouched, got %d", got)
	}

	// Weight logs: one entry per day overwrite, edit, delete
	w1, err := s.UpsertWeightLog(dog.ID, "2026-06-01", 14.5)
	if err != nil {
		t.Fatalf("UpsertWeightLog 1: %v", err)
	}
	w2, err := s.UpsertWeightLog(dog.ID, "2026-06-01", 14.2)
	if err != nil {
		t.Fatalf("UpsertWeightLog overwrite: %v", err)
	}
	if w1.ID != w2.ID {
		t.Fatalf("expected same-day overwrite to preserve entry ID (%d vs %d)", w1.ID, w2.ID)
	}
	logs := s.WeightLogsForPet(dog.ID)
	if len(logs) != 1 || logs[0].WeightKg != 14.2 {
		t.Fatalf("unexpected weight logs after overwrite: %+v", logs)
	}

	// Add second day, then edit into first day (should deduplicate cleanly)
	w3, err := s.UpsertWeightLog(dog.ID, "2026-06-08", 14.0)
	if err != nil {
		t.Fatalf("UpsertWeightLog 2: %v", err)
	}
	if err := s.EditWeightLog(w3.ID, "2026-06-01", 13.9); err != nil {
		t.Fatalf("EditWeightLog: %v", err)
	}
	logs = s.WeightLogsForPet(dog.ID)
	if len(logs) != 1 || logs[0].WeightKg != 13.9 {
		t.Fatalf("expected deduped single log at 13.9, got %+v", logs)
	}

	// Delete weight log
	if err := s.DeleteWeightLog(w3.ID); err != nil {
		t.Fatalf("DeleteWeightLog: %v", err)
	}
	if got := len(s.WeightLogsForPet(dog.ID)); got != 0 {
		t.Fatalf("expected 0 weight logs after delete, got %d", got)
	}

	// Feeding log overwrite
	dry := 120.0
	wet := 200.0
	if _, err := s.UpsertFeedingLog(dog.ID, "2026-06-08", &dry, &wet); err != nil {
		t.Fatalf("UpsertFeedingLog: %v", err)
	}
	dry2 := 110.0
	if _, err := s.UpsertFeedingLog(dog.ID, "2026-06-08", &dry2, &wet); err != nil {
		t.Fatalf("UpsertFeedingLog overwrite: %v", err)
	}
	fls := s.FeedingLogsForPet(dog.ID)
	if len(fls) != 1 || fls[0].DryGrams == nil || *fls[0].DryGrams != 110.0 {
		t.Fatalf("unexpected feeding logs: %+v", fls)
	}

	// Preferences persistence
	if err := s.UpdatePreferences(Preferences{
		Locale:     "zh",
		WeightUnit: nutrition.WeightUnitLb,
		Theme:      "dark",
	}); err != nil {
		t.Fatalf("UpdatePreferences: %v", err)
	}

	// Re-open from disk to prove atomic persistence
	reopened, err := Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	snap := reopened.Snapshot()
	if len(snap.Pets) != 2 || snap.ActivePetID != dog.ID {
		t.Fatalf("reopened pets mismatch: %+v", snap)
	}
	if snap.Preferences.Locale != "zh" || snap.Preferences.WeightUnit != nutrition.WeightUnitLb || snap.Preferences.Theme != "dark" {
		t.Fatalf("reopened prefs mismatch: %+v", snap.Preferences)
	}

	// Cascade delete dog -> switches back to first pet
	nextActive, err := reopened.DeletePet(dog.ID)
	if err != nil {
		t.Fatalf("DeletePet dog: %v", err)
	}
	if nextActive.ID != first.ID {
		t.Fatalf("expected fallback to pet %d, got %d", first.ID, nextActive.ID)
	}
	if len(reopened.FoodsForPet(dog.ID)) != 0 || len(reopened.FeedingLogsForPet(dog.ID)) != 0 {
		t.Fatalf("expected cascade delete of dog records")
	}

	// Deleting last pet creates a clean default pet
	fresh, err := reopened.DeletePet(first.ID)
	if err != nil {
		t.Fatalf("DeletePet last: %v", err)
	}
	if fresh.ID == first.ID || fresh.Name == "" {
		t.Fatalf("expected fresh replacement pet, got %+v", fresh)
	}
}
