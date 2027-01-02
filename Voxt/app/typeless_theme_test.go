package main

import (
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/sgl-project/sglang-omni/Voxt/internal/activity"
	"github.com/sgl-project/sglang-omni/Voxt/internal/i18n"
	"github.com/sgl-project/sglang-omni/Voxt/internal/settings"
)

func TestTypelessThemeTokensAndMenuSimplification(t *testing.T) {
	th := *ui.DarkTheme()
	styleThemeTypeless(&th, settings.DefaultPalette)
	if th.Dark {
		t.Fatalf("typeless theme should derive from light base")
	}
	if !isTypelessTheme(&th) {
		t.Fatalf("isTypelessTheme = false, want true")
	}
	under, tip := splitHelpFor(&th, "Short explanation text")
	if under != "" || tip != "Short explanation text" {
		t.Fatalf("splitHelpFor = (%q, %q), want (\"\", \"Short explanation text\")", under, tip)
	}
	groups := settingsGroupsFor(true)
	if len(groups) != 3 {
		t.Fatalf("settingsGroupsFor(true) count = %d, want 3", len(groups))
	}
	if !settings.OverlayDark(settings.Settings{Appearance: settings.Appearance{Theme: settings.ThemeTypeless}}, false) {
		t.Fatalf("OverlayDark for typeless theme should default to dark capsule")
	}
	k := tok(&th)
	if k.Accent != ui.Hex("#2563EB") {
		t.Fatalf("typeless default accent = %v, want #2563EB", k.Accent)
	}
	if k.Sidebar != ui.Hex("#F7F7F8") {
		t.Fatalf("typeless sidebar = %v, want #F7F7F8", k.Sidebar)
	}
}

func TestTypelessCapsuleCompactGeometry(t *testing.T) {
	measure := func(ovSized) (ovMeasured, bool) { return ovMeasured{60, 14}, true }
	style := sessionOverlayLayoutStyle{
		Position:     "bottom",
		Opacity:      0.92,
		Radius:       20,
		Margin:       48,
		HideLiveText: true,
		LiveLines:    false,
		Dark:         true,
		Typeless:     true,
	}
	for _, mode := range []overlayMode{ovRecording, ovWorking} {
		state := &sessionOverlayViewState{
			SessionID: "s1",
			Mode:      mode,
			Pill: sessionPillViewState{
				Kind:         "transcribe",
				Title:        "Transcribe",
				WorkingLabel: "Polishing",
			},
		}
		got := sessionOverlayLayoutFor(state, sessionOverlayLayoutInput{
			Measure: measure,
			Overlay: style,
		})
		if got.Width != typelessCapsuleW || got.Height != typelessCapsuleH {
			t.Fatalf("mode %s capsule = %dx%d, want %dx%d", mode, got.Width, got.Height, typelessCapsuleW, typelessCapsuleH)
		}
		if got.Radius != float32(typelessCapsuleH)/2 {
			t.Fatalf("mode %s radius = %v, want %v", mode, got.Radius, float32(typelessCapsuleH)/2)
		}
	}
}

func TestTypelessHomeFitsSinglePage(t *testing.T) {
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.Local)
	var log activity.Log
	for ago := range 154 {
		day := now.AddDate(0, 0, -ago)
		if ago%7 == 0 {
			continue
		}
		cnt := (ago*7)%40 + 1
		for range cnt {
			log.Add(day, activity.Result{Chars: 42, Spoken: 42, Audio: 10 * time.Second})
		}
	}
	tr := i18n.NewTranslator("en")
	act := buildHomeActivityViewState(tr, log, 0, now, homeUsage{}, "")
	state := homeViewState{
		KeepHistory: true,
		Activity:    &act,
		Shortcuts: []homeShortcutItemViewState{
			{Label: "Dictate", Keys: []string{"Right ⌥"}},
			{Label: "Translate", Keys: []string{"Fn", "Left ⇧"}},
			{Label: "Ask anything", Keys: []string{"Fn", "Space"}},
		},
	}

	const pageW, pageH = 565, 491
	renderFn := func(c *ui.Context) {
		th := *ui.LightTheme()
		styleThemeTypeless(&th, settings.DefaultPalette)
		c.SetTheme(&th)
		ui.Column(c).Fill().Background(tok(&th).Bg).Children(func() {
			homeTypelessPage(c, &state, nil)
		})
	}

	tt := ui.NewTester(renderFn, pageW, pageH)
	frames(tt)
	moreRect, okMore := tt.Find("More")
	if !okMore {
		t.Fatalf("heatmap legend 'More' not found")
	}
	if moreRect.Y+moreRect.H > float32(pageH) {
		t.Fatalf("heatmap legend overflows single page: bottom=%.1f > pageH=%d", moreRect.Y+moreRect.H, pageH)
	}
	scRect, okSC := tt.Find("Shortcuts")
	insRect, okIns := tt.Find("Insights")
	if !okSC || !okIns {
		t.Fatalf("expected Shortcuts (%v) and Insights (%v) visible", okSC, okIns)
	}
	if scRect.X <= insRect.X+insRect.W {
		t.Fatalf("Shortcuts rail wrapped below Insights instead of side-by-side: shortcuts=%+v insights=%+v", scRect, insRect)
	}
	if scRect.Y+scRect.H > float32(pageH) {
		t.Fatalf("Shortcuts rail overflows single page: bottom=%.1f > pageH=%d", scRect.Y+scRect.H, pageH)
	}

	if outPath := os.Getenv("VOXT_TYPELESS_PREVIEW_PNG"); outPath != "" {
		img := ui.Render(renderFn, pageW, pageH, 2)
		f, err := os.Create(outPath)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
	}
}
