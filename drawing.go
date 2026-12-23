package xent

import (
	"errors"
	"fmt"
	"image"
	"image/draw"
	"slices"
)

type ImageSource interface {
	resource() uint64
}

type ImageFile string

func (f ImageFile) resource() uint64 { return gxImageRespath(string(f)) }

type Bitmap struct {
	id            uint64
	width, height int
}

const (
	pixelRGBA8       int32 = 1
	pixelRGBA8Premul int32 = 3
)

func NewBitmap(img image.Image) (*Bitmap, error) {
	pix, stride, format := imagePixels(img)
	size := img.Bounds().Size()
	if size.X == 0 || size.Y == 0 {
		return nil, errors.New("xent: image is empty")
	}
	id := gxImageRespixels(pix, uint32(size.X), uint32(size.Y), uint32(stride), format)
	if id == 0 {
		return nil, fmt.Errorf("xent: cannot create a %dx%d bitmap", size.X, size.Y)
	}
	return &Bitmap{id, size.X, size.Y}, nil
}

func (b *Bitmap) resource() uint64 {
	if b == nil {
		return 0
	}
	return b.id
}

func (b *Bitmap) Update(img image.Image) error {
	pix, stride, format := imagePixels(img)
	size := img.Bounds().Size()
	if b.id == 0 {
		return errors.New("xent: bitmap is closed")
	}
	if size.X != b.width || size.Y != b.height {
		return fmt.Errorf("xent: bitmap is %dx%d, image is %dx%d", b.width, b.height, size.X, size.Y)
	}
	if !gxImageResupdate(b.id, pix, uint32(size.X), uint32(size.Y), uint32(stride), format) {
		return errors.New("xent: bitmap update failed")
	}
	return nil
}

func (b *Bitmap) Close() error {
	if b.id != 0 {
		gxImageResfree(b.id)
		b.id = 0
	}
	return nil
}

func imagePixels(img image.Image) ([]byte, int, int32) {
	r := img.Bounds()
	if !r.Empty() {
		switch img := img.(type) {
		case *image.RGBA:
			return img.Pix[img.PixOffset(r.Min.X, r.Min.Y):], img.Stride, pixelRGBA8Premul
		case *image.NRGBA:
			return img.Pix[img.PixOffset(r.Min.X, r.Min.Y):], img.Stride, pixelRGBA8
		}
	}
	out := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(out, out.Bounds(), img, r.Min, draw.Src)
	return out.Pix, out.Stride, pixelRGBA8Premul
}

type Stroke struct {
	Brush                     Brush
	Width                     float64
	StartCap, EndCap, DashCap LineCap
	Join                      LineJoin
	MiterLimit, DashOffset    float64
	Dashes                    []float64
}

func (s Stroke) width() float32 {
	if s.Width == 0 {
		return 1
	}
	return float32(s.Width)
}

func (s Stroke) plain() (Color, bool) {
	c, ok := s.Brush.(Color)
	return c, ok && s.StartCap == s.EndCap && s.Join == 0 && s.MiterLimit == 0 && len(s.Dashes) == 0
}

type Geometry struct {
	ops []func(raw uintptr)
}

func (g *Geometry) add(op func(uintptr)) *Geometry {
	g.ops = append(g.ops, op)
	return g
}

func (g *Geometry) MoveTo(x, y float64) *Geometry {
	return g.add(func(raw uintptr) { gxDlPathMove(raw, float32(x), float32(y)) })
}

func (g *Geometry) LineTo(x, y float64) *Geometry {
	return g.add(func(raw uintptr) { gxDlPathLine(raw, float32(x), float32(y)) })
}

func (g *Geometry) QuadTo(cx, cy, x, y float64) *Geometry {
	return g.add(func(raw uintptr) { gxDlPathQuad(raw, float32(cx), float32(cy), float32(x), float32(y)) })
}

func (g *Geometry) CubicTo(c1x, c1y, c2x, c2y, x, y float64) *Geometry {
	return g.add(func(raw uintptr) {
		gxDlPathCubic(raw, float32(c1x), float32(c1y), float32(c2x), float32(c2y), float32(x), float32(y))
	})
}

func (g *Geometry) ArcTo(rx, ry, rotation float64, largeArc, clockwise bool, x, y float64) *Geometry {
	return g.add(func(raw uintptr) {
		gxDlPathArc(raw, float32(rx), float32(ry), float32(rotation), largeArc, clockwise, float32(x), float32(y))
	})
}

func (g *Geometry) Close() *Geometry {
	return g.add(func(raw uintptr) { gxDlSimple(gxOpDlPathClose, raw) })
}

func roundRect(x, y, w, h, rx, ry float64) *Geometry {
	g := new(Geometry)
	if rx <= 0 || ry <= 0 {
		return g.MoveTo(x, y).LineTo(x+w, y).LineTo(x+w, y+h).LineTo(x, y+h).Close()
	}
	rx, ry = min(rx, w/2), min(ry, h/2)
	return g.MoveTo(x+rx, y).
		LineTo(x+w-rx, y).ArcTo(rx, ry, 0, false, true, x+w, y+ry).
		LineTo(x+w, y+h-ry).ArcTo(rx, ry, 0, false, true, x+w-rx, y+h).
		LineTo(x+rx, y+h).ArcTo(rx, ry, 0, false, true, x, y+h-ry).
		LineTo(x, y+ry).ArcTo(rx, ry, 0, false, true, x+rx, y).
		Close()
}

func ellipse(x, y, w, h float64) *Geometry {
	return new(Geometry).MoveTo(x, y+h/2).
		ArcTo(w/2, h/2, 0, false, true, x+w, y+h/2).
		ArcTo(w/2, h/2, 0, false, true, x, y+h/2).
		Close()
}

// Drawing records what a Canvas paints. The zero value is empty and ready to
// use.
type Drawing struct {
	ops     []func(raw uintptr)
	encoded []byte
}

func (d *Drawing) add(op func(uintptr)) *Drawing {
	d.ops = append(d.ops, op)
	d.encoded = nil
	return d
}

func (d *Drawing) encode() []byte {
	if d.encoded == nil {
		raw := gxDlBegin()
		if raw == 0 {
			panic("xent: cannot start a display list")
		}
		for _, op := range d.ops {
			op(raw)
		}
		d.encoded = gxDlFinish(raw)
	}
	return d.encoded
}

func (d *Drawing) rect(op uint32, x, y, w, h, a, b, c float64, color Color, i int64) *Drawing {
	return d.add(func(raw uintptr) {
		gxDlRectOp(op, raw, float32(x), float32(y), float32(w), float32(h), float32(a), float32(b), float32(c), uint32(color), i)
	})
}

func (d *Drawing) FillRect(x, y, w, h float64, b Brush) *Drawing {
	switch b := b.(type) {
	case Color:
		return d.rect(gxOpDlFillRect, x, y, w, h, 0, 0, 0, b, 0)
	case LinearGradient:
		s0, s1 := b.stops()
		return d.add(func(raw uintptr) {
			gxDlFillRectGrad(raw, float32(x), float32(y), float32(w), float32(h),
				float32(b.X0), float32(b.Y0), float32(b.X1), float32(b.Y1), s0, s1, uint32(b.From), uint32(b.To))
		})
	}
	return d
}

func (d *Drawing) FillRoundRect(x, y, w, h, rx, ry float64, b Brush) *Drawing {
	if c, ok := b.(Color); ok {
		return d.rect(gxOpDlFillRRect, x, y, w, h, rx, ry, 0, c, 0)
	}
	return d.FillPath(roundRect(x, y, w, h, rx, ry), 0, b)
}

func (d *Drawing) FillEllipse(x, y, w, h float64, b Brush) *Drawing {
	if c, ok := b.(Color); ok {
		return d.rect(gxOpDlFillEllipse, x, y, w, h, 0, 0, 0, c, 0)
	}
	return d.FillPath(ellipse(x, y, w, h), 0, b)
}

func (d *Drawing) StrokeRect(x, y, w, h float64, s Stroke) *Drawing {
	if c, ok := s.plain(); ok {
		return d.rect(gxOpDlStrokeRect, x, y, w, h, float64(s.width()), 0, 0, c, 0)
	}
	return d.StrokePath(roundRect(x, y, w, h, 0, 0), s)
}

func (d *Drawing) StrokeRoundRect(x, y, w, h, rx, ry float64, s Stroke) *Drawing {
	if c, ok := s.plain(); ok {
		return d.rect(gxOpDlStrokeRRect, x, y, w, h, rx, ry, float64(s.width()), c, 0)
	}
	return d.StrokePath(roundRect(x, y, w, h, rx, ry), s)
}

func (d *Drawing) StrokeEllipse(x, y, w, h float64, s Stroke) *Drawing {
	if c, ok := s.plain(); ok {
		return d.rect(gxOpDlStrokeEllipse, x, y, w, h, float64(s.width()), 0, 0, c, int64(nativeEnum(s.StartCap)))
	}
	return d.StrokePath(ellipse(x, y, w, h), s)
}

func (d *Drawing) StrokeLine(x0, y0, x1, y1 float64, s Stroke) *Drawing {
	if c, ok := s.plain(); ok {
		return d.rect(gxOpDlStrokeLine, x0, y0, x1, y1, float64(s.width()), 0, 0, c, int64(nativeEnum(s.StartCap)))
	}
	return d.StrokePath(new(Geometry).MoveTo(x0, y0).LineTo(x1, y1), s)
}

func replay(raw uintptr, ops []func(uintptr)) uint32 {
	path := gxDlPathBegin(raw)
	for _, op := range ops {
		op(raw)
	}
	return path
}

func (d *Drawing) FillPath(g *Geometry, rule FillRule, b Brush) *Drawing {
	ops, native := slices.Clone(g.ops), nativeEnum(rule)
	switch b := b.(type) {
	case Color:
		return d.add(func(raw uintptr) { gxDlFillPath(raw, replay(raw, ops), native, uint32(b)) })
	case LinearGradient:
		s0, s1 := b.stops()
		return d.add(func(raw uintptr) {
			gxDlFillPathGrad(raw, replay(raw, ops), native,
				float32(b.X0), float32(b.Y0), float32(b.X1), float32(b.Y1), s0, s1, uint32(b.From), uint32(b.To))
		})
	}
	return d
}

func (d *Drawing) StrokePath(g *Geometry, s Stroke) *Drawing {
	ops, dashes := slices.Clone(g.ops), toF32s(s.Dashes)
	miter := float32(s.MiterLimit)
	if miter == 0 {
		miter = 10
	}
	width, offset := s.width(), float32(s.DashOffset)
	start, end := int(nativeEnum(s.StartCap)), int(nativeEnum(s.EndCap))
	dash, join := int(nativeEnum(s.DashCap)), int(nativeEnum(s.Join))
	switch b := s.Brush.(type) {
	case Color:
		return d.add(func(raw uintptr) {
			gxDlStrokePath(raw, replay(raw, ops), width, miter, offset, start, end, dash, join, dashes, uint32(b))
		})
	case LinearGradient:
		s0, s1 := b.stops()
		return d.add(func(raw uintptr) {
			gxDlStrokePathGrad(raw, replay(raw, ops), width, miter, offset, start, end, dash, join, dashes,
				float32(b.X0), float32(b.Y0), float32(b.X1), float32(b.Y1), s0, s1, uint32(b.From), uint32(b.To))
		})
	}
	return d
}

func (d *Drawing) PushClip(x, y, w, h float64) *Drawing {
	return d.rect(gxOpDlPushClip, x, y, w, h, 0, 0, 0, 0, 0)
}

func (d *Drawing) PopClip() *Drawing {
	return d.add(func(raw uintptr) { gxDlSimple(gxOpDlPopClip, raw) })
}

func (d *Drawing) PushOpacity(opacity float64) *Drawing {
	return d.rect(gxOpDlPushOpacity, opacity, 0, 0, 0, 0, 0, 0, 0, 0)
}

func (d *Drawing) PopOpacity() *Drawing {
	return d.add(func(raw uintptr) { gxDlSimple(gxOpDlPopOpacity, raw) })
}
