package assets

import (
	"testing"
)

func TestLoadFont(t *testing.T) {
	fonts := []string{FontNormal, FontBold, FontCloud, FontEmoji}
	for _, name := range fonts {
		t.Run(name, func(t *testing.T) {
			f, err := LoadFont(name)
			if err != nil {
				t.Fatalf("failed to load font %s: %v", name, err)
			}
			if f == nil {
				t.Fatalf("font %s is nil", name)
			}
		})
	}
}

func TestLoadIcon(t *testing.T) {
	icons := []string{
		IconCaptain, IconCommander, IconGovernor,
		IconPersonal, IconBusiness, IconVIP,
		IconTV, IconTick, IconTickBig, IconTime,
		IconVideo, IconLink, IconBox, IconMask, IconFace,
	}
	for _, name := range icons {
		t.Run(name, func(t *testing.T) {
			img, err := LoadIcon(name)
			if err != nil {
				t.Fatalf("failed to load icon %s: %v", name, err)
			}
			if img == nil {
				t.Fatalf("icon %s is nil", name)
			}
			bounds := img.Bounds()
			if bounds.Dx() == 0 || bounds.Dy() == 0 {
				t.Fatalf("icon %s has zero dimensions", name)
			}
		})
	}
}

func TestGetGuardIcon(t *testing.T) {
	tests := []struct {
		level int
		want  string
	}{
		{1, "governor"},
		{2, "commander"},
		{3, "captain"},
	}
	for _, tc := range tests {
		img, err := GetGuardIcon(tc.level)
		if err != nil {
			t.Errorf("GetGuardIcon(%d) error: %v", tc.level, err)
			continue
		}
		if img == nil {
			t.Errorf("GetGuardIcon(%d) returned nil", tc.level)
		}
	}
}

func TestGetOfficialIcon(t *testing.T) {
	tests := []struct {
		official int
		want     string
	}{
		{0, "personal"},
		{1, "business"},
	}
	for _, tc := range tests {
		img, err := GetOfficialIcon(tc.official)
		if err != nil {
			t.Errorf("GetOfficialIcon(%d) error: %v", tc.official, err)
			continue
		}
		if img == nil {
			t.Errorf("GetOfficialIcon(%d) returned nil", tc.official)
		}
	}
}

func TestGetDefaultFace(t *testing.T) {
	img, err := GetDefaultFace()
	if err != nil {
		t.Fatalf("GetDefaultFace() error: %v", err)
	}
	if img == nil {
		t.Fatal("GetDefaultFace() returned nil")
	}
}
