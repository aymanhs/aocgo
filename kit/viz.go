package kit

import (
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"os"
	"time"
)

// Frames are recorded as 1px-per-cell paletted images and only turned into a gif / terminal
// playback by Done when -gif or -ui was given; without those flags every call here is a no-op.

type RGB = color.RGBA

// C builds an opaque color.
func C(r, g, b uint8) RGB { return color.RGBA{R: r, G: g, B: b, A: 255} }

var viz struct {
	frames []*image.Paletted
	pal    color.Palette
	idx    map[RGB]uint8
}

func vizOn() bool { return opt.gif != "" || opt.ui }

func palIndex(c RGB) uint8 {
	if viz.idx == nil {
		viz.idx = map[RGB]uint8{}
	}
	if i, ok := viz.idx[c]; ok {
		return i
	}
	if len(viz.pal) == 256 {
		panic("kit: more than 256 distinct colors in a frame set")
	}
	viz.pal = append(viz.pal, c)
	i := uint8(len(viz.pal) - 1)
	viz.idx[c] = i
	return i
}

// DefaultColor is used when no color function is given: '#' walls, '.' floor, digits as grey levels,
// bools, and a stable hue per other value.
func DefaultColor(v any) RGB {
	switch x := v.(type) {
	case rune:
		switch {
		case x == '#':
			return C(90, 90, 110)
		case x == '.' || x == ' ' || x == 0:
			return C(20, 20, 28)
		}
		return hue(int(x))
	case uint8:
		return DefaultColor(rune(x))
	case int:
		g := uint8(min(255, 25+x*25))
		return C(g, g, g)
	case bool:
		if x {
			return C(235, 235, 235)
		}
		return C(20, 20, 28)
	}
	return hue(len(fmt.Sprint(v)) * 31)
}

func hue(n int) RGB {
	h := [...]RGB{C(230, 90, 90), C(90, 200, 110), C(90, 140, 240), C(230, 200, 80),
		C(200, 100, 220), C(80, 210, 210), C(240, 150, 70), C(170, 170, 170)}
	return h[((n%8)+8)%8]
}

func (g *Grid[T]) colorize(c []func(T) RGB) func(T) RGB {
	if len(c) > 0 && c[0] != nil {
		return c[0]
	}
	return func(v T) RGB { return DefaultColor(any(v)) }
}

func (g *Grid[T]) render(cf func(T) RGB) *image.Paletted {
	img := image.NewPaletted(image.Rect(0, 0, g.W, g.H), nil)
	for i, v := range g.Cells {
		img.Pix[i] = palIndex(cf(v))
	}
	return img
}

// Frame records the grid as it is now. c optionally maps a cell to a color.
func (g *Grid[T]) Frame(c ...func(T) RGB) {
	if !vizOn() {
		return
	}
	viz.frames = append(viz.frames, g.render(g.colorize(c)))
}

// Flood records an animation of a Reach/Dijkstra result: the grid, with points painted on a blue-to-red
// gradient by distance, one frame per distance layer (thinned to about 150 frames).
func (g *Grid[T]) Flood(dist map[Point]int, c ...func(T) RGB) {
	if !vizOn() || len(dist) == 0 {
		return
	}
	base := g.render(g.colorize(c))
	maxd := 0
	byD := map[int][]Point{}
	for p, d := range dist {
		maxd = max(maxd, d)
		byD[d] = append(byD[d], p)
	}
	stride := maxd/150 + 1
	cur := image.NewPaletted(base.Rect, nil)
	copy(cur.Pix, base.Pix)
	for d := 0; d <= maxd; d++ {
		t := float64(d) / float64(max(maxd, 1))
		t = float64(int(t*31)) / 31
		col := C(uint8(40+215*t), uint8(80-20*t), uint8(255-215*t))
		pi := palIndex(col)
		for _, p := range byD[d] {
			cur.Pix[p.Y*g.W+p.X] = pi
		}
		if d%stride == 0 || d == maxd {
			f := image.NewPaletted(base.Rect, nil)
			copy(f.Pix, cur.Pix)
			viz.frames = append(viz.frames, f)
		}
	}
}

// MinDist collapses a search over arbitrary states to the smallest distance per Point, for Flood.
func MinDist[S comparable](dist map[S]int, at func(S) Point) map[Point]int {
	out := map[Point]int{}
	for s, d := range dist {
		p := at(s)
		if o, ok := out[p]; !ok || d < o {
			out[p] = d
		}
	}
	return out
}

func finishViz() {
	if len(viz.frames) == 0 {
		return
	}
	if opt.gif != "" {
		writeGif()
	}
	if opt.ui {
		play()
	}
}

func writeGif() {
	cell := max(opt.cell, 1)
	delay := max(100/max(opt.fps, 1), 1)
	out := &gif.GIF{}
	for i, f := range viz.frames {
		w, h := f.Rect.Dx(), f.Rect.Dy()
		img := image.NewPaletted(image.Rect(0, 0, w*cell, h*cell), viz.pal)
		for y := 0; y < h*cell; y++ {
			row := f.Pix[(y/cell)*w : (y/cell+1)*w]
			for x := 0; x < w*cell; x++ {
				img.Pix[y*img.Stride+x] = row[x/cell]
			}
		}
		d := delay
		if i == len(viz.frames)-1 {
			d = 200
		}
		out.Image = append(out.Image, img)
		out.Delay = append(out.Delay, d)
	}
	fh, err := os.Create(opt.gif)
	if err != nil {
		panic(err)
	}
	defer fh.Close()
	if err := gif.EncodeAll(fh, out); err != nil {
		panic(err)
	}
	fmt.Fprintf(os.Stderr, "wrote %s (%d frames)\n", opt.gif, len(viz.frames))
}

// play draws each frame with half-block characters (two grid rows per terminal row).
func play() {
	fmt.Print("\x1b[2J\x1b[?25l")
	defer fmt.Print("\x1b[?25h\x1b[0m\n")
	tick := time.Second / time.Duration(max(opt.fps, 1))
	for i, f := range viz.frames {
		w, h := f.Rect.Dx(), f.Rect.Dy()
		buf := []byte("\x1b[H")
		for y := 0; y < h; y += 2 {
			for x := 0; x < w; x++ {
				t := viz.pal[f.Pix[y*w+x]].(RGB)
				b := RGB{}
				if y+1 < h {
					b = viz.pal[f.Pix[(y+1)*w+x]].(RGB)
				}
				buf = fmt.Appendf(buf, "\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm▀", t.R, t.G, t.B, b.R, b.G, b.B)
			}
			buf = append(buf, "\x1b[0m\n"...)
		}
		os.Stdout.Write(buf)
		if i == len(viz.frames)-1 {
			time.Sleep(time.Second)
		} else {
			time.Sleep(tick)
		}
	}
}
