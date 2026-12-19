# Changelog

All notable changes to Pet Calorie are documented in this file.

## [2.0.0] - 2026-12-19

### Added
- **NSGo v0.7.0 Native Cross-Platform Application**: Pure-Go native UI targeting macOS (`macos_arm64`, `macos_x64`), Windows (`windows_x64`), Linux (`linux_x64`), and WebAssembly (`web`) configured in `nsgo.yaml`.
- **Pure-Go Veterinary Nutrition Core (`internal/nutrition`)**: Complete RER/MER formulas, cat & dog life-stage/activity factors, AAFCO modified Atwater macro reverse-calculator, mixed dry/wet calorie split, WSAVA/Purina 1–9 BCS risk assessment, fixed 0.5–1.0%/week diet schedule, previous-week reference weight logic, contextual adherence tips, `kg`/`lb` unit conversion, and Markdown + printable A4 HTML plan export with unit test coverage.
- **Atomic Local JSON Persistence (`internal/store`)**: Stores multiple pets, favorite foods, daily weight logs (one entry per day with overwrite/edit/delete), daily feeding logs, and UI preferences atomically in `~/.pet-calorie/data.json` (with in-memory fallback on WebAssembly).
- **Agent-Ready `nsgo-ui` Interface**: Built with `agent.New`, `agent.Section`, `agent.Confirm` + `alertdialog`, `pkg/tabs` (Profile / Calculator / Diet Plan / Weight Log), `nsgoui.Input/Select/Slider/Switch/Button`, `pkg/field`, `pkg/progress`, `pkg/toast`, Lucide icons, EN/ZH toggle, `kg`/`lb` toggle, and Light/Dark appearance toggle.
- **Smooth Native Weight Trend Chart (`base/plot`)**: Renders actual weigh-in smooth curves (`CurveNatural`), shaded area, 0.5%/week reference upper curve, ideal weight dashed line, data dots, axes, grid, and interactive hover tooltips.
- **Headless CLI Mode**: Added `-summary`, `-calc`, `-export-md`, `-export-html`, and `-data` flags for scripting and automation.
- **Official Static Website & GitHub Pages Workflow**: Added bilingual (`EN`/`简体中文`) static product site in `website/` (`index.html`, `privacy.html`, `styles.css`, `assets/`) with zero external CDN dependencies and automated GitHub Pages deployment via `.github/workflows/pages.yml`.
- **Contract & Race Testing + CI/Release**: Added `nsgotest` + `contract.CheckPattern` + `contract.CheckAgentReady` tests and GitHub Actions workflows (`.github/workflows/ci.yml`, `.github/workflows/release.yml`) using `nsgo-dev/setup-nsgo@v1`.
