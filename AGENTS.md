# Pet Calorie — Agent & Contributor Instructions

Pet Calorie (`github.com/EvilIrving/pet-calorie`) is a native cross-platform pet nutrition & safe weight-loss planner built with **Go 1.27.5**, **NSGo v0.7.0**, **`nsgo-ui`**, and **`base/plot`**.

## Repository & Documentation Map

Every retained document in the repository is reachable from this file (`CLAUDE.md` symlinks directly here):

- [`README.md`](README.md) & [`README.zh.md`](README.zh.md) — External, user-facing bilingual overview for cat and dog owners (strictly free of internal tech jargon, version/migration framing, and marketing buzzwords).
- [`ARCHITECTURE.md`](ARCHITECTURE.md) — Package layout, reactive architecture, design invariants, static website layout, build commands, and CLI reference.
- [`docs/SPEC.md`](docs/SPEC.md) — Product specification, local JSON schema, veterinary formula references (PNA, AAHA, AAFCO, APOP, WSAVA), and technical stack.
- [`CHANGELOG.md`](CHANGELOG.md) — Release history.
- [`llms.txt`](llms.txt) — Compact repository index for AI tools.
- `website/` (`website/index.html`, `website/privacy.html`, `website/styles.css`, `website/assets/`) — Dependency-free bilingual static product website deployed to GitHub Pages via `.github/workflows/pages.yml`.

## Two-Perspective Documentation Rule

Keep external surfaces (`README.md`, `README.zh.md`, `website/index.html`, `website/privacy.html`) written exclusively for cat and dog owners: never expose internal implementation details (`NSGo`, `nsgo-ui`, `base/plot`, `CurveNatural`, `agent.Bridge`, `MCP`, `nsgotest`, `WebAssembly`, `JSON store`, or version/migration framing) or marketing buzzwords on external pages. Keep architecture, package layout, and build/verification commands in `ARCHITECTURE.md`, `docs/SPEC.md`, `AGENTS.md`, `CHANGELOG.md`, and `llms.txt`.

## Core Engineering Rules

1. **Veterinary Formula Integrity**: Never hard-code nutrition coefficients inside UI files. Every formula and constant lives in `internal/nutrition/` (`config.go`, `calculator.go`, `bcs.go`, `feeding.go`, `weightlog.go`, `plantips.go`, `export.go`). Keep all internal storage and calculations in `kg`, `g`, and `kcal`; convert to `lb` only at the display/input boundary.
2. **Always Prefix Go Commands with `GOWORK=off`**:
   ```sh
   GOWORK=off go test -race ./...
   GOWORK=off go tool nsgo check
   GOWORK=off go tool nsgo test ./...
   GOWORK=off go tool nsgo build -target macos_arm64 -skip-installers macos
   ```
3. **NSGo & `nsgo-ui` Standards**:
   - Install `agent.New(cx, ...)` in the root component before returning children.
   - Use `nsgoui.*` wrappers (`Button`, `Input`, `Select`, `Slider`, `Switch`) and headless `pkg/*` components (`tabs`, `field`, `progress`, `toast`, `alertdialog`) instead of bare `ui.*` controls so every interactive control is keyboard-, screen-reader-, and agent-operable.
   - Keep destructive actions (`Delete Pet`, `Delete Weight Log`) inside `agent.Confirm` + `alertdialog.Root`.
   - Keep inactive `tabs.Panel`s mounted (`Lazy: false`) so agents can reveal controls across tabs.
   - Never call `signal.Get()` directly while constructing a static subtree — read signals inside reactive callbacks (`ContentFunc`, `StyleFunc`, `LabelFunc`, `Disabled`, `core.Show.When`, `core.Each`).
   - Use `github.com/nsgo-dev/nsgo/base/plot` (`CurveNatural`) for charts and `github.com/nsgo-dev/nsgo/icons/lucide` for icons.
   - Never add cgo; keep all targets (`macos_arm64`, `macos_x64`, `windows_x64`, `linux_x64`, `web`) pure Go.
4. **Testing Gate**: Every change to nutrition formulas, persistence, CLI, or UI must pass:
   - `GOWORK=off go test -race ./...`
   - `GOWORK=off go tool nsgo check`
   - `GOWORK=off go tool nsgo test ./...`
   including `contract.CheckPattern` and `contract.CheckAgentReady` in `app_test.go`.
5. **Icon & Website Asset Sync**: `assets/logo.svg` is the vector source. Regenerate `assets/Icon.png` via `GOWORK=off go generate .` whenever `assets/logo.svg` changes, and keep `website/assets/icon.png` and `website/assets/banner.png` synced with `assets/Icon.png` and `assets/banner.png`. Keep `website/` free of external CDN dependencies.
6. **Non-Veterinary Scope**: Pet Calorie provides home feeding estimation and weight tracking only; keep veterinary care notices intact across app UI, exports, READMEs, and `website/`, and never encourage aggressive weight loss (>1%/week) or omit high-BCS (7–9) veterinarian guidance.
