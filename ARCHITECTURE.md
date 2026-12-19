# Architecture — Pet Calorie v2.0.0

Pet Calorie is a cross-platform native desktop and WebAssembly application built on **Go 1.27.5**, the **NSGo v0.7.0** UI engine (`github.com/nsgo-dev/nsgo`), **`nsgo-ui`** (`github.com/nsgo-dev/nsgo-ui`), and **`base/plot`**, paired with a pure-Go veterinary nutrition engine, headless CLI, and dependency-free static product website.

## Package & Repository Layout

```text
pet-calorie/
├── main.go                 # CLI dispatcher + nsgo.Run(App) entrypoint (//go:generate genicon)
├── cli.go                  # Headless CLI (-summary, -calc, -export-md, -export-html, -data)
├── app.go                  # Root NSGo component, agent.Bridge, theme, header toolbar, 4 tabs, toast
├── state.go                # Reactive signal graph bridged to atomic store persistence
├── tab_profile.go          # Pet profile form, BCS 1-9 slider + guidance, agent.Confirm delete dialog
├── tab_calc.go             # Dry/wet/mixed calorie calculator, AAFCO macro reverse-calc, favorite foods
├── tab_diet.go             # 0.5-1%/wk diet plan, progress bar, daily feeding log, tips, MD/HTML export
├── tab_weight.go           # base/plot smooth weight curve, daily weigh-in overwrite, edit/delete history
├── app_test.go             # Headless nsgotest + nsgo-ui contract tests (PatternTabs, CheckAgentReady)
├── cli_test.go             # End-to-end CLI JSON and Markdown/HTML export tests
├── nsgo.yaml               # Multi-target bundle manifest (macOS arm64/x64, Windows, Linux, Web)
├── assets/
│   ├── logo.svg            # Vector source icon
│   ├── Icon.png            # 1024x1024 rasterized app icon
│   └── banner.png          # 1280x640 product overview banner
├── cmd/genicon/main.go     # SVG-to-PNG icon generator via nsgo/image/svg
├── internal/
│   ├── nutrition/          # Pure-Go veterinary domain core (zero UI dependencies)
│   │   ├── config.go       # PNA/AAHA/AAFCO coefficients, species bounds, domain types
│   │   ├── calculator.go   # RER, MER, AAFCO modified Atwater, mixed ratio, safe weight-loss band, kg/lb
│   │   ├── bcs.go          # WSAVA/Purina 1-9 BCS risk classification & diet readiness gate
│   │   ├── age.go          # Species month thresholds & life-stage mapping
│   │   ├── feeding.go      # Feeding mode derivation, food config checks, daily intake summary
│   │   ├── date.go         # Local ISO date math, Monday-first week keys, 6x7 month calendar grid
│   │   ├── weightlog.go    # Weight delta summary, previous-plan-week reference average, chart series
│   │   ├── plantips.go     # Prioritized contextual safety & adherence tips
│   │   ├── export.go       # Frozen plan snapshot + Markdown & A4 portrait printable HTML renderers
│   │   └── nutrition_test.go
│   ├── store/              # Thread-safe atomic local JSON persistence (~/.pet-calorie/data.json)
│   │   ├── store.go
│   │   └── store_test.go
│   └── i18n/               # Bilingual EN / ZH UI dictionary
│       └── i18n.go
├── website/                # Official static bilingual site (zero external CDN dependencies)
│   ├── index.html          # Bilingual EN/ZH landing page with OG tags & SoftwareApplication JSON-LD
│   ├── privacy.html        # Bilingual local-first privacy policy
│   ├── styles.css          # Warm light theme (#1f9d68 emerald, #d4882a amber), responsive layout
│   └── assets/             # Synced copies of banner.png and icon.png
├── docs/
│   └── SPEC.md             # Product specification, JSON schema, and scientific citations
├── .github/workflows/
│   ├── ci.yml              # Race tests, nsgo check, and nsgo test on push/PR
│   ├── release.yml         # Multi-target release builds & GitHub Releases publishing
│   └── pages.yml           # GitHub Pages deployment for website/
├── AGENTS.md               # Engineering rules & documentation index (CLAUDE.md symlinks here)
├── CHANGELOG.md            # Release history
├── README.md               # External English user guide
├── README.zh.md            # External Simplified Chinese user guide
└── llms.txt                # Compact repository index for AI tools
```

## Key Design Invariants

1. **Zero UI Coupling in Domain Core**: `internal/nutrition` contains every veterinary coefficient, formula, and export renderer as pure Go functions. Both the NSGo GUI and CLI invoke the exact same functions.
2. **Exact Veterinary Formulas**:
   - `RER = 70 × weightKg^0.75` (cats and dogs)
   - `MER = RER × lifeFactor[species][lifeStage] × activityMultiplier[activity]`
   - AAFCO modified Atwater: `NFE = max(0, 100 - protein - fat - ash - fiber - moisture)`, `kcal/100g = 3.5×protein + 8.5×fat + 3.5×NFE`, `kcal/kg = kcal/100g × 10`
   - Fixed safe weight-loss rate: `0.5–1.0%/week`, reference weight = start weight in week 1 and previous plan-week weigh-in average from week 2 onward, daily deficit = `(referenceWeight - targetWeight) × 7700 / 7`, daily target kcal = `MER - deficit`
3. **Atomic Local Persistence**: `internal/store` serializes all pets, favorite foods, daily weight logs (one entry per pet per day), daily feeding logs (one entry per pet per day), and preferences to `~/.pet-calorie/data.json` via write-to-temp + `fsync` + atomic `os.Rename`. On WebAssembly or when no path is given, it runs in memory.
4. **Agent-Ready Native UI**: `AppWithStore` installs `agent.New(cx)` before returning children, registers MCP tools where supported, groups controls in `agent.Section`s, keeps inactive `tabs.Panel`s mounted for cross-tab agent reveals, and guards destructive delete dialogs inside `agent.Confirm`.
5. **Native Smooth Plotting**: Weight trends render with `github.com/nsgo-dev/nsgo/base/plot` (`plot.CurveNatural` actual weight + shaded area, 0.5%/wk reference upper curve, ideal weight dashed line, dots, axes, grid, and pointer tooltip).
6. **Self-Contained Static Site**: `website/` contains pure semantic HTML, CSS, and minimal inline language-toggle JS with zero third-party CDNs or trackers, deployed directly to GitHub Pages by `.github/workflows/pages.yml`.

## Build, Test, and CLI Reference

Requires **Go 1.27.5+** (with Xcode on macOS for Apple bundles). Always prefix commands with `GOWORK=off`:

```sh
# Run the native app in hot-reload dev mode
GOWORK=off go tool nsgo dev

# Run all unit, persistence, CLI, cross-target, and headless UI contract tests
GOWORK=off go test -race ./...
GOWORK=off go tool nsgo check
GOWORK=off go tool nsgo test ./...

# Build a macOS arm64 desktop app bundle
GOWORK=off go tool nsgo build -target macos_arm64 -skip-installers macos

# Regenerate assets/Icon.png from assets/logo.svg
GOWORK=off go generate .
```

### Headless CLI Mode

```sh
# Quick calculation with AAFCO macros and 0.5-1%/wk weight-loss band (JSON)
GOWORK=off go run . -calc -species cat -weight 6 -ideal 5 -bcs 7 \
  -protein 30 -fat 15 -ash 8 -fiber 4 -moisture 10

# Summarize all persisted pets from ~/.pet-calorie/data.json
GOWORK=off go run . -summary

# Export printable fridge plans directly
GOWORK=off go run . -export-md plan.md -export-html plan.html -lang en
```
