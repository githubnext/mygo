//go:build darwin && !ios

package metal

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/internal/raster"
	"github.com/egoist/mygo/internal/scene"
	"github.com/egoist/mygo/internal/text"
)

// TestSharedAtlasesAcrossRenderers draws, as two windows do, with two
// renderers whose scenes share one text system's glyph atlases: one shows
// the same lines throughout, drawn again from its last scene while the
// atlases did not move (as a frame copying what it painted), painted again
// once they did; the other paints bursts of glyphs at new sizes, weights
// and shades, with emoji, so that the atlases grow, make room and start
// over while the first's frames are on the GPU. Each frame matches what
// the CPU renderer drew of its scene as it was built: no glyph missing,
// sampled from where another's went, or uploaded after it was drawn.
func TestSharedAtlasesAcrossRenderers(t *testing.T) {
	sys := text.New()
	fa, err := NewFrames()
	if err != nil {
		unavailable(t, err)
	}
	defer fa.Release()
	fb, err := NewFrames()
	if err != nil {
		unavailable(t, err)
	}
	defer fb.Release()
	const w, h, scale = 600, 420, 2
	steady := []string{"Factorio", "Research", "All threads 94", "Fix #624: Automate wake-up", "Slice B: Identity and answer safety"}
	burst := "😀🎉🚀🔥✅ ABCDEFGHIJKLMNOPQRSTUVWXYZ abcdefghijklmnopqrstuvwxyz 0123456789 !@#$%^&*()[]{}<>?/|~;:.,"
	type look struct{ size, weight, gray func(i int) int }
	// paint paints lines as a window's frame does, painting it again once
	// the atlases made room (System.MakeRoom), three times at most.
	paint := func(lines []string, l look) *scene.Scene {
		sys.BeginFrame()
		s := &scene.Scene{}
		for try := 0; ; try++ {
			s.Reset(w, h, scene.Color{R: 245, G: 239, B: 228, A: 255})
			s.Scale = scale
			s.MaskAtlas, s.ColorAtlas = sys.MaskAtlas, sys.ColorAtlas
			s.Text = sys.TextParams()
			y := float32(8)
			for i, line := range lines {
				lay := sys.Layout(text.Params{Text: line, Style: text.Style{Size: float32(l.size(i)), Weight: l.weight(i)}})
				g := uint8(l.gray(i))
				start := int32(len(s.Glyphs))
				s.Glyphs, _ = sys.AppendGlyphs(s.Glyphs, lay, 8, y, scale, 0, 0, -1e9, 1e9, text.ShadeOf(g, g, g), true, true, scene.Color{R: g, G: g, B: g, A: 255}, 0)
				s.Ops = append(s.Ops, scene.Op{Kind: scene.OpGlyphs, Start: start, End: int32(len(s.Glyphs))})
				if y += lay.Height + 2; (y+lay.Height)*scale > h {
					y = 8
				}
			}
			if try == 2 || !sys.Full() {
				break
			}
			sys.MakeRoom()
		}
		sys.EndFrame()
		return s
	}
	// A frame drawn, waiting for the GPU, with what the CPU drew of its
	// scene as it was built.
	type drawn struct {
		f    *Frames
		want []byte
		name string
	}
	check := func(d *drawn) {
		if d == nil {
			return
		}
		if err := d.f.Wait(); err != nil {
			t.Fatal(err)
		}
		got := make([]byte, w*h*4)
		if err := d.f.Read(got); err != nil {
			t.Fatal(err)
		}
		// Both premultiplied BGRA. Glyphs on whole pixels sample their
		// atlases texel for texel: a glyph missing, or another's, differs
		// at tens of pixels by far more.
		off, at := 0, image.Point{-1, -1}
		for i := 0; i < w*h*4; i++ {
			if dv := int(got[i]) - int(d.want[i]); dv > 8 || dv < -8 {
				if off == 0 {
					at = image.Pt(i/4%w, i/4/w)
				}
				off++
				i |= 3 // the next pixel
			}
		}
		if off > 8 {
			t.Errorf("%s: %d pixels differ from the CPU renderer's, first at %v", d.name, off, at)
			if dir := os.Getenv("MYGO_GPU_PNG"); dir != "" {
				for name, pix := range map[string][]byte{"gpu": got, "cpu": d.want} {
					rgba := make([]byte, len(pix))
					for i := 0; i < len(pix); i += 4 {
						rgba[i], rgba[i+1], rgba[i+2], rgba[i+3] = pix[i+2], pix[i+1], pix[i], pix[i+3]
					}
					f, err := os.Create(filepath.Join(dir, fmt.Sprintf("shared-atlas-%s-%s.png", d.name, name)))
					if err == nil {
						png.Encode(f, &image.RGBA{Pix: rgba, Stride: 4 * w, Rect: image.Rect(0, 0, w, h)})
						f.Close()
					}
				}
			}
		}
	}
	cpu := func(s *scene.Scene) []byte {
		img := raster.NewImage(s.Width, s.Height)
		raster.Render(img, s)
		return img.Pix
	}
	var a, b *drawn
	var last *scene.Scene
	var gens [2]uint64
	moves := 0
	for it := range 60 {
		now := [2]uint64{sys.MaskAtlas.Generation(), sys.ColorAtlas.Generation()}
		if last == nil || now != gens {
			last = paint(steady, look{func(int) int { return 13 }, func(i int) int { return 400 + 100*(i%3) }, func(i int) int { return 40 + 40*(i%3) }})
			gens = [2]uint64{sys.MaskAtlas.Generation(), sys.ColorAtlas.Generation()}
			moves++
		}
		want := cpu(last)
		check(a)
		if err := fa.Draw(last); err != nil {
			t.Fatal(err)
		}
		a = &drawn{fa, want, fmt.Sprintf("frame %d of the steady window", it)}
		// The other window's burst, while the steady one's frame is on
		// the GPU.
		lines := make([]string, 5)
		for i := range lines {
			lines[i] = burst
		}
		sb := paint(lines, look{func(i int) int { return 9 + (it*5+i)%40 }, func(i int) int { return 100 * (1 + (it+i)%9) }, func(i int) int { return (it*37 + i*53) % 256 }})
		want = cpu(sb)
		check(b)
		if err := fb.Draw(sb); err != nil {
			t.Fatal(err)
		}
		b = &drawn{fb, want, fmt.Sprintf("frame %d of the bursting window", it)}
	}
	check(a)
	check(b)
	if moves < 10 {
		t.Errorf("the atlases moved under the steady window %d times, want 10 or more", moves)
	}
}
