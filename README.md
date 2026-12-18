<p align="center">
  <img src="assets/hero.jpg" alt="wardrobe — Interactive Avatar TUI & Sprite CLI" width="100%" />
</p>

<h1 align="center">wardrobe</h1>

<p align="center">
  <strong>Interactive Bubble Tea TUI &amp; Unix-composable Go CLI for styling avatar outfits, previewing 3D reference avatars in TrueColor, saving presets, and exporting crisp PNG/SVG sprites &amp; JSON manifests.</strong>
</p>

<p align="center">
  <a href="https://github.com/standard-librarian/wardrobe/actions/workflows/ci.yml"><img src="https://github.com/standard-librarian/wardrobe/actions/workflows/ci.yml/badge.svg" alt="CI Status" /></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.24%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.24+" /></a>
  <a href="https://pkg.go.dev/github.com/standard-librarian/wardrobe"><img src="https://pkg.go.dev/badge/github.com/standard-librarian/wardrobe.svg" alt="Go Reference" /></a>
  <a href="https://github.com/standard-librarian/wardrobe/releases"><img src="https://img.shields.io/github/v/release/standard-librarian/wardrobe?include_prereleases&color=10B981" alt="Release" /></a>
  <img src="https://img.shields.io/badge/TUI-Bubble%20Tea-EC4899" alt="Built with Bubble Tea" />
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-F59E0B.svg" alt="MIT License" /></a>
</p>

<p align="center">
  <a href="#features">Features</a> •
  <a href="#installation">Installation</a> •
  <a href="#quick-start">Quick Start</a> •
  <a href="#3d-reference-avatars">3D Avatars</a> •
  <a href="#cli-reference">CLI Reference</a> •
  <a href="#configuration--storage-layout">Configuration</a>
</p>

<p align="center">
  Part of the composable geo CLI suite:
  <a href="https://github.com/standard-librarian/geotrack">geotrack</a> •
  <a href="https://github.com/standard-librarian/mapshot">mapshot</a> •
  <strong>wardrobe</strong>
</p>

---

## Interactive Bubble Tea TUI

Run `wardrobe` in any terminal to launch the **Wardrobe Studio** — browse 7 modular slots with live color swatches, real-time terminal avatar preview, preset cycling, randomization, and one-key PNG sprite export:

<p align="center">
  <img src="assets/tui-preview.svg" alt="Wardrobe Studio Bubble Tea interactive TUI preview" width="92%" />
</p>

### Built-in Starter Presets (Real Sprite Exports)

Out of the box, `wardrobe` ships with a curated starter catalog (36+ items across `base`, `hair`, `top`, `bottom`, `shoes`, `accessory`, and `background`) and 3 ready-to-export presets rendered with its zero-dependency Go sprite engine:

<table>
  <tr>
    <td align="center" width="33%">
      <img src="assets/preset-casual.png" alt="casual preset sprite" width="160" /><br/>
      <strong><code>casual</code></strong><br/>
      <sub>Navy Hoodie • Indigo Jeans • Sunglasses • Ocean</sub>
    </td>
    <td align="center" width="33%">
      <img src="assets/preset-runner.png" alt="runner preset sprite" width="160" /><br/>
      <strong><code>runner</code></strong><br/>
      <sub>Cyan Runner Tee • Black Shorts • Navy Cap • Forest</sub>
    </td>
    <td align="center" width="33%">
      <img src="assets/preset-urban.png" alt="urban preset sprite" width="160" /><br/>
      <strong><code>urban</code></strong><br/>
      <sub>Black Tech Jacket • Joggers • Headphones • Midnight</sub>
    </td>
  </tr>
</table>

## Features

- **7-slot modular catalog** — Manage `base`, `hair`, `top`, `bottom`, `shoes`, `accessory`, and `background` in `~/.config/wardrobe/items.json`. Add custom garments or custom PNG/JPEG overlays via `wardrobe add`.
- **Interactive Bubble Tea TUI** — Smooth keyboard-driven studio (`↑/↓` or `j/k` for slots, `←/→` or `h/l` for items, `p` presets, `r` randomize, `s` save preset, `e` export PNG).
- **Scriptable, Unix-composable CLI** — Compose outfits via flags (`wardrobe wear`), inspect catalogs (`wardrobe list --json`), and print ONLY the exported sprite path on `wardrobe export <preset>` so `$(wardrobe export casual)` drops straight into shell pipelines.
- **Zero-dependency PNG &amp; SVG renderer** — Renders crisp, anti-aliased sprites at any `--size` (default `256×256`) plus structured JSON manifests natively consumed by [`mapshot --avatar`](https://github.com/standard-librarian/mapshot).
- **3D Reference Avatar Support & Per-Outfit Cache** — Link a reference 3D avatar (`--ref avatar.png` or `wardrobe avatar set-ref`) with deterministic per-outfit+reference SHA-256 caching. Supports **two 100% Google-ToS-compliant paths**: (1) subscription-safe `wardrobe avatar prompt` + `wardrobe avatar import` for Gemini/Antigravity UI users, and (2) official `GEMINI_API_KEY` generation (`generativelanguage.googleapis.com`).
- **True-Aspect Half-Block TUI Preview** — Renders cached 3D avatar PNGs (and 2D sprite fallbacks) using 24-bit TrueColor Unicode half-blocks (`▀`) preserving exact 1:1 proportions without squashing.
- **Static binary (zero CGO)** — Cross-compiled for macOS, Linux, and Windows via GoReleaser.

## Installation

### Homebrew

```bash
brew install standard-librarian/tap/wardrobe
```

### Go Install

```bash
go install github.com/standard-librarian/wardrobe/cmd/wardrobe@latest
```

### Prebuilt Binaries (GoReleaser)

Download prebuilt archives for macOS, Linux, and Windows (`amd64` / `arm64`) from [GitHub Releases](https://github.com/standard-librarian/wardrobe/releases).

### Build from Source

```bash
git clone https://github.com/standard-librarian/wardrobe.git
cd wardrobe
make install   # installs static binary to ~/.local/bin/wardrobe
```

## Quick Start

```bash
# 1. Launch the interactive Bubble Tea TUI studio
wardrobe

# 2. Browse available items or saved presets
wardrobe list --slot top
wardrobe list --outfits --json

# 3. Compose and save a custom preset via CLI
wardrobe wear \
  --top runner-cyan \
  --bottom shorts-black \
  --shoes runners-volt \
  --accessory cap-navy \
  --bg forest \
  --save morning-run

# 4. Add a custom item (color-styled or custom PNG overlay) to your catalog
wardrobe add \
  --slot top \
  --id linen-sand \
  --name "Sand Linen Shirt" \
  --style tee \
  --color "#E6D5B8" \
  --accent "#78350F"

# 5. Export PNG/SVG sprite or JSON manifest — and pipe directly into mapshot!
wardrobe export casual
wardrobe export casual --format svg --size 512 -o avatar.svg
wardrobe export casual --json

geotrack export | mapshot render --style osm --avatar $(wardrobe export casual) -o walk.png
```

## CLI Reference

### Commands

| Command | Alias | Description |
| :--- | :--- | :--- |
| `wardrobe` / `wardrobe tui` | `pick`, `studio` | Launch the interactive Bubble Tea outfit studio (default in a TTY; supports `--ref`) |
| `wardrobe avatar <cmd>` | — | Manage 3D reference avatar (`set-ref`, `status`, `prompt`, `import`, `generate`, `cache`) |
| `wardrobe wear` | — | Compose an outfit from slot flags and optionally save a preset |
| `wardrobe list` | `ls` | List catalog items (`--slot <slot>`) or saved presets (`--outfits`) |
| `wardrobe add` | — | Add or update a custom item in the catalog |
| `wardrobe show [preset]` | — | Display resolved items in an outfit preset (default: `current`) |
| `wardrobe export [preset]` | — | Render PNG/SVG sprite or JSON manifest and print path to stdout |
| `wardrobe init` | — | Initialize or reset starter catalog &amp; presets (`--force` to overwrite) |
| `wardrobe version` | `-v`, `--version` | Show version, commit, and build date (`--json` supported) |

### TUI Keybindings

| Key | Action |
| :--- | :--- |
| `↑` / `↓` or `k` / `j` | Select outfit slot |
| `←` / `→` or `h` / `l` / `Space` / `Enter` | Cycle items in the selected slot |
| `p` | Cycle through saved presets |
| `r` | Randomize all slots |
| `v` | Toggle between active outfit preview and configured 3D reference avatar |
| `g` | Generate &amp; cache 3D avatar via official Gemini API (`GEMINI_API_KEY`) |
| `s` | Save current outfit as a named preset |
| `e` | Export current outfit sprite (uses cached 3D avatar if available) |
| `q` / `Ctrl+C` | Save current outfit and quit |

### Key Flags

<details>
<summary><strong><code>wear</code>, <code>add</code>, <code>export</code>, and <code>avatar</code> flags</strong></summary>

**`wardrobe wear`**
- `--from <preset>` — Start from an existing preset instead of `current`
- `--base`, `--hair`, `--top`, `--bottom`, `--shoes`, `--accessory`, `--bg` / `--background` — Set slot item IDs
- `--save <name>` — Save composed outfit as a named preset
- `--json` — Emit JSON output

**`wardrobe add`**
- `--slot <slot>` — Required: `top`, `bottom`, `shoes`, `accessory`, `hair`, `base`, `background`
- `--id <id>` — Required unique item ID
- `--name <label>` — Display name
- `--style <hint>` — Visual style (`hoodie`, `tee`, `jacket`, `runner`, `sweater`, `cap`, `sunglasses`, `headphones`, `scarf`, etc.)
- `--color`, `--accent` — Primary and accent `#RRGGBB` hex colors
- `--image <path>` — Optional custom PNG/JPEG overlay image
- `--tags <a,b>` — Comma-separated tags
- `--json` — Emit JSON output

**`wardrobe export [preset]`**
- `--format` — `png` (default), `svg`, or `manifest`
- `--size` — Sprite width &amp; height in pixels (default `256`)
- `--ref <path>` — Reference 3D avatar image path (overrides saved default)
- `--generate` — Generate &amp; cache 3D avatar via official Gemini API (`GEMINI_API_KEY`) if not cached
- `--no-cache` — Bypass cached 3D avatar and force built-in 2D sprite renderer
- `-o`, `--out` — Custom output path (defaults to `~/.config/wardrobe/exports/<preset>.<ext>`)
- `--json` — Emit full JSON manifest to stdout (still renders sprite image)

**`wardrobe avatar <subcommand>`**
- `set-ref <path>` — Set default reference 3D avatar PNG/JPEG (`--clear` to unset)
- `status [preset]` — Show reference image, deterministic cache key, and cache hit/miss state
- `prompt [preset]` — Print the exact outfit prompt and reference image path
- `import [preset] --file <path>` — Import a generated 3D avatar PNG/JPEG into the outfit cache
- `generate [preset]` — Generate &amp; cache 3D avatar via official Gemini API (`--ref <path>`, requires `GEMINI_API_KEY`)
- `cache` — List cached 3D avatars (`--clear` to remove all cached avatars)

</details>

## 3D Reference Avatars

Link a reference 3D character once and `wardrobe` caches per-outfit renders deterministically by `SHA-256(outfit + reference)`. Both workflows are 100% Google-ToS-compliant (no OAuth token reading, extraction, or proxying):

| Workflow | Best For | Key Command |
| :--- | :--- | :--- |
| **Prompt &amp; Import** | Gemini / Antigravity subscribers (no API key needed) | `wardrobe avatar prompt` → `wardrobe avatar import` |
| **Official Gemini API** | Automated CLI / TUI (`g` key) generation | `wardrobe avatar generate` (`GEMINI_API_KEY`) |

### 1. Subscription-Safe Prompt &amp; Import (No API Key Needed)

```bash
# Link your 3D reference avatar once
wardrobe avatar set-ref /path/to/avatar.png

# Print the exact prompt + reference image path for any preset
wardrobe avatar prompt casual

# Generate the image in your Gemini / Antigravity UI, then import into cache:
wardrobe avatar import casual --file ~/Downloads/casual_3d.png

# Both TUI (TrueColor half-blocks) and CLI export now automatically use the cached 3D avatar!
wardrobe
wardrobe export casual
```

### 2. Official Gemini API (`GEMINI_API_KEY`)

```bash
export GEMINI_API_KEY="your-google-ai-studio-api-key"
wardrobe avatar generate casual --ref /path/to/avatar.png
wardrobe export casual
```

### Inspecting &amp; Clearing the Cache

```bash
wardrobe avatar status casual   # check reference path, cache key, and hit/miss
wardrobe avatar cache           # list all cached 3D outfit renders
wardrobe avatar cache --clear   # clear cached renders
```

## Configuration & Storage Layout

`wardrobe` stores all state cleanly in `~/.config/wardrobe/`:

```text
~/.config/wardrobe/
├── items.json          # Built-in + custom clothing & accessory catalog
├── avatar.json         # Optional default 3D reference image & model config (no secrets)
├── current.json        # Active outfit state
├── cache/
│   └── avatars/        # Cached 3D avatar PNGs + metadata keyed by outfit+ref SHA-256
├── outfits/
│   ├── casual.json     # Saved named presets
│   ├── runner.json
│   └── urban.json
└── exports/
    └── casual.png      # Rendered PNG/SVG sprites
```

| Environment Variable | Purpose |
| :--- | :--- |
| `WARDROBE_CONFIG_DIR` | Override root config/catalog directory |
| `XDG_CONFIG_HOME` | Standard XDG config base (`$XDG_CONFIG_HOME/wardrobe`) |
| `WARDROBE_AVATAR_REF` | Override default reference 3D avatar image path |
| `GEMINI_API_KEY` | Official Google AI Studio API key for `wardrobe avatar generate` |
| `WARDROBE_GEMINI_MODEL` | Override official Gemini image model (default `gemini-2.5-flash-image`) |

## Development

```bash
make test   # go test -v -race ./...
make vet    # go vet ./...
make build  # CGO_ENABLED=0 static build to bin/wardrobe
```

## License

MIT — see [LICENSE](LICENSE).
