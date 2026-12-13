package draw

import (
	"bytes"
	"image"
	"image/color"
	imagedraw "image/draw"
	"image/png"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/GEMILUXVII/BiliBeacon/assets"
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

func TestWrapLinesPreservesShortParagraphs(t *testing.T) {
	canvas := NewCanvas(1, 1, nil)
	canvas.useFont(assets.FontNormal, 28)
	want := []string{"第一行", "", "第三行"}
	if got := canvas.wrapLines("第一行\r\n\n第三行", 500, 3); !slices.Equal(got, want) {
		t.Fatalf("wrapLines = %q, want %q", got, want)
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

func TestWrapLinesKeepsWordsAndPunctuationTogether(t *testing.T) {
	c := NewCanvas(1, 1, nil)
	c.useFont(assets.FontNormal, 28)
	for _, tt := range []struct {
		text, fits string
		want       []string
	}{
		{"小夜曲 Markéta", "小夜曲 Mar", []string{"小夜曲", "Markéta"}},
		{"欢迎大家，晚上好", "欢迎大家", []string{"欢迎大", "家，晚上", "好"}},
		{"直播间", "直播间", []string{"直播间"}},
	} {
		got := c.wrapLines(tt.text, c.MeasureStringWidth(tt.fits), 3)
		if !slices.Equal(got, tt.want) {
			t.Errorf("wrapLines(%q) = %q, want %q", tt.text, got, tt.want)
		}
	}
	width := c.MeasureStringWidth("混排中文")
	lines := c.wrapLines("混排中文中文\xff英文abcdefghij", width, 2)
	if len(lines) != 2 || !strings.HasSuffix(lines[1], "…") {
		t.Fatalf("expected two lines with ellipsis, got %q", lines)
	}
	for _, line := range lines {
		if !utf8.ValidString(line) || c.MeasureStringWidth(line) > width {
			t.Errorf("invalid or overflowing line %q", line)
		}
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

func TestGalleryFillsEachRowAndLimitsImages(t *testing.T) {
	for count := 1; count <= 12; count++ {
		rows := galleryRows(count)
		total := 0
		for _, cols := range rows {
			total += cols
			if cols < 1 || cols > 3 || (count > 1 && cols == 1) {
				t.Errorf("unexpected row layout for %d pictures: %v", count, rows)
			}
		}
		if total != min(count, 9) {
			t.Errorf("%d pictures laid out as %v", count, rows)
		}
	}
	if got := galleryRows(3); !slices.Equal(got, []int{3}) {
		t.Errorf("three pictures should share one row, got %v", got)
	}
}

func TestTwoCoverArticlePaintsBothSlots(t *testing.T) {
	c := NewCanvas(600, 300, nil)
	// 空地址触发本地占位绘制，不依赖外部网络。
	m := &MajorContent{Type: MajorTypeArticle, Article: &ArticleInfo{Covers: []string{"", ""}, Title: "双封面专栏"}}
	h, err := DrawMajorContent(c, m, c.theme, 0, 0, 600, false)
	if err != nil || h != CalcMajorContentHeight(m, 600, false) {
		t.Fatalf("unexpected article layout (height %v, err %v)", h, err)
	}
	for _, x := range []int{100, 500} {
		if _, _, _, a := c.Image().At(x, 40).RGBA(); a == 0 {
			t.Errorf("unpainted article cover at x=%d", x)
		}
	}
	if _, _, _, a := c.Image().At(300, 40).RGBA(); a != 0 {
		t.Error("missing gutter between article covers")
	}
}

func TestCardsAcceptEmptyTitles(t *testing.T) {
	c := NewCanvas(600, 160, nil)
	for _, kind := range []AdditionalType{AdditionalTypeReserve, AdditionalTypeGoods, AdditionalTypeCommon, AdditionalTypeUGC} {
		if _, err := DrawAdditionalCard(c, &AdditionalCard{Type: kind}, c.theme, 0, 0, 600); err != nil {
			t.Errorf("%s: %v", kind, err)
		}
	}
	for _, m := range []MajorContent{
		{Type: MajorTypeArchive, Archive: &ArchiveInfo{}},
		{Type: MajorTypeArticle, Article: &ArticleInfo{}},
		{Type: MajorTypeCommon, Common: &CommonInfo{}},
	} {
		h, err := DrawMajorContent(c, &m, c.theme, 0, 0, 600, true)
		if err != nil || h != CalcMajorContentHeight(&m, 600, true) {
			t.Errorf("%s: height %v, err %v", m.Type, h, err)
		}
	}
}

func TestReportOmitsUnreadableCloudAndInvalidCharts(t *testing.T) {
	height := func(data *LiveReportData) int {
		t.Helper()
		result, err := DrawLiveReport(data, nil)
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(result))
		if err != nil {
			t.Fatal(err)
		}
		return cfg.Height
	}
	base := height(&LiveReportData{})
	d := &LiveReportData{WordCloudImg: []byte("bad png"), GiftDiagram: &TimeSeriesData{}, DanmakuDiagram: &TimeSeriesData{StartTime: 10, EndTime: 10, Points: []TimePoint{{10, 2}}}}
	if got := height(d); got != base {
		t.Errorf("blank sections increased height from %d to %d", base, got)
	}
	d.DanmakuDiagram.EndTime = 11
	if height(d) <= base {
		t.Error("valid short series did not produce a chart")
	}
}

func TestReportPeakIsHighestBucketSum(t *testing.T) {
	cfg := *DefaultChartConfig
	cfg.BucketCount = 2
	data := &TimeSeriesData{StartTime: 1, EndTime: 21, Points: []TimePoint{{1, 6}, {11, 4}, {21, 5}, {22, 20}}}
	c := NewCanvas(1000, 400, nil)
	if peak := c.drawTimeSeries(data, &cfg, 0, 0, true); peak != 9 {
		t.Fatalf("peak = %v, want 9", peak)
	}
}

func TestWordCloudSelectsMostFrequentWithoutMutatingInput(t *testing.T) {
	words := []WordItem{{"低频", 1}, {"高频", 10}}
	before := slices.Clone(words)
	cfg := &WordCloudConfig{MaxWords: 1}
	got, err := GenerateWordCloud(words, cfg)
	if err != nil {
		t.Fatal(err)
	}
	want, err := GenerateWordCloud(before[1:], cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) || !slices.Equal(words, before) {
		t.Error("word limit should keep the highest weight without reordering the input")
	}
}

func TestCardThemeAdaptsLightColorsWithoutChangingDefaults(t *testing.T) {
	first := DefaultTheme.PrimaryColors[0]
	theme := NewCardTheme(640, "#fff; #243960")
	if len(theme.PrimaryColors) != 2 || theme.PrimaryColors[1] != hexColor("#243960") || theme.AccentColor != theme.PrimaryColors[0] {
		t.Fatalf("unexpected custom palette: %v", theme.PrimaryColors)
	}
	r, g, b, _ := theme.PrimaryColors[0].RGBA()
	if max(r, g, b) > 0x7fff {
		t.Errorf("light header still competes with white text: %v", theme.PrimaryColors[0])
	}
	bad := NewCardTheme(0, "#abc;broken")
	if bad.PrimaryColors[0] != first || bad.OutputWidth != DefaultTheme.OutputWidth {
		t.Error("malformed palette or missing width did not fall back to defaults")
	}
	bad.PrimaryColors[0] = color.Black
	if DefaultTheme.PrimaryColors[0] != first {
		t.Error("modifying a card theme changed the default palette")
	}
}

func TestConfiguredCardWidthPreservesAspectRatio(t *testing.T) {
	for name, render := range map[string]func(*Theme) ([]byte, error){
		"live":   func(theme *Theme) ([]byte, error) { return DrawLiveStartCard(&LiveCardData{Title: "开播"}, theme) },
		"report": func(theme *Theme) ([]byte, error) { return DrawLiveReport(&LiveReportData{}, theme) },
		"dynamic": func(theme *Theme) ([]byte, error) {
			return DrawDynamicCard(&DynamicCardData{Content: "图文消息", Official: -1}, theme)
		},
	} {
		t.Run(name, func(t *testing.T) {
			dimensions := func(theme *Theme) image.Config {
				t.Helper()
				b, err := render(theme)
				if err != nil {
					t.Fatal(err)
				}
				cfg, err := png.DecodeConfig(bytes.NewReader(b))
				if err != nil {
					t.Fatal(err)
				}
				return cfg
			}
			full := dimensions(nil)
			half := dimensions(NewCardTheme(500, "#fef;#abc"))
			if full.Width != 1000 || half.Width != 500 || half.Height != (full.Height+1)/2 {
				t.Errorf("invalid scaling: %dx%d -> %dx%d", full.Width, full.Height, half.Width, half.Height)
			}
		})
	}
}
