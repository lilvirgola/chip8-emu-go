package cpu

func (c *CPU) screenWidth() int {
	if c.HighRes {
		return 128
	}
	return 64
}

func (c *CPU) screenHeight() int {
	if c.HighRes {
		return 64
	}
	return 32
}

func (c *CPU) scrollAmount(base int) int {
	if !c.HighRes && c.Quirks.HalfScroll {
		return base / 2
	}
	return base
}

func (c *CPU) activePlanes() []*[128 * 64]bool {
	var planes [2]*[128 * 64]bool
	count := 0
	if c.SelectedPlanes&1 != 0 {
		planes[count] = &c.Display
		count++
	}
	if c.SelectedPlanes&2 != 0 {
		planes[count] = &c.Display2
		count++
	}
	return planes[:count]
}

func (c *CPU) scrollUp(n int) {
	n = c.scrollAmount(n)
	w, h := c.screenWidth(), c.screenHeight()
	for _, plane := range c.activePlanes() {
		src := *plane
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				idx := y*128 + x
				srcY := y + n
				if c.Quirks.Wrapping {
					srcY = ((srcY % h) + h) % h
					plane[idx] = src[srcY*128+x]
				} else if srcY < h {
					plane[idx] = src[srcY*128+x]
				} else {
					plane[idx] = false
				}
			}
		}
	}
	c.DrawFlag = true
}

func (c *CPU) scrollDown(n int) {
	n = c.scrollAmount(n)
	w, h := c.screenWidth(), c.screenHeight()
	for _, plane := range c.activePlanes() {
		src := *plane
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				idx := y*128 + x
				srcY := y - n
				if c.Quirks.Wrapping {
					srcY = ((srcY % h) + h) % h
					plane[idx] = src[srcY*128+x]
				} else if srcY >= 0 {
					plane[idx] = src[srcY*128+x]
				} else {
					plane[idx] = false
				}
			}
		}
	}
	c.DrawFlag = true
}

func (c *CPU) scrollLeft() {
	n := c.scrollAmount(4)
	w, h := c.screenWidth(), c.screenHeight()
	for _, plane := range c.activePlanes() {
		src := *plane
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				idx := y*128 + x
				srcX := x + n
				if c.Quirks.Wrapping {
					srcX = ((srcX % w) + w) % w
					plane[idx] = src[y*128+srcX]
				} else if srcX < w {
					plane[idx] = src[y*128+srcX]
				} else {
					plane[idx] = false
				}
			}
		}
	}
	c.DrawFlag = true
}

func (c *CPU) scrollRight() {
	n := c.scrollAmount(4)
	w, h := c.screenWidth(), c.screenHeight()
	for _, plane := range c.activePlanes() {
		src := *plane
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				idx := y*128 + x
				srcX := x - n
				if c.Quirks.Wrapping {
					srcX = ((srcX % w) + w) % w
					plane[idx] = src[y*128+srcX]
				} else if srcX >= 0 {
					plane[idx] = src[y*128+srcX]
				} else {
					plane[idx] = false
				}
			}
		}
	}
	c.DrawFlag = true
}
