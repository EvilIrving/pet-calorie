<p align="center">
  <img src="assets/banner.png" alt="Pet Calorie" width="100%">
</p>

# Pet Calorie

**English** · [简体中文](README.zh.md) · [Website](https://evilirving.github.io/pet-calorie/) · [Download](https://github.com/EvilIrving/pet-calorie/releases/latest)

An offline-first feeding calculator and gentle weight-loss planner for cats and dogs on macOS, Windows, Linux, and the web.

> **Veterinary Care Notice**: Pet Calorie provides home feeding estimates and weight logging only and is not a substitute for veterinary diagnosis or care. For pets with a Body Condition Score of 7 to 9, existing medical conditions, kittens or puppies, pregnant or nursing pets, or strict calorie restriction, follow your veterinarian's guidance.

## What You Can Do

| Area | Details |
|------|---------|
| **Pet Profile** | Manage multiple cats and dogs in one place with current and target weight (`kg` or `lb`), life stage, neuter status, daily activity level, and 1–9 Body Condition Score (BCS) |
| **Calorie Calculator** | Calculate daily grams for dry food, wet food, or a dry-and-wet mix; enter `kcal/kg` directly or calculate from food bag nutrition labels (protein, fat, ash, fiber, moisture); save favorite foods per pet |
| **Diet Plan** | Follow a steady **0.5–1.0% per week** weight-loss plan with weekly target weight ranges, daily dry and wet gram portions, daily feeding check-ins, contextual reminders, and printable **A4 fridge charts** or Markdown summaries |
| **Weight Log** | Log daily weigh-ins and view a smooth weight trend chart with weekly reference and target lines; re-logging the same day updates cleanly, and past entries stay editable or removable |
| **Local and Private** | Switch between English and Simplified Chinese, `kg` and `lb`, and Light or Dark themes at any time; all records stay privately on your device with no account required |

## Veterinary Formulas

All daily calorie and weight-loss estimates follow published veterinary nutrition guidelines from PNA, AAHA, AAFCO, APOP, and WSAVA:

- **Resting Energy Requirement (RER)**: `70 × weight (kg)^0.75` (cats and dogs)
- **Maintenance Energy Requirement (MER)**: `RER × life stage factor × activity multiplier`
  - Cat factors: kitten `2.0`, neutered adult `1.2`, intact adult `1.4`, senior `1.1`
  - Dog factors: puppy `2.0`, neutered adult `1.6`, intact adult `1.8`, senior `1.4`
  - Activity multipliers: low `1.0`, moderate `1.2`, high `1.4`
- **Food Bag Label Reverse-Calculation (AAFCO)**: `NFE = max(0, 100 - protein - fat - ash - fiber - moisture)`, `kcal/100g = 3.5 × protein + 8.5 × fat + 3.5 × NFE`, `kcal/kg = kcal/100g × 10`
- **Gentle Weight-Loss Rate**: Fixed `0.5–1.0%` of body weight per week (`7,700 kcal/kg` deficit conversion); Week 1 references starting weight, and Week 2 onward references the previous plan week's average weigh-in

## Download

Get the latest desktop packages for macOS, Windows, and Linux from [GitHub Releases](https://github.com/EvilIrving/pet-calorie/releases/latest), or visit the [Pet Calorie website](https://evilirving.github.io/pet-calorie/) for a full overview and privacy policy.

## Build from Source

Developers looking for the project structure, build steps, CLI usage, and scientific references can read [`ARCHITECTURE.md`](ARCHITECTURE.md) and [`docs/SPEC.md`](docs/SPEC.md). Released under the [MIT License](LICENSE).
