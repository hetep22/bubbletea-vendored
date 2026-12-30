# bubbletea-vendored

A Go module that pins [`charm.land/bubbletea/v2`](https://github.com/charmbracelet/bubbletea) and vendors it, together with all of its
dependencies, into `vendor/` so it builds with no network access.

| Module | Version | License file |
|---|---|---|
| charm.land/bubbletea/v2 | v2.4.2 | `vendor/charm.land/bubbletea/v2/LICENSE` |
| github.com/bits-and-blooms/bitset | v1.24.6 | `vendor/github.com/bits-and-blooms/bitset/LICENSE` |
| github.com/charmbracelet/colorprofile | v0.4.3 | `vendor/github.com/charmbracelet/colorprofile/LICENSE` |
| github.com/charmbracelet/ultraviolet | v0.0.0-20261229025949-248a43a2084f | `vendor/github.com/charmbracelet/ultraviolet/LICENSE` |
| github.com/charmbracelet/x/ansi | v0.12.0 | `vendor/github.com/charmbracelet/x/ansi/LICENSE` |
| github.com/charmbracelet/x/term | v0.2.2 | `vendor/github.com/charmbracelet/x/term/LICENSE` |
| github.com/charmbracelet/x/termios | v0.1.1 | `vendor/github.com/charmbracelet/x/termios/LICENSE` |
| github.com/charmbracelet/x/windows | v0.2.2 | `vendor/github.com/charmbracelet/x/windows/LICENSE` |
| github.com/clipperhouse/displaywidth | v0.11.0 | `vendor/github.com/clipperhouse/displaywidth/LICENSE` |
| github.com/clipperhouse/uax29/v2 | v2.7.0 | `vendor/github.com/clipperhouse/uax29/v2/LICENSE` |
| github.com/lucasb-eyer/go-colorful | v1.4.1 | `vendor/github.com/lucasb-eyer/go-colorful/LICENSE` |
| github.com/mattn/go-runewidth | v0.0.30 | `vendor/github.com/mattn/go-runewidth/LICENSE` |
| github.com/muesli/cancelreader | v0.2.2 | `vendor/github.com/muesli/cancelreader/LICENSE` |
| github.com/rivo/uniseg | v0.4.7 | `vendor/github.com/rivo/uniseg/LICENSE.txt` |
| github.com/xo/terminfo | v1.0.0 | `vendor/github.com/xo/terminfo/LICENSE` |
| golang.org/x/sync | v0.22.0 | `vendor/golang.org/x/sync/LICENSE` |
| golang.org/x/sys | v0.47.0 | `vendor/golang.org/x/sys/LICENSE` |

## Build / test offline

```sh
GOFLAGS=-mod=vendor GOPROXY=off go test ./...
```

## Updating

```sh
go get charm.land/bubbletea/v2@latest
go mod tidy
go mod vendor
```

Note: Bubble Tea v2 is imported as `charm.land/bubbletea/v2`; the old `github.com/charmbracelet/bubbletea` path is v1 only. The included `Counter` model and its headless test (no TTY needed) show the v2 API, where `View()` returns a `tea.View`.
