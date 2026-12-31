package main

// Live resize of the settings window always lays out and paints at the
// true client size. Bitmap stretching (StretchBlt of a previous frame)
// is not used — it deformed CJK glyphs while the user dragged an edge.
const (
	settingsResizePaintsRealLayout  = true
	settingsResizeUsesBitmapStretch = false
	settingsResizeMinFrameGapMS     = 16
)
