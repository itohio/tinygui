package fb

// The display hand-in. tinygui defines these interfaces and never imports a
// device. A device satisfies the one that matches the way its RAM works; the
// app wires frame and device together.

// RGB565Sink takes finished RGB565 rows: a whole frame or one band. The board's
// LCD satisfies it (tinytufty2040's board.LCD.Push has this shape, renamed).
type RGB565Sink interface {
	// PushRGB565 sends len(pix)/W full-width rows starting at screen row y0.
	PushRGB565(y0 int16, pix []uint16) error
}

// RowSource fills one packed 1-bit row on demand: what an e-paper update
// takes (EasyRobot's uc8179 Device.Update and friends take exactly this
// func). Mono.Row has this shape; RGB565.PackRow takes the lit colour too, so a
// closure binds it: func(y int, dst []byte) { band.PackRow(y, lit, dst) }.
type RowSource func(y int, dst []byte)
