---
aliases:
  - "Topology"
  - "Dependency graph"
  - "Build tags"
tags:
  - tinygui
  - architecture
  - build
type: reference
created: 2026-11-10
updated: 2026-12-24
revision: a95bed05
---

# Topology

Packages, build tags, external modules and the drivers TinyGUI binds to, at `a95bed05`. Part of [[architecture]].

## Package dependency graph

Arrows point from importer to imported package (non-test imports at `a95bed05`, read from every package's import blocks).

```mermaid
flowchart BT
  ui["ui (root)"]
  layout --> ui
  widget --> ui
  container --> ui
  container --> layout
  container --> widget
  animation["animation (no deps, no importers)"]
  m5stick["examples/m5stick"]
  choice["examples/choice"] --> ui & container & layout & widget & m5stick & icons["examples/choice/icons"]
  gauge["examples/gauge"] --> ui & container & layout & widget & m5stick
  i2cscan["examples/i2cscan"]
  board["examples/board"]
  png2bin["cmd/png2bin (stdlib only)"]
  ui --> drivers["tinygo.org/x/drivers (+ image/png)"]
  machine["machine / device (TinyGo)"]
  board --> machine
  widget --> drivers
  widget --> tinyfont["tinygo.org/x/tinyfont"]
  choice --> tinyfont & machine
  gauge --> tinyfont & machine
  m5stick --> drivers & machine
  st --> drivers & machine
  i2c --> machine
  i2cscan --> drivers & machine
```

- `container` needs only `ui` and `layout`; `widget` imports `container` for `ScrollChoice` (`widget/scrollchoice.go`), which composes a `container.Scroll`.
- The MLX90614 driver is not in this repo; it lives at `github.com/itohio/EasyRobot/x/devices/mlx90614` (dc74034a). `cfg_m5stickc.go` uses the upstream `drivers/i2csoft` and `drivers/st7735`; no driver is copied into the repo (`examples/m5stick/cfg_m5stickc.go:10-12`).

## External modules (`go.mod`)

| Module | Version | Used for |
|---|---|---|
| `tinygo.org/x/drivers` | v0.31.0 | `drivers.Displayer` (the core display contract, `context.go:12`), `image/png` streaming decoder, imported only by the package `png` (`png/png.go:12`; the root package links no decoder), `st7735`, `axp192`, `i2csoft` in examples |
| `tinygo.org/x/tinyfont` | v0.6.0 | all text (`widget/label.go:13`); default font `TomThumb` (ASCII + Latin-1 up to U+00EB; no `▲ ▼ –`) |
| `github.com/stretchr/testify` | v1.9.0 | tests only |
| `machine`, `device` | TinyGo built-ins | GPIO, SPI, I2C, watchdog, `device.Asm` in vendored soft-I2C |

`go.mod` declares `go 1.23.4`; the installed toolchain is Go 1.27.2 / TinyGo 0.43.0 ([[baseline]]).

## Display contract

The minimum a display must implement is `drivers.Displayer`: `Size`, `SetPixel`, `Display` (drivers v0.31.0, `displayer.go` of the `drivers` module). Faster paths are optional and discovered by type assertion:

| Interface | Methods | Used by |
|---|---|---|
| `RectangleDisplayer` (`drawing.go:24-28`) | `FillRectangle`, `FillRectangleWithBuffer`, `FillScreen` | gauges, toggle (`FillRectangle` only) |
| `BitmapDisplayer` (`drawing.go:11-14`) | `DrawRGBBitmap([]uint16)`, `DrawRGBBitmap8` | `Bitmap16/8`, `Icon` |
| `LineDisplayer` (`drawing.go:17-20`) | `DrawFastHLine`, `DrawFastVLine` | nothing: `HLine/VLine` always use `SetPixel` (`drawing.go:47-62`) |
| `ui.Displayer` (`drawing.go:39-44`) | all of the above + `drivers.Displayer` | the examples' `configureDisplay` return type |

Upstream `st7735.Device` in drivers v0.31.0 lacks `DrawRGBBitmap([]uint16)`, so it does not satisfy `ui.Displayer`; `examples/m5stick/display.go` wraps `*st7735.Device` in a small `Display` that adds that one method over the driver's `DrawRGBBitmap8`. See [[t-0001-m5stickc-examples-build]].

## Build tags and per-target files

| File | Constraint | Content |
|---|---|---|
| `examples/board/button.go` | `stm32 \|\| rp2040 \|\| esp32 \|\| esp32c3 \|\| nrf \|\| sam \|\| teensy \|\| fe310 \|\| hid \|\| xiao` | `PeekButton` (needs `machine`) |
| `examples/board/serial_reader.go` | same list without `xiao` | `SerialReader` over `machine.Serialer` |
| `examples/board/serial_reader_stub.go` | negation of the above | no-op `SerialReader` with a local `serialer` interface |
| `examples/board/watchdog_rp2040.go` | `rp2040` | feeds `machine.Watchdog` |
| `examples/board/watchdog_esp32.go` | `esp32 \|\| esp32c3` | no-op |
| `examples/board/watchdog_stub.go` | `!(esp32 \|\| esp32c3 \|\| rp2040)` | no-op |
| `examples/i2cscan/main.go` | MCU list as `examples/board/serial_reader.go` | I2C scanner |
| `examples/choice`, `examples/gauge` | `m5stickc` | demos |
| `examples/m5stick/cfg_m5stickc.go` | `tinygo \|\| m5stickc` | M5StickC pins, power, display |

Watch out for:
- Tag lists hard-code chip families. `examples/board/button.go` and `serial_reader.go` differ (`xiao`), and a target outside the list silently gets the stub `SerialReader` and loses `PeekButton`: `tinygo info -target=xiao-esp32s3` reports tags `xtensa … esp32s3 esp … serial.usb tinygo.unicore` (no `esp32`). TinyGo already exposes `serial.usb` / `serial.uart` tags (`m5stick-c` has `serial.uart`), which describe the capability directly.
- The library packages import no chip package (a search for `machine` and `device/` imports in the Go files outside `examples/`, tests aside, finds none). `PeekButton` is in `examples/board` and is built only on the chip families of its tag list, so a host build does not see it; `DurationAdd/Sub` (`duration.go`) has no tag and is tested on the host.
- `machine.Serialer` exists in TinyGo 0.43 only on USB-CDC targets, which breaks `examples/board/serial_reader.go` on classic ESP32 ([[t-0001-m5stickc-examples-build]]).

## Targets exercised

| Target | Board | Where |
|---|---|---|
| `m5stick-c` + tag `m5stickc` | M5StickC (ESP32-PICO-D4, ST7735S 80×160, AXP192) | both examples; build status in [[examples]] |
| host (`go test`) | darwin/arm64 | library packages |
