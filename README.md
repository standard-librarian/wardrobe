# wardrobe

An interactive Bubble Tea TUI and Unix-composable Go CLI for managing avatar clothing/accessory libraries, saving outfit presets, and exporting ready-to-use PNG/SVG sprites and JSON manifests.

## Features

- **Organized item catalog**: built-in starter wardrobe across `top`, `bottom`, `shoes`, `accessory`, `hair`, `base`, and `background`, stored in `~/.config/wardrobe/items.json`. Add custom items (including custom PNG overlays) with `wardrobe add`.
- **Interactive Bubble Tea TUI**: run `wardrobe` in a terminal to browse slots, cycle items with live color-swatched previews, load presets, randomize, save presets, and export sprites.
- **Scriptable CLI flags & `--json`**: compose outfits non-interactively (`wardrobe wear --top hoodie-navy --accessory cap-black --save casual`), inspect presets (`wardrobe list --outfits --json`), and export directly into shell pipelines.
- **Zero-dependency sprite renderer**: exports crisp, anti-aliased 256×256 PNG or vector SVG avatars plus machine-readable JSON manifests compatible with `mapshot --avatar`.

## Installation

### From Source
```bash
go install github.com/standard-librarian/wardrobe/cmd/wardrobe@latest
```

### Homebrew (via GoReleaser tap)
```bash
brew install standard-librarian/tap/wardrobe
```

### Local Build
```bash
make install # installs to ~/.local/bin/wardrobe
```

## Quick Start

```bash
# Launch interactive TUI studio
wardrobe

# Browse catalog items or saved presets
wardrobe list --slot top
wardrobe list --outfits --json

# Compose and save a preset via CLI
wardrobe wear --top runner-cyan --bottom shorts-black --shoes runners-volt --accessory cap-navy --save morning-run

# Add a custom item
wardrobe add --slot top --id linen-sand --name "Sand Linen Shirt" --style tee --color "#E6D5B8"

# Export avatar PNG path (for piping directly into mapshot!)
wardrobe export casual
geotrack export | mapshot render --style dark --avatar $(wardrobe export casual) -o walk.png

# Export JSON manifest
wardrobe export casual --json
```

## Configuration

`wardrobe` stores its catalog, presets (`outfits/`), and rendered exports (`exports/`) in `~/.config/wardrobe/` (override with `XDG_CONFIG_HOME` or `WARDROBE_CONFIG_DIR`).

## License

MIT
