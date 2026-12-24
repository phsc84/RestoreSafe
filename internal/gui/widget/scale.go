package widget

// Scale converts device-independent pixels (DIP, 1/96 inch) to pixels at a
// DPI; its value is the DPI.
type Scale uint32

// Px returns dip scaled to the DPI, rounded to the nearest pixel.
func (s Scale) Px(dip int32) int32 {
	return (dip*int32(s) + 48) / 96
}

// Dip returns px pixels at the DPI in DIPs, rounded to the nearest DIP.
func (s Scale) Dip(px int32) int32 {
	return (px*96 + int32(s)/2) / int32(s)
}
