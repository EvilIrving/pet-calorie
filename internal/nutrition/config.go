package nutrition

// Species identifies supported companion animal species.
type Species string

const (
	SpeciesCat Species = "cat"
	SpeciesDog Species = "dog"
)

// LifeStage maps to PNA / AAHA maintenance energy multiplier categories.
type LifeStage string

const (
	LifeStageKitten        LifeStage = "kitten"
	LifeStageAdultNeutered LifeStage = "adult_neutered"
	LifeStageAdultIntact   LifeStage = "adult_intact"
	LifeStageSenior        LifeStage = "senior"
)

// AgeBand classifies a pet's age along the three-zone life curve.
type AgeBand string

const (
	AgeBandKitten AgeBand = "kitten"
	AgeBandAdult  AgeBand = "adult"
	AgeBandSenior AgeBand = "senior"
)

// ActivityLevel classifies daily exercise intensity.
type ActivityLevel string

const (
	ActivityLow      ActivityLevel = "low"
	ActivityModerate ActivityLevel = "moderate"
	ActivityHigh     ActivityLevel = "high"
)

// FoodType distinguishes dry kibble from wet/canned food.
type FoodType string

const (
	FoodTypeDry FoodType = "dry"
	FoodTypeWet FoodType = "wet"
)

// FeedingMode describes the active daily diet format.
type FeedingMode string

const (
	FeedingModeNone  FeedingMode = "none"
	FeedingModeDry   FeedingMode = "dry"
	FeedingModeWet   FeedingMode = "wet"
	FeedingModeMixed FeedingMode = "mixed"
)

// WeightUnit controls display conversion while internal storage remains kg.
type WeightUnit string

const (
	WeightUnitKg WeightUnit = "kg"
	WeightUnitLb WeightUnit = "lb"
)

// KgToLb is the exact conversion factor from kilograms to pounds.
const KgToLb = 2.2046226218

// AtwaterCoefficients are the AAFCO modified Atwater factors (kcal/g as-fed).
var AtwaterCoefficients = struct {
	Protein float64
	Fat     float64
	NFE     float64
}{
	Protein: 3.5,
	Fat:     8.5,
	NFE:     3.5,
}

// LifeFactor maps species and life stage to PNA MER multipliers (× RER).
var LifeFactor = map[Species]map[LifeStage]float64{
	SpeciesCat: {
		LifeStageKitten:        2.0,
		LifeStageAdultNeutered: 1.2,
		LifeStageAdultIntact:   1.4,
		LifeStageSenior:        1.1,
	},
	SpeciesDog: {
		LifeStageKitten:        2.0,
		LifeStageAdultNeutered: 1.6,
		LifeStageAdultIntact:   1.8,
		LifeStageSenior:        1.4,
	},
}

// ActivityMultiplier scales MER for daily activity level.
var ActivityMultiplier = map[ActivityLevel]float64{
	ActivityLow:      1.0,
	ActivityModerate: 1.2,
	ActivityHigh:     1.4,
}

// RateRange defines the fixed safe weekly weight-loss rate band (fraction of body weight).
type RateRange struct {
	Min float64
	Max float64
}

// SafeWeightLossRate defines the fixed 0.5–1.0%/week target band for cats and dogs.
var SafeWeightLossRate = map[Species]RateRange{
	SpeciesCat: {Min: 0.005, Max: 0.01},
	SpeciesDog: {Min: 0.005, Max: 0.01},
}

// WeightLossEnergyKcalPerKg converts weekly kg loss into estimated daily kcal deficit.
const WeightLossEnergyKcalPerKg = 7700.0

const (
	DefaultDryKcalPerKg = 3500.0
	DefaultWetKcalPerKg = 900.0
)

// EnergyDensityBounds sets valid slider/input bounds for food kcal/kg.
var EnergyDensityBounds = struct {
	Min  float64
	Max  float64
	Step float64
}{
	Min:  500,
	Max:  6000,
	Step: 50,
}

// WeightBounds defines sensible kg ranges and default values per species.
type WeightBounds struct {
	Min       float64
	Max       float64
	DefaultKg float64
}

var WeightRange = map[Species]WeightBounds{
	SpeciesCat: {Min: 1, Max: 20, DefaultKg: 4.2},
	SpeciesDog: {Min: 1, Max: 80, DefaultKg: 12.0},
}

// AgeBounds defines month thresholds for kitten/adult/senior transitions.
type AgeBounds struct {
	MinMonths         int
	MaxMonths         int
	KittenEndMonths   int
	SeniorStartMonths int
}

var PetAgeConfig = map[Species]AgeBounds{
	SpeciesCat: {
		MinMonths:         2,
		MaxMonths:         240,
		KittenEndMonths:   12,
		SeniorStartMonths: 84,
	},
	SpeciesDog: {
		MinMonths:         2,
		MaxMonths:         180,
		KittenEndMonths:   12,
		SeniorStartMonths: 96,
	},
}

var DefaultPetName = map[Species]string{
	SpeciesCat: "Mikan",
	SpeciesDog: "Lucky",
}

// PetProfile represents a persisted companion animal profile.
type PetProfile struct {
	ID                int           `json:"id"`
	Species           Species       `json:"species"`
	Name              string        `json:"name"`
	WeightKg          float64       `json:"weightKg"`
	IdealWeightKg     *float64      `json:"idealWeightKg"`
	BCSScore          *int          `json:"bcsScore"`
	BCSAssessedAt     string        `json:"bcsAssessedAt,omitempty"`
	LifeStage         LifeStage     `json:"lifeStage"`
	Neutered          bool          `json:"neutered"`
	Activity          ActivityLevel `json:"activity"`
	FeedingMode       FeedingMode   `json:"feedingMode"`
	MixedDryRatio     float64       `json:"mixedDryRatio"`
	DietStartDate     string        `json:"dietStartDate,omitempty"`
	DietStartWeightKg *float64      `json:"dietStartWeightKg"`
	OnboardingDone    bool          `json:"onboardingDone"`
	UpdatedAt         string        `json:"updatedAt"`
}

// MacroPercents holds guaranteed analysis percentages on an as-fed label basis.
type MacroPercents struct {
	Protein  float64 `json:"protein"`
	Fat      float64 `json:"fat"`
	Ash      float64 `json:"ash"`
	Fiber    float64 `json:"fiber"`
	Moisture float64 `json:"moisture"`
}

// SavedFood stores a pet's favorite food density and optional macro breakdown.
type SavedFood struct {
	ID        int            `json:"id"`
	PetID     int            `json:"petId"`
	Name      string         `json:"name"`
	FoodType  FoodType       `json:"foodType"`
	KcalPerKg float64        `json:"kcalPerKg"`
	Macros    *MacroPercents `json:"macros,omitempty"`
	CreatedAt string         `json:"createdAt"`
}

// WeightLog stores one daily weigh-in for a pet (YYYY-MM-DD, kg).
type WeightLog struct {
	ID       int     `json:"id"`
	PetID    int     `json:"petId"`
	Date     string  `json:"date"`
	WeightKg float64 `json:"weightKg"`
}

// FeedingLog stores actual daily dry/wet grams fed to a pet.
type FeedingLog struct {
	ID       int      `json:"id"`
	PetID    int      `json:"petId"`
	Date     string   `json:"date"`
	DryGrams *float64 `json:"dryGrams,omitempty"`
	WetGrams *float64 `json:"wetGrams,omitempty"`
}
