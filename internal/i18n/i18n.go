package i18n

// Dict holds localized UI strings for EN and ZH.
type Dict struct {
	AppTitle             string
	AppSubtitle          string
	TabProfile           string
	TabCalculator        string
	TabDietPlan          string
	TabWeightLog         string
	PetSelectorLabel     string
	AddPet               string
	ThemeToggle          string
	UnitToggle           string
	LangToggle           string
	Light                string
	Dark                 string
	Species              string
	Cat                  string
	Dog                  string
	PetName              string
	CurrentWeight        string
	TargetWeight         string
	LifeStage            string
	StageKitten          string
	StagePuppy           string
	StageAdultNeutered   string
	StageAdultIntact     string
	StageSenior          string
	Neutered             string
	ActivityLevel        string
	ActivityLow          string
	ActivityModerate     string
	ActivityHigh         string
	BCSScore             string
	SaveProfile          string
	ProfileSaved         string
	DeletePet            string
	DeletePetConfirm     string
	ConfirmDelete        string
	Cancel               string
	PetDeleted           string
	PetAdded             string
	FeedingMode          string
	ModeDry              string
	ModeWet              string
	ModeMixed            string
	DryCalorieRatio      string
	DirectDensity        string
	MacroReverseCalc     string
	DryKcalPerKg         string
	WetKcalPerKg         string
	ProteinPct           string
	FatPct               string
	AshPct               string
	FiberPct             string
	MoisturePct          string
	ApplyMacrosToDry     string
	ApplyMacrosToWet     string
	DailyEnergySummary   string
	RERLabel             string
	MERLabel             string
	DailyDryGrams        string
	DailyWetGrams        string
	FavoriteFoods        string
	FoodName             string
	FoodType             string
	SaveFavoriteFood     string
	FoodSaved            string
	ApplyFood            string
	DeleteFood           string
	NoFavoriteFoods      string
	DietPlanStatus       string
	StartDietPlan        string
	RestartDietPlan      string
	DietPlanStarted      string
	DietNeedsFoodAndBCS  string
	WeekTargetTitle      string
	FixedRateNote        string
	DailyCalorieRange    string
	DeficitRange         string
	TargetWeightBand     string
	OverallProgress      string
	TodayActualFeeding   string
	ActualDryGrams       string
	ActualWetGrams       string
	SaveActualFeeding    string
	FeedingLogged        string
	ExportSection        string
	ExportMarkdown       string
	ExportHTML           string
	ExportSaved          string
	PlanTipsTitle        string
	WeightTrendTitle     string
	WeightTrendEmpty     string
	LogWeightTitle       string
	DateLabel            string
	WeightLabel          string
	SaveWeightLog        string
	WeightLogged         string
	WeightHistoryTitle   string
	Edit                 string
	Delete               string
	DeleteLogConfirm     string
	LogDeleted           string
	LatestWeight         string
	DeltaFromPrev        string
	IdealWeightLine      string
	ActualWeightLine     string
	TargetRangeLine      string
	VetDisclaimer        string
	InvalidNumber        string
	InvalidDate          string
	DryMatterLabel       string
	NFEAsFedLabel        string
	NFEDryMatterLabel    string
	EstimatedDensity     string
	SameAsPlan           string
	DeltaVsPlan          string
}

var en = Dict{
	AppTitle:             "Pet Calorie",
	AppSubtitle:          "Veterinary RER/MER & Safe Weight-Loss Planner",
	TabProfile:           "Profile",
	TabCalculator:        "Calculator",
	TabDietPlan:          "Diet Plan",
	TabWeightLog:         "Weight Log",
	PetSelectorLabel:     "Active Pet",
	AddPet:               "New Pet",
	ThemeToggle:          "Theme",
	UnitToggle:           "Unit",
	LangToggle:           "Language",
	Light:                "Light",
	Dark:                 "Dark",
	Species:              "Species",
	Cat:                  "Cat",
	Dog:                  "Dog",
	PetName:              "Pet Name",
	CurrentWeight:        "Current Weight",
	TargetWeight:         "Target Weight",
	LifeStage:            "Life Stage",
	StageKitten:          "Kitten",
	StagePuppy:           "Puppy",
	StageAdultNeutered:   "Adult · Neutered",
	StageAdultIntact:     "Adult · Intact",
	StageSenior:          "Senior",
	Neutered:             "Neutered / Spayed",
	ActivityLevel:        "Activity Level",
	ActivityLow:          "Low",
	ActivityModerate:     "Moderate",
	ActivityHigh:         "High",
	BCSScore:             "BCS Body Condition Score (1–9)",
	SaveProfile:          "Save Profile",
	ProfileSaved:         "Pet profile saved",
	DeletePet:            "Delete Pet",
	DeletePetConfirm:     "Delete this pet and all associated foods, feeding logs, and weight logs?",
	ConfirmDelete:        "Delete",
	Cancel:               "Cancel",
	PetDeleted:           "Pet deleted",
	PetAdded:             "Added new pet",
	FeedingMode:          "Feeding Mode",
	ModeDry:              "Dry Food",
	ModeWet:              "Wet Food",
	ModeMixed:            "Mixed (Dry + Wet)",
	DryCalorieRatio:      "Dry Calorie Share",
	DirectDensity:        "Direct Energy Density (kcal/kg)",
	MacroReverseCalc:     "AAFCO Macro Reverse-Calculator (%)",
	DryKcalPerKg:         "Dry Food (kcal/kg)",
	WetKcalPerKg:         "Wet Food (kcal/kg)",
	ProteinPct:           "Protein %",
	FatPct:               "Fat %",
	AshPct:               "Ash %",
	FiberPct:             "Fiber %",
	MoisturePct:          "Moisture %",
	ApplyMacrosToDry:     "Use for Dry",
	ApplyMacrosToWet:     "Use for Wet",
	DailyEnergySummary:   "Daily Maintenance Allowance",
	RERLabel:             "RER (Resting)",
	MERLabel:             "MER (Maintenance)",
	DailyDryGrams:        "Dry Food",
	DailyWetGrams:        "Wet Food",
	FavoriteFoods:        "Favorite Foods",
	FoodName:             "Food Name",
	FoodType:             "Food Type",
	SaveFavoriteFood:     "Save Favorite Food",
	FoodSaved:            "Favorite food saved",
	ApplyFood:            "Apply",
	DeleteFood:           "Remove",
	NoFavoriteFoods:      "No saved foods yet. Enter kcal/kg or calculate from label macros above.",
	DietPlanStatus:       "Weight-Loss Plan",
	StartDietPlan:        "Start Diet Plan",
	RestartDietPlan:      "Restart Plan Today",
	DietPlanStarted:      "Diet plan started",
	DietNeedsFoodAndBCS:  "Requires BCS 6–9 and saved food kcal/kg for the active feeding mode.",
	WeekTargetTitle:      "Week %d Target",
	FixedRateNote:        "Fixed safe rate 0.5–1.0%/week",
	DailyCalorieRange:    "Daily Target",
	DeficitRange:         "Daily Deficit",
	TargetWeightBand:     "Target Weight Band",
	OverallProgress:      "Plan Progress",
	TodayActualFeeding:   "Today's Actual Feeding",
	ActualDryGrams:       "Actual Dry (g)",
	ActualWetGrams:       "Actual Wet (g)",
	SaveActualFeeding:    "Log Today's Feeding",
	FeedingLogged:        "Today's feeding logged",
	ExportSection:        "Printable Fridge Plan",
	ExportMarkdown:       "Export Markdown",
	ExportHTML:           "Export Printable HTML",
	ExportSaved:          "Plan exported to %s",
	PlanTipsTitle:        "Contextual Tips",
	WeightTrendTitle:     "Weight Trend & Target Curve",
	WeightTrendEmpty:     "Add at least one weigh-in to plot your pet's trend.",
	LogWeightTitle:       "Record Weigh-In (1 entry/day)",
	DateLabel:            "Date (YYYY-MM-DD)",
	WeightLabel:          "Weight",
	SaveWeightLog:        "Save Weigh-In",
	WeightLogged:         "Weigh-in saved",
	WeightHistoryTitle:   "Weight History",
	Edit:                 "Edit",
	Delete:               "Delete",
	DeleteLogConfirm:     "Delete the selected weight log entry?",
	LogDeleted:           "Weight log deleted",
	LatestWeight:         "Latest Weight",
	DeltaFromPrev:        "Since Last",
	IdealWeightLine:      "Ideal Target",
	ActualWeightLine:     "Actual Weight",
	TargetRangeLine:      "Safe 0.5–1%/wk Upper",
	VetDisclaimer:        "For home feeding estimates and weight logging only—not a substitute for veterinary diagnosis or care.",
	InvalidNumber:        "Please enter a valid positive number",
	InvalidDate:          "Please enter a valid YYYY-MM-DD date",
	DryMatterLabel:       "Dry Matter",
	NFEAsFedLabel:        "NFE (as-fed)",
	NFEDryMatterLabel:    "NFE (dry matter)",
	EstimatedDensity:     "AAFCO Estimate",
	SameAsPlan:           "On target",
	DeltaVsPlan:          "%+d kcal vs target",
}

var zh = Dict{
	AppTitle:             "宠物热量与减重",
	AppSubtitle:          "兽医口径 RER/MER 计算与安全减重计划",
	TabProfile:           "宠物档案",
	TabCalculator:        "热量计算",
	TabDietPlan:          "减重计划",
	TabWeightLog:         "体重记录",
	PetSelectorLabel:     "当前宠物",
	AddPet:               "新增宠物",
	ThemeToggle:          "外观主题",
	UnitToggle:           "体重单位",
	LangToggle:           "界面语言",
	Light:                "浅色",
	Dark:                 "深色",
	Species:              "物种",
	Cat:                  "猫",
	Dog:                  "狗",
	PetName:              "宠物名字",
	CurrentWeight:        "当前体重",
	TargetWeight:         "目标体重",
	LifeStage:            "生命阶段",
	StageKitten:          "幼猫",
	StagePuppy:           "幼犬",
	StageAdultNeutered:   "成年 · 已绝育",
	StageAdultIntact:     "成年 · 未绝育",
	StageSenior:          "老年",
	Neutered:             "已绝育",
	ActivityLevel:        "日常活动量",
	ActivityLow:          "低",
	ActivityModerate:     "中",
	ActivityHigh:         "高",
	BCSScore:             "BCS 体况评分（1–9）",
	SaveProfile:          "保存档案",
	ProfileSaved:         "宠物档案已保存",
	DeletePet:            "删除当前宠物",
	DeletePetConfirm:     "将删除当前宠物及其全部常用粮、喂食和体重记录，确定继续？",
	ConfirmDelete:        "确认删除",
	Cancel:               "取消",
	PetDeleted:           "宠物已删除",
	PetAdded:             "已新增宠物",
	FeedingMode:          "喂食模式",
	ModeDry:              "纯干粮",
	ModeWet:              "纯湿粮",
	ModeMixed:            "干湿混合",
	DryCalorieRatio:      "干粮热量占比",
	DirectDensity:        "直接输入热量密度（kcal/kg）",
	MacroReverseCalc:     "AAFCO 成分反算（%）",
	DryKcalPerKg:         "干粮热量密度 (kcal/kg)",
	WetKcalPerKg:         "湿粮热量密度 (kcal/kg)",
	ProteinPct:           "粗蛋白 %",
	FatPct:               "粗脂肪 %",
	AshPct:               "粗灰分 %",
	FiberPct:             "粗纤维 %",
	MoisturePct:          "水分 %",
	ApplyMacrosToDry:     "填入干粮",
	ApplyMacrosToWet:     "填入湿粮",
	DailyEnergySummary:   "每日维持热量与喂食量",
	RERLabel:             "静息能量 RER",
	MERLabel:             "维持能量 MER",
	DailyDryGrams:        "每日干粮",
	DailyWetGrams:        "每日湿粮",
	FavoriteFoods:        "常用食物",
	FoodName:             "食物名称",
	FoodType:             "食物类型",
	SaveFavoriteFood:     "保存为常用食物",
	FoodSaved:            "已保存常用食物",
	ApplyFood:            "应用",
	DeleteFood:           "删除",
	NoFavoriteFoods:      "暂无常用食物，可在上方填热量密度或成分反算后保存。",
	DietPlanStatus:       "减重计划",
	StartDietPlan:        "开始减重计划",
	RestartDietPlan:      "从今天重新开始",
	DietPlanStarted:      "减重计划已启动",
	DietNeedsFoodAndBCS:  "需记录 BCS 6–9 且保存当前喂食模式所需的食物热量密度。",
	WeekTargetTitle:      "第 %d 周目标",
	FixedRateNote:        "固定安全减重速率 0.5–1.0%/周",
	DailyCalorieRange:    "每日目标热量",
	DeficitRange:         "每日热量缺口",
	TargetWeightBand:     "本周目标体重区间",
	OverallProgress:      "计划总进度",
	TodayActualFeeding:   "今日实际喂食记录",
	ActualDryGrams:       "今日干粮 (g)",
	ActualWetGrams:       "今日湿粮 (g)",
	SaveActualFeeding:    "保存今日喂食",
	FeedingLogged:        "已记录今日喂食",
	ExportSection:        "冰箱执行表导出",
	ExportMarkdown:       "导出 Markdown",
	ExportHTML:           "导出可打印 HTML",
	ExportSaved:          "计划已导出至 %s",
	PlanTipsTitle:        "复盘与安全提示",
	WeightTrendTitle:     "体重趋势与目标曲线",
	WeightTrendEmpty:     "新增体重记录后即可绘制平滑趋势曲线。",
	LogWeightTitle:       "记录体重（每日 1 条，同日覆盖）",
	DateLabel:            "日期 (YYYY-MM-DD)",
	WeightLabel:          "体重",
	SaveWeightLog:        "保存体重记录",
	WeightLogged:         "体重记录已保存",
	WeightHistoryTitle:   "历史记录",
	Edit:                 "编辑",
	Delete:               "删除",
	DeleteLogConfirm:     "确定删除该条体重记录？",
	LogDeleted:           "体重记录已删除",
	LatestWeight:         "最新体重",
	DeltaFromPrev:        "较上次变化",
	IdealWeightLine:      "目标体重线",
	ActualWeightLine:     "实际体重",
	TargetRangeLine:      "0.5%/周 参考上限",
	VetDisclaimer:        "本工具仅用于家庭喂食估算与体重追踪，不替代兽医诊疗。",
	InvalidNumber:        "请输入有效的正数",
	InvalidDate:          "请输入 YYYY-MM-DD 格式的有效日期",
	DryMatterLabel:       "干物质",
	NFEAsFedLabel:        "无氮浸出物 NFE",
	NFEDryMatterLabel:    "干物 NFE",
	EstimatedDensity:     "AAFCO 估算",
	SameAsPlan:           "与计划持平",
	DeltaVsPlan:          "较计划 %+d kcal",
}

// Get returns the localization dictionary for "en" or "zh".
func Get(lang string) Dict {
	if lang == "zh" {
		return zh
	}
	return en
}
