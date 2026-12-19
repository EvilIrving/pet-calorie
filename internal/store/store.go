package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/EvilIrving/pet-calorie/internal/nutrition"
)

const SchemaVersion = 2

// Preferences stores user-level display and theme settings.
type Preferences struct {
	Locale     string               `json:"locale"`     // "en" or "zh"
	WeightUnit nutrition.WeightUnit `json:"weightUnit"` // "kg" or "lb"
	Theme      string               `json:"theme"`      // "light", "dark", or "system"
}

// DataFile is the full JSON document persisted atomically to disk.
type DataFile struct {
	Version     int                    `json:"version"`
	ActivePetID int                    `json:"activePetId"`
	NextID      int                    `json:"nextId"`
	Preferences Preferences            `json:"preferences"`
	Pets        []nutrition.PetProfile `json:"pets"`
	Foods       []nutrition.SavedFood  `json:"foods"`
	WeightLogs  []nutrition.WeightLog  `json:"weightLogs"`
	FeedingLogs []nutrition.FeedingLog `json:"feedingLogs"`
}

// Store manages thread-safe access and atomic JSON persistence.
type Store struct {
	mu   sync.Mutex
	path string
	data DataFile
}

// DefaultPath returns ~/.pet-calorie/data.json (or empty if home dir is unavailable).
func DefaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".pet-calorie", "data.json")
}

// Open loads or initializes the local JSON store at path.
// Passing an empty path creates an in-memory store (safe for WebAssembly or ephemeral tests).
func Open(path string) (*Store, error) {
	s := &Store{path: path}
	if path != "" {
		raw, err := os.ReadFile(path)
		if err == nil {
			var parsed DataFile
			if uErr := json.Unmarshal(raw, &parsed); uErr == nil && len(parsed.Pets) > 0 {
				s.data = normalizeData(parsed)
				return s, nil
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("read store: %w", err)
		}
	}

	s.data = defaultDataFile()
	if path != "" {
		if err := s.saveLocked(); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func normalizeData(d DataFile) DataFile {
	if d.Version == 0 {
		d.Version = SchemaVersion
	}
	if d.Preferences.Locale != "zh" {
		d.Preferences.Locale = "en"
	}
	if d.Preferences.WeightUnit != nutrition.WeightUnitLb {
		d.Preferences.WeightUnit = nutrition.WeightUnitKg
	}
	switch d.Preferences.Theme {
	case "light", "dark", "system":
	default:
		d.Preferences.Theme = "light"
	}
	maxID := d.NextID
	for _, p := range d.Pets {
		if p.ID >= maxID {
			maxID = p.ID + 1
		}
	}
	for _, f := range d.Foods {
		if f.ID >= maxID {
			maxID = f.ID + 1
		}
	}
	for _, w := range d.WeightLogs {
		if w.ID >= maxID {
			maxID = w.ID + 1
		}
	}
	for _, fl := range d.FeedingLogs {
		if fl.ID >= maxID {
			maxID = fl.ID + 1
		}
	}
	if maxID < 1 {
		maxID = 1
	}
	d.NextID = maxID

	foundActive := false
	for _, p := range d.Pets {
		if p.ID == d.ActivePetID {
			foundActive = true
			break
		}
	}
	if !foundActive && len(d.Pets) > 0 {
		d.ActivePetID = d.Pets[0].ID
	}
	return d
}

func defaultDataFile() DataFile {
	now := time.Now().UTC().Format(time.RFC3339)
	today := nutrition.TodayISO()
	ideal := 4.8
	bcs := 6
	startWt := 5.8
	startDate := nutrition.AddDays(today, -21)

	return DataFile{
		Version:     SchemaVersion,
		ActivePetID: 1,
		NextID:      10,
		Preferences: Preferences{
			Locale:     "en",
			WeightUnit: nutrition.WeightUnitKg,
			Theme:      "light",
		},
		Pets: []nutrition.PetProfile{
			{
				ID:                1,
				Species:           nutrition.SpeciesCat,
				Name:              "Mikan",
				WeightKg:          5.5,
				IdealWeightKg:     &ideal,
				BCSScore:          &bcs,
				BCSAssessedAt:     now,
				LifeStage:         nutrition.LifeStageAdultNeutered,
				Neutered:          true,
				Activity:          nutrition.ActivityLow,
				FeedingMode:       nutrition.FeedingModeDry,
				MixedDryRatio:     0.5,
				DietStartDate:     startDate,
				DietStartWeightKg: &startWt,
				OnboardingDone:    true,
				UpdatedAt:         now,
			},
		},
		Foods: []nutrition.SavedFood{
			{
				ID:        2,
				PetID:     1,
				Name:      "Indoor Adult Kibble",
				FoodType:  nutrition.FoodTypeDry,
				KcalPerKg: 3500,
				Macros: &nutrition.MacroPercents{
					Protein:  32,
					Fat:      14,
					Ash:      7.5,
					Fiber:    5,
					Moisture: 8,
				},
				CreatedAt: now,
			},
		},
		WeightLogs: []nutrition.WeightLog{
			{ID: 6, PetID: 1, Date: today, WeightKg: 5.5},
			{ID: 5, PetID: 1, Date: nutrition.AddDays(today, -7), WeightKg: 5.6},
			{ID: 4, PetID: 1, Date: nutrition.AddDays(today, -14), WeightKg: 5.72},
			{ID: 3, PetID: 1, Date: startDate, WeightKg: 5.8},
		},
		FeedingLogs: []nutrition.FeedingLog{},
	}
}

func (s *Store) saveLocked() error {
	if s.path == "" {
		return nil
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create store dir: %w", err)
	}
	payload, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal store: %w", err)
	}
	payload = append(payload, '\n')

	tmp, err := os.CreateTemp(dir, ".pet-calorie-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}
	if _, err := tmp.Write(payload); err != nil {
		cleanup()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpPath, s.path); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("rename temp file: %w", err)
	}
	return nil
}

// Path returns the backing JSON file path (empty for in-memory stores).
func (s *Store) Path() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.path
}

// Snapshot returns a copy of the entire DataFile.
func (s *Store) Snapshot() DataFile {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := s.data
	cp.Pets = append([]nutrition.PetProfile(nil), s.data.Pets...)
	cp.Foods = append([]nutrition.SavedFood(nil), s.data.Foods...)
	cp.WeightLogs = append([]nutrition.WeightLog(nil), s.data.WeightLogs...)
	cp.FeedingLogs = append([]nutrition.FeedingLog(nil), s.data.FeedingLogs...)
	return cp
}

// ActivePet returns the currently selected pet profile.
func (s *Store) ActivePet() nutrition.PetProfile {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.data.Pets {
		if p.ID == s.data.ActivePetID {
			return p
		}
	}
	return s.data.Pets[0]
}

// SetActivePet selects petID as the active pet.
func (s *Store) SetActivePet(petID int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.data.Pets {
		if p.ID == petID {
			s.data.ActivePetID = petID
			return s.saveLocked()
		}
	}
	return fmt.Errorf("pet %d not found", petID)
}

// AddPet inserts a new pet profile and makes it active.
func (s *Store) AddPet(p nutrition.PetProfile) (nutrition.PetProfile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if p.Species != nutrition.SpeciesDog {
		p.Species = nutrition.SpeciesCat
	}
	if p.Name == "" {
		p.Name = nutrition.DefaultPetName[p.Species]
	}
	if p.WeightKg <= 0 {
		p.WeightKg = nutrition.WeightRange[p.Species].DefaultKg
	}
	if p.LifeStage == "" {
		p.LifeStage = nutrition.LifeStageAdultNeutered
	}
	if p.Activity == "" {
		p.Activity = nutrition.ActivityLow
	}
	if p.FeedingMode == "" {
		p.FeedingMode = nutrition.FeedingModeDry
	}
	if p.MixedDryRatio <= 0 || p.MixedDryRatio > 1 {
		p.MixedDryRatio = 0.5
	}
	p.ID = s.data.NextID
	s.data.NextID++
	p.OnboardingDone = true
	p.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	s.data.Pets = append(s.data.Pets, p)
	s.data.ActivePetID = p.ID
	if err := s.saveLocked(); err != nil {
		return nutrition.PetProfile{}, err
	}
	return p, nil
}

// UpdatePet replaces an existing pet profile by ID.
func (s *Store) UpdatePet(p nutrition.PetProfile) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data.Pets {
		if s.data.Pets[i].ID == p.ID {
			p.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
			s.data.Pets[i] = p
			return s.saveLocked()
		}
	}
	return fmt.Errorf("pet %d not found", p.ID)
}

// DeletePet removes petID and all its foods, weight logs, and feeding logs.
// If no pets remain, a fresh default pet is created and returned.
func (s *Store) DeletePet(petID int) (nutrition.PetProfile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	remaining := make([]nutrition.PetProfile, 0, len(s.data.Pets))
	for _, p := range s.data.Pets {
		if p.ID != petID {
			remaining = append(remaining, p)
		}
	}
	foods := make([]nutrition.SavedFood, 0, len(s.data.Foods))
	for _, f := range s.data.Foods {
		if f.PetID != petID {
			foods = append(foods, f)
		}
	}
	wLogs := make([]nutrition.WeightLog, 0, len(s.data.WeightLogs))
	for _, w := range s.data.WeightLogs {
		if w.PetID != petID {
			wLogs = append(wLogs, w)
		}
	}
	fLogs := make([]nutrition.FeedingLog, 0, len(s.data.FeedingLogs))
	for _, fl := range s.data.FeedingLogs {
		if fl.PetID != petID {
			fLogs = append(fLogs, fl)
		}
	}

	s.data.Foods = foods
	s.data.WeightLogs = wLogs
	s.data.FeedingLogs = fLogs

	if len(remaining) == 0 {
		now := time.Now().UTC().Format(time.RFC3339)
		defWeight := nutrition.WeightRange[nutrition.SpeciesCat].DefaultKg
		ideal := defWeight
		fresh := nutrition.PetProfile{
			ID:             s.data.NextID,
			Species:        nutrition.SpeciesCat,
			Name:           nutrition.DefaultPetName[nutrition.SpeciesCat],
			WeightKg:       defWeight,
			IdealWeightKg:  &ideal,
			LifeStage:      nutrition.LifeStageAdultNeutered,
			Neutered:       true,
			Activity:       nutrition.ActivityLow,
			FeedingMode:    nutrition.FeedingModeDry,
			MixedDryRatio:  0.5,
			OnboardingDone: true,
			UpdatedAt:      now,
		}
		s.data.NextID++
		s.data.Pets = []nutrition.PetProfile{fresh}
		s.data.ActivePetID = fresh.ID
		return fresh, s.saveLocked()
	}

	s.data.Pets = remaining
	active := remaining[0]
	for _, p := range remaining {
		if p.ID == s.data.ActivePetID {
			active = p
			break
		}
	}
	s.data.ActivePetID = active.ID
	return active, s.saveLocked()
}

// FoodsForPet returns saved foods for petID sorted newest first.
func (s *Store) FoodsForPet(petID int) []nutrition.SavedFood {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []nutrition.SavedFood
	for _, f := range s.data.Foods {
		if f.PetID == petID {
			out = append(out, f)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt == out[j].CreatedAt {
			return out[i].ID > out[j].ID
		}
		return out[i].CreatedAt > out[j].CreatedAt
	})
	return out
}

// SaveFood adds a favorite food for f.PetID.
func (s *Store) SaveFood(f nutrition.SavedFood) (nutrition.SavedFood, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if f.KcalPerKg <= 0 {
		return nutrition.SavedFood{}, errors.New("kcalPerKg must be positive")
	}
	f.ID = s.data.NextID
	s.data.NextID++
	if f.CreatedAt == "" {
		f.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	s.data.Foods = append(s.data.Foods, f)
	if err := s.saveLocked(); err != nil {
		return nutrition.SavedFood{}, err
	}
	return f, nil
}

// DeleteFood deletes a saved food by ID.
func (s *Store) DeleteFood(foodID int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]nutrition.SavedFood, 0, len(s.data.Foods))
	for _, f := range s.data.Foods {
		if f.ID != foodID {
			out = append(out, f)
		}
	}
	s.data.Foods = out
	return s.saveLocked()
}

// WeightLogsForPet returns a pet's weight logs sorted newest date first.
func (s *Store) WeightLogsForPet(petID int) []nutrition.WeightLog {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []nutrition.WeightLog
	for _, w := range s.data.WeightLogs {
		if w.PetID == petID {
			out = append(out, w)
		}
	}
	return nutrition.SortWeightLogsDesc(out)
}

// UpsertWeightLog writes one entry per pet per day (overwriting an existing entry on the same date).
func (s *Store) UpsertWeightLog(petID int, date string, weightKg float64) (nutrition.WeightLog, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if weightKg <= 0 {
		return nutrition.WeightLog{}, errors.New("weight must be positive")
	}
	normDate := nutrition.NormalizeISODate(date)
	if _, err := nutrition.ParseISODate(normDate); err != nil {
		return nutrition.WeightLog{}, fmt.Errorf("invalid date %q: %w", date, err)
	}

	var saved nutrition.WeightLog
	replaced := false
	for i := range s.data.WeightLogs {
		if s.data.WeightLogs[i].PetID == petID && nutrition.NormalizeISODate(s.data.WeightLogs[i].Date) == normDate {
			s.data.WeightLogs[i].Date = normDate
			s.data.WeightLogs[i].WeightKg = weightKg
			saved = s.data.WeightLogs[i]
			replaced = true
			break
		}
	}
	if !replaced {
		saved = nutrition.WeightLog{
			ID:       s.data.NextID,
			PetID:    petID,
			Date:     normDate,
			WeightKg: weightKg,
		}
		s.data.NextID++
		s.data.WeightLogs = append(s.data.WeightLogs, saved)
	}

	// Keep pet's current weight synced when the latest weigh-in changes.
	var latest *nutrition.WeightLog
	for i := range s.data.WeightLogs {
		if s.data.WeightLogs[i].PetID == petID {
			if latest == nil || s.data.WeightLogs[i].Date > latest.Date {
				latest = &s.data.WeightLogs[i]
			}
		}
	}
	if latest != nil {
		for i := range s.data.Pets {
			if s.data.Pets[i].ID == petID {
				s.data.Pets[i].WeightKg = latest.WeightKg
				s.data.Pets[i].UpdatedAt = time.Now().UTC().Format(time.RFC3339)
				break
			}
		}
	}

	if err := s.saveLocked(); err != nil {
		return nutrition.WeightLog{}, err
	}
	return saved, nil
}

// EditWeightLog updates a weight log entry's date and weight, enforcing one-entry-per-day overwrite.
func (s *Store) EditWeightLog(logID int, date string, weightKg float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if weightKg <= 0 {
		return errors.New("weight must be positive")
	}
	normDate := nutrition.NormalizeISODate(date)
	if _, err := nutrition.ParseISODate(normDate); err != nil {
		return fmt.Errorf("invalid date %q: %w", date, err)
	}

	idx := -1
	for i := range s.data.WeightLogs {
		if s.data.WeightLogs[i].ID == logID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("weight log %d not found", logID)
	}
	petID := s.data.WeightLogs[idx].PetID
	s.data.WeightLogs[idx].Date = normDate
	s.data.WeightLogs[idx].WeightKg = weightKg

	// Deduplicate if another entry for the same pet already has normDate.
	dedup := make([]nutrition.WeightLog, 0, len(s.data.WeightLogs))
	for _, w := range s.data.WeightLogs {
		if w.ID != logID && w.PetID == petID && nutrition.NormalizeISODate(w.Date) == normDate {
			continue
		}
		dedup = append(dedup, w)
	}
	s.data.WeightLogs = dedup
	return s.saveLocked()
}

// DeleteWeightLog removes a weight log by ID.
func (s *Store) DeleteWeightLog(logID int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]nutrition.WeightLog, 0, len(s.data.WeightLogs))
	for _, w := range s.data.WeightLogs {
		if w.ID != logID {
			out = append(out, w)
		}
	}
	s.data.WeightLogs = out
	return s.saveLocked()
}

// FeedingLogsForPet returns a pet's feeding logs sorted newest date first.
func (s *Store) FeedingLogsForPet(petID int) []nutrition.FeedingLog {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []nutrition.FeedingLog
	for _, l := range s.data.FeedingLogs {
		if l.PetID == petID {
			out = append(out, l)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Date > out[j].Date
	})
	return out
}

// UpsertFeedingLog writes one feeding log per pet per day (overwriting same date).
func (s *Store) UpsertFeedingLog(petID int, date string, dryGrams, wetGrams *float64) (nutrition.FeedingLog, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	normDate := nutrition.NormalizeISODate(date)
	if _, err := nutrition.ParseISODate(normDate); err != nil {
		return nutrition.FeedingLog{}, fmt.Errorf("invalid date %q: %w", date, err)
	}

	for i := range s.data.FeedingLogs {
		if s.data.FeedingLogs[i].PetID == petID && nutrition.NormalizeISODate(s.data.FeedingLogs[i].Date) == normDate {
			s.data.FeedingLogs[i].DryGrams = dryGrams
			s.data.FeedingLogs[i].WetGrams = wetGrams
			return s.data.FeedingLogs[i], s.saveLocked()
		}
	}
	entry := nutrition.FeedingLog{
		ID:       s.data.NextID,
		PetID:    petID,
		Date:     normDate,
		DryGrams: dryGrams,
		WetGrams: wetGrams,
	}
	s.data.NextID++
	s.data.FeedingLogs = append(s.data.FeedingLogs, entry)
	return entry, s.saveLocked()
}

// UpdatePreferences persists locale, weight unit, and theme changes.
func (s *Store) UpdatePreferences(prefs Preferences) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if prefs.Locale != "zh" {
		prefs.Locale = "en"
	}
	if prefs.WeightUnit != nutrition.WeightUnitLb {
		prefs.WeightUnit = nutrition.WeightUnitKg
	}
	switch prefs.Theme {
	case "light", "dark", "system":
	default:
		prefs.Theme = "light"
	}
	s.data.Preferences = prefs
	return s.saveLocked()
}
