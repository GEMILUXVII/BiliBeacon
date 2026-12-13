package draw

import (
	"image"
	"image/color"
	imagedraw "image/draw"
	"slices"
	"testing"
)

func TestImageClippingStaysInsideEachTile(t *testing.T) {
	canvas := NewCanvas(100, 50, DefaultTheme)
	canvas.ctx.SetColor(color.White)
	canvas.ctx.Clear()
	red := color.RGBA{R: 220, G: 20, B: 50, A: 255}
	blue := color.RGBA{R: 20, G: 60, B: 220, A: 255}
	solid := func(c color.Color) image.Image {
		img := image.NewRGBA(image.Rect(0, 0, 20, 40))
		imagedraw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, imagedraw.Src)
		return img
	}

	canvas.DrawImageWithShadow(solid(red), 5, 5, 30, 26, 4, 0, 0)
	canvas.DrawImageCover(solid(blue), 50, 5, 30, 26)
	canvas.ctx.SetColor(color.Black)
	canvas.ctx.DrawRectangle(87, 30, 6, 6)
	canvas.ctx.Fill()

	for _, sample := range []struct {
		point image.Point
		want  color.Color
	}{
		{image.Pt(20, 19), red},
		{image.Pt(65, 19), blue},
		{image.Pt(65, 40), color.White},
		{image.Pt(90, 33), color.Black},
	} {
		got := canvas.Image().At(sample.point.X, sample.point.Y)
		if color.RGBAModel.Convert(got) != color.RGBAModel.Convert(sample.want) {
			t.Errorf("pixel %v = %v, want %v", sample.point, got, sample.want)
		}
	}
}

func TestWrapTextPreservesShortParagraphs(t *testing.T) {
	want := []string{"第一行", "", "第三行"}
	if got := wrapText("第一行\r\n\n第三行", 20); !slices.Equal(got, want) {
		t.Fatalf("wrapText = %q, want %q", got, want)
	}
}

func TestHistogramKeepsEndEventInLastBucket(t *testing.T) {
	data := &TimeSeriesData{
		StartTime: 100, EndTime: 125,
		Points: []TimePoint{{99, 90}, {100, 1}, {122, 3}, {125, 12}, {126, 70}},
	}
	want := make([]float64, 20)
	want[0], want[17], want[19] = 1, 3, 12
	if got := calcHistogram(data, len(want)); !slices.Equal(got, want) {
		t.Fatalf("histogram = %v, want %v", got, want)
	}
}

func TestLiveReportLeavesDefaultChartDimensionsIntact(t *testing.T) {
	want := *DefaultChartConfig
	if _, err := DrawLiveReport(&LiveReportData{}, nil); err != nil {
		t.Fatal(err)
	}
	if got := *DefaultChartConfig; got != want {
		t.Fatalf("report modified global chart defaults: got %+v, want %+v", got, want)
	}
}

func TestCircleAvatarFillsMaskForBothOrientations(t *testing.T) {
	for _, size := range []image.Point{{100, 20}, {20, 100}} {
		c := NewCanvas(60, 60, nil)
		src := image.NewRGBA(image.Rectangle{Max: size})
		imagedraw.Draw(src, src.Bounds(), image.White, image.Point{}, imagedraw.Src)
		c.DrawCircleImageSimple(src, 0, 0, 60)
		for _, pt := range []image.Point{{30, 6}, {30, 54}, {6, 30}, {54, 30}} {
			if _, _, _, a := c.Image().At(pt.X, pt.Y).RGBA(); a == 0 {
				t.Errorf("avatar %v left a hole at %v", size, pt)
			}
		}
		if _, _, _, a := c.Image().At(1, 1).RGBA(); a != 0 {
			t.Errorf("avatar %v leaked outside the circle", size)
		}
	}
}
