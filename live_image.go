package main

// liveImage is a downscaled BGRA glass frame tied to a screen origin.
// The type is shared by frosted and liquid paths and must stay platform-
// independent so reprojection helpers can be tested on Linux.
type liveImage struct {
	pixels           []byte // 32-bit top-down BGRA, at reduced resolution
	w, h             int
	outputW, outputH int
	originX, originY int32
	scale            int
}
