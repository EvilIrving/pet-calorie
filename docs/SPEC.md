# Pet Calorie v2.0.0 产品与计算规范

## 产品方案

### 信息架构

```text
App (NSGo v0.7.0 + nsgo-ui)
├── 顶部工具栏（Toolbar）
│   ├── 宠物切换器（下拉选择所有宠物：物种图标 + 名字 + 当前体重）
│   ├── 新增宠物按钮（创建新宠物并自动切换）
│   ├── 体重单位切换（kg / lb，持久化至本地配置）
│   ├── 界面语言切换（EN / 中文，持久化至本地配置）
│   └── 外观主题切换（浅色 / 深色，通过 Scope.SetAppearance 驱动原生外观）
│
├── Tab 1：宠物档案（Profile）
│   ├── 实时 RER / MER / 当前体重概览卡片
│   ├── 物种（猫 / 狗）、名字、当前体重、目标体重、生命阶段、绝育开关、日常活动量
│   ├── BCS 体况评分（1–9 滑动选择，实时显示风险等级、一行解释与一行动作建议）
│   └── 保存档案与「删除当前宠物」（包裹于 agent.Confirm + alertdialog，级联清空该宠物的食物、喂食与体重记录；删除最后一只宠物时自动创建默认档案）
│
├── Tab 2：热量计算（Calculator）
│   ├── 每日维持热量 MER 与干/湿粮可喂克数实时结果卡
│   ├── 喂食模式（纯干粮 / 纯湿粮 / 干湿混合）与干湿热量占比滑块
│   ├── 直接填入干/湿粮热量密度（kcal/kg）
│   ├── AAFCO 成分反算（粗蛋白 / 粗脂肪 / 粗灰分 / 粗纤维 / 水分 → 干物质、NFE、kcal/100g、kcal/kg，可直接填入干粮或湿粮）
│   └── 常用食物列表（按当前宠物隔离，支持保存、直接应用与删除）
│
├── Tab 3：减重计划（Diet Plan）
│   ├── 开始/重启减重计划：需已记录 BCS 6–9 且已保存当前喂食模式所需的热量密度；不满足时禁用并内联提示
│   ├── 周目标卡片：第 N 周目标 + 翡翠绿语义总进度条（pkg/progress）+ 固定 0.5–1.0%/周速率
│   ├── 每日目标热量区间（MER 扣除缺口）、每日缺口区间、本周目标体重区间（固定保留 2 位小数）
│   ├── 每日干粮 / 湿粮建议克数（未配置项显示「—」而非 0）
│   ├── 今日实际喂食记录（干粮 g / 湿粮 g，实时对比计划热量差值）
│   ├── 上下文复盘与安全短提示（BCS 高风险、连续下降过快、趋势停滞、超 10 天未称重、今日未记录喂食）
│   └── 冰箱执行表导出：生成独立排版的 Markdown 与 A4 纵向可打印 HTML（含 14 天打卡表与每周体重目标表）
│
└── Tab 4：体重记录（Weight Log）
    ├── 最新体重与较上次变化摘要
    ├── 原生圆润曲线图（base/plot CurveNatural）：实际体重曲线与阴影面积、0.5%/周参考上限虚线、理想体重虚线、数据圆点与悬停提示
    ├── 体重录入表单（日期 YYYY-MM-DD + 当前单位体重）：同一日期仅保留一条，再次保存即覆盖并同步最新体重
    └── 历史记录列表：单条支持编辑或删除（删除操作包裹于 agent.Confirm + alertdialog）
```

### 多宠物管理、语言与单位

- 支持在一个实例中管理多只宠物（猫 / 狗），`foods`、`weightLogs`、`feedingLogs` 均通过 `petId` 严格隔离。
- 支持英文与中文双语切换，所有界面文案、提示、BCS 解释与导出计划均走 `internal/i18n` 与 `internal/nutrition` 统一口径。
- 体重单位支持 `kg` / `lb`（`1 kg = 2.2046226218 lb`），本地持久化与全部内部计算统一使用 `kg`、`g`、`kcal`，仅在展示与输入边界换算。

### BCS 目标合理性与坚持性短提示

- BCS 4–5 为理想范围；BCS 6 为轻度超重；BCS 7–9 为高风险减重范围；BCS 1–3 为偏瘦或营养风险范围。
- 启动减重计划要求 `BCS > 5`（6–9）且当前喂食模式的热量密度已配置。
- 对 BCS 7–9、下降偏快（连续两段周降幅 > 1%）、趋势停滞（近 14 天连续记录喂食且最新体重未降）、超过 10 天未称重、今日未记录喂食，均在相关卡片内展示简短上下文提示，不推送打扰性系统通知。

---

## 数据模型与持久化

### 本地原子 JSON 存储（`internal/store`）

原生桌面端默认持久化至 `~/.pet-calorie/data.json`（WebAssembly 或未指定路径时自动回退内存存储），写入走临时文件 + `fsync` + 原子 `rename`，杜绝半写损坏：

```json
{
  "version": 2,
  "activePetId": 1,
  "nextId": 10,
  "preferences": { "locale": "en", "weightUnit": "kg", "theme": "light" },
  "pets": [ ... ],
  "foods": [ ... ],
  "weightLogs": [ ... ],
  "feedingLogs": [ ... ]
}
```

- `weightLogs` 与 `feedingLogs` 均按 `(petId, date)` 唯一约束，同日再次记录自动覆盖。
- 删除宠物时事务级联清除该宠物的全部 `foods`、`weightLogs` 与 `feedingLogs`。

---

## 计算逻辑（纯 Go 权威实现：`internal/nutrition/`）

### 科学依据与产品口径

本项目仅提供家庭喂食估算与体重追踪，不替代兽医诊疗。对 BCS ≥ 7/9、已有疾病、幼龄/妊娠/哺乳、明显厌食或需喂到 RER 以下的宠物，界面提示先与兽医确认目标与热量。

| 来源 | 本项目采用方式 |
|------|----------------|
| [Pet Nutrition Alliance: Calculating Calories Based on Pet Needs](https://petnutritionalliance.org/wp-content/uploads/2023/03/MER.RER_.PNA_.pdf) | 使用 `RER = 70 × BWkg^0.75`；MER 用 `RER × 生命阶段系数 × 活动系数`，作为起始估算并结合 BCS 与体重趋势复评。 |
| [Pet Nutrition Alliance Calorie Calculator](https://petnutritionalliance.org/resources/calorie-calculator/) | 减重按理想/目标体重与 BCS 评估；每周目标统一采用固定 0.5–1.0% 安全区间。 |
| [AAHA 2021 Nutrition and Weight Management Guidelines](https://www.aaha.org/wp-content/uploads/2021/06/new-2021-aaha-nutrition-and-weight-management-guidelines-with-ref.pdf) | 结合 BW、BCS、活动与饮食史持续复评，显著限热时提示兽医评估。 |
| [AAFCO Calorie Content](https://www.aafco.org/resources/startups/calorie-content/) | 成分反算使用宠物食品修正 Atwater：`NFE = max(0, 100 - 蛋白 - 脂肪 - 灰分 - 纤维 - 水分)`，`ME kcal/kg = [(3.5×蛋白) + (8.5×脂肪) + (3.5×NFE)] × 10`。 |
| [APOP Veterinary RER/MER Calculator](https://www.petobesityprevention.org/veterinary-der-calculator-1) | 作为 RER/MER 公式一致性的交叉参考。 |

### 核心系数（`internal/nutrition/config.go`）

- **RER (kcal/day)**：`70 × weightKg^0.75`（猫狗通用）
- **MER (kcal/day)**：`RER × LifeFactor[species][lifeStage] × ActivityMultiplier[activity]`
  - 猫 `LifeFactor`：`kitten: 2.0`、`adult_neutered: 1.2`、`adult_intact: 1.4`、`senior: 1.1`
  - 狗 `LifeFactor`：`kitten: 2.0`、`adult_neutered: 1.6`、`adult_intact: 1.8`、`senior: 1.4`
  - `ActivityMultiplier`：`low: 1.0`、`moderate: 1.2`、`high: 1.4`
- **Atwater 修正系数 (kcal/g)**：`protein: 3.5`、`fat: 8.5`、`nfe: 3.5`
- **固定减重速率**：猫狗均为 `0.5%–1.0%/周`（`min: 0.005`, `max: 0.01`）
- **热量缺口折算**：`7700 kcal/kg`
  - 第 1 周以起始体重为参考；第 2 周起以上一计划周称重均值为参考（无记录则回退起始体重）
  - 每日热量缺口区间：`((参考体重 - 本周目标体重) × 7700) / 7`
  - 每日目标热量区间：`MER - 每日热量缺口`（喂食克数建议取区间上限以避免过度激进限热）

---

## 技术选型

| 层次 | 选型 |
|------|------|
| 语言与运行时 | Go 1.27.5（纯 Go，零 cgo） |
| 跨平台原生 UI 引擎 | NSGo v0.7.0 (`github.com/nsgo-dev/nsgo`) |
| 组件库与 Agent 桥接 | `nsgo-ui` (`agent`, `tabs`, `field`, `progress`, `toast`, `alertdialog`, `nsgoui`, `contract`) |
| 原生图表 | `github.com/nsgo-dev/nsgo/base/plot` (`CurveNatural`) |
| 矢量图标 | `github.com/nsgo-dev/nsgo/icons/lucide` |
| 本地持久化 | `internal/store`（原子写入 `~/.pet-calorie/data.json`） |
| 官网静态站点 | `website/`（纯静态双语 HTML/CSS，无外部 CDN，由 `.github/workflows/pages.yml` 部署至 GitHub Pages） |
| 目标平台 | `macos_arm64`, `macos_x64`, `windows_x64`, `linux_x64`, `web` |
| 测试与验证 | `go test -race ./...`、`go tool nsgo check`、`go tool nsgo test ./...` |
