package apex

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestTrackClosesAndHasSectors(t *testing.T) {
	tr := NewCalderRing()
	if len(tr.Segs) < 200 {
		t.Fatalf("track too short: %d segments", len(tr.Segs))
	}
	if last := tr.Segs[len(tr.Segs)-1].Y2; last != 0 {
		t.Errorf("track should end at height 0, got %v", last)
	}
	seen := map[int]bool{}
	for _, s := range tr.Segs {
		seen[s.Sector] = true
	}
	if len(seen) != tr.Sectors {
		t.Errorf("expected %d sectors, saw %d", tr.Sectors, len(seen))
	}
}

// Render at many sizes, positions and lateral offsets (including the lap
// wrap) and make sure nothing panics and road reaches the bottom row.
func TestRenderSmoke(t *testing.T) {
	tr := NewCalderRing()
	for _, sz := range [][2]int{{20, 8}, {40, 28}, {80, 40}, {200, 100}} {
		r := NewRenderer(tr, 40)
		c := NewCanvas(sz[0], sz[1])
		for z := 0.0; z < tr.Length*1.1; z += 137 {
			for _, x := range []float64{-1.2, 0, 1.2} {
				r.Render(c, Camera{Z: z, X: x, Sky: z / 50})
			}
		}
		// camera dead-centre: the middle bottom pixel must be road-ish
		r.Render(c, Camera{Z: 3000})
		mid := c.Pix[(c.H-1)*c.W+c.W/2]
		if mid == Haze {
			t.Errorf("%dx%d: bottom centre is empty", sz[0], sz[1])
		}
	}
}

func BenchmarkRender80x40(b *testing.B) {
	r := NewRenderer(NewCalderRing(), 40)
	c := NewCanvas(80, 40)
	for i := 0; i < b.N; i++ {
		r.Render(c, Camera{Z: float64(i) * 50})
	}
}

// APEX_PREVIEW=/some/dir go test -run Preview  writes contact sheets.
func TestPreview(t *testing.T) {
	dir := os.Getenv("APEX_PREVIEW")
	if dir == "" {
		t.Skip("set APEX_PREVIEW to write preview PNGs")
	}
	tr := NewCalderRing()
	write := func(name string, w, h, cols, scale int, zs []float64) {
		r := NewRenderer(tr, 40)
		rows := (len(zs) + cols - 1) / cols
		img := image.NewRGBA(image.Rect(0, 0, cols*(w+2)*scale, rows*(h+2)*scale))
		for i, z := range zs {
			c := NewCanvas(w, h)
			r.Render(c, Camera{Z: z, Sky: z / 60})
			ox, oy := (i%cols)*(w+2)*scale, (i/cols)*(h+2)*scale
			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					p := c.Pix[y*w+x]
					for dy := 0; dy < scale; dy++ {
						for dx := 0; dx < scale; dx++ {
							img.Set(ox+x*scale+dx, oy+y*scale+dy, color.RGBA{p.R, p.G, p.B, 255})
						}
					}
				}
			}
		}
		f, _ := os.Create(filepath.Join(dir, name))
		defer f.Close()
		png.Encode(f, img)
	}
	// frames taken just before the sharpest corners, so curves show up
	var corners []float64
	for i := 12; i < len(tr.Segs); i++ {
		if c := tr.Segs[i].Curve; (c > 5.5 || c < -5.5) && tr.Segs[i-1].Curve*c < 5.5*5.5 {
			if n := len(corners); n == 0 || tr.Segs[i].Z1-corners[n-1] > 1500 {
				corners = append(corners, tr.Segs[i].Z1)
			}
		}
	}
	var zs []float64
	for _, z := range corners {
		if len(zs) < 6 {
			zs = append(zs, z-SegLen*8)
		}
	}
	write("sheet_80x40.png", 80, 40, 3, 4, zs)
	write("compact_40x28.png", 40, 28, 3, 6, zs)
}

func itoa(n int) string { return strconv.Itoa(n) }

func savePNG(t *testing.T, path string, c *Canvas, scale int) {
	img := image.NewRGBA(image.Rect(0, 0, c.W*scale, c.H*scale))
	for y := 0; y < c.H*scale; y++ {
		for x := 0; x < c.W*scale; x++ {
			p := c.Pix[(y/scale)*c.W+x/scale]
			img.Set(x, y, color.RGBA{p.R, p.G, p.B, 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	png.Encode(f, img)
}
