<p align="center">
  <img src="assets/hero.jpg" alt="wardrobe — Interactive Avatar TUI & Sprite CLI" width="100%" />
</p>

<h1 align="center">wardrobe</h1>

<p align="center">
  <strong>Interactive Bubble Tea TUI &amp; Unix-composable Go CLI for styling avatar outfits, managing clothing libraries, saving presets, and exporting crisp PNG/SVG sprites &amp; JSON manifests.</strong>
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
| `wardrobe` / `wardrobe tui` | `pick`, `studio` | Launch the interactive Bubble Tea outfit studio (default in a TTY) |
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
| `s` | Save current outfit as a named preset |
| `e` | Export current outfit sprite (`~/.config/wardrobe/exports/current.png`) |
| `q` / `Ctrl+C` | Save current outfit and quit |

### Key Flags

<details>
<summary><strong><code>wear</code>, <code>add</code>, and <code>export</code> flags</strong></summary>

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
- `-o`, `--out` — Custom output path (defaults to `~/.config/wardrobe/exports/<preset>.<ext>`)
- `--json` — Emit full JSON manifest to stdout (still renders sprite image)

</details>

## Configuration & Storage Layout

`wardrobe` stores all state cleanly in `~/.config/wardrobe/`:

```text
~/.config/wardrobe/
├── items.json          # Built-in + custom clothing & accessory catalog
├── current.json        # Active outfit state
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

## Development

```bash
make test   # go test -v -race ./...
make vet    # go vet ./...
make build  # CGO_ENABLED=0 static build to bin/wardrobe
```

## License

MIT — see [LICENSE](LICENSE).
