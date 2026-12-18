// Package widget holds tinygui's ready-made widgets: the parts a screen is
// composed from. Each one draws through a ui.Context onto whatever display it was
// handed, takes its colours and font from a ui.Theme, allocates only when it is
// made, and is placed by a container.
//
// The widgets come in groups:
//
//   - text and numbers: Label, ValueLabel (an integer or fixed-point number
//     without fmt), the multiline Log and the interactive labels;
//   - controls: Button, RadioGroup, Toggle, Dropdown, Dialog and the choice and
//     selector widgets, which react to a ui.UserCommand;
//   - values on a scale: Gauge and its variants, Ring, ThresholdBar, StatBand,
//     Scope and Chart;
//   - pictures: Icon, Bitmap, CellGrid, Canvas (a widget that paints in its own
//     coordinates) and Separator.
package widget
