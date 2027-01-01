package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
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
