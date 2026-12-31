package main

// The pill: the mode's icon on
// its tint, which switches the mode; the mode's name or what is being done;
// the selection's quote, the Tab hint, Translate's languages; cancel and
// stop at the end; one thin line under the row, the only thing that moves.

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/sgl-project/sglang-omni/Voxt/internal/i18n"
	"github.com/sgl-project/sglang-omni/Voxt/internal/icons"
	"github.com/sgl-project/sglang-omni/Voxt/internal/overlay/layout"
)

const (
	typelessCapsuleW = 128
	typelessCapsuleH = 34
)

// typelessOverlayCapsule draws the ultra-compact Typeless-style floating capsule:
// centered animated audio waveform bars while recording, smooth rippling dots while polishing.
func typelessOverlayCapsule(c *ui.Context, state *sessionOverlayViewState, look pillLook, actions sessionOverlayActions) {
	pill := &state.Pill
	if state.Mode != ovRecording || pill.Title == pill.WorkingLabel {
		typelessWorkingCapsule(c, state, look, actions)
		return
	}
	k := tok(c.Theme())
	cancelTip := pill.CancelTip
	if cancelTip == "" {
		cancelTip = i18n.T("Cancel")
	}
	ui.Row(c.Key("ov-typeless-rec")).Fill().Padding(0, 7-layout.Border).Gap(6).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		if actions == nil {
			ui.Box(c).Size(20, 20).Shrink(0).Center().Children(func() {
				ui.Icon(c, icons.Close.Linear).Size(12, 12).TextColor(k.Ink(.55))
			})
		} else {
			btn := ui.ButtonBase(c.Key("ov-cancel")).Size(20, 20).Radius(10).Center().Shrink(0).Label(i18n.T("Cancel"))
			tooltip(c, btn, cancelTip)
			iconCol := k.Ink(.52)
			if btn.Hovered() {
				btn.Background(k.Ink(.14))
				iconCol = k.Ink(.95)
			}
			if btn.Children(func() {
				ui.Icon(c, icons.Close.Linear).Size(12, 12).TextColor(iconCol)
			}).Clicked() {
				actions.cancelSession()
			}
		}

		typelessWaveform(c, pill, look)

		if pill.LangText != "" {
			pillLanguage(c, pill, actions)
		}

		stopDot := func() {
			dotColor := ui.Hex("#FF453A")
			if pill.Starting {
				dotColor = k.Ink(.55)
			}
			ui.Box(c).Size(8, 8).Radius(2.5).Background(dotColor)
		}
		if actions == nil {
			ui.Box(c).Size(20, 20).Radius(10).Background(k.Ink(.12)).Shrink(0).Center().Children(stopDot)
		} else {
			btn := ui.ButtonBase(c.Key("ov-stop")).Size(20, 20).Radius(10).Background(k.Ink(.12)).Center().Shrink(0).Label(i18n.T("Stop"))
			tooltip(c, btn, i18n.T("Stop"))
			if btn.Hovered() {
				btn.Background(k.Ink(.22))
			}
			if btn.Children(stopDot).Clicked() {
				actions.stopSession()
			}
		}
	})
}

// typelessWaveform draws 11 centered vertical rounded bars with a gentle bell-curve
// envelope reacting smoothly to real microphone voice levels.
func typelessWaveform(c *ui.Context, pill *sessionPillViewState, look pillLook) {
	const (
		nBars = 11
		barW  = float32(2.6)
		barG  = float32(3.0)
		minH  = float32(3.2)
		maxH  = float32(18.0)
		waveW = nBars*barW + (nBars-1)*barG
	)
	wave := newWaveDraw(c, pill.Levels[:], look.wave, look.phase)
	k := tok(c.Theme())
	starting := pill.Starting
	motion := look.motion
	ui.Box(c.Key("ov-typeless-wave")).Width(waveW).Height(20).Shrink(0).Label(i18n.T("Input level")).Draw(func(p *ui.Painter, r ui.Rect) {
		bars, phase := wave.at(p)
		if motion {
			p.AnimationFrame()
		}
		mid := float64(nBars-1) / 2.0
		for i := 0; i < nBars; i++ {
			// Map 11 symmetric bars onto the 16-bar level window (newest bars near center/right).
			srcIdx := len(bars) - nBars + i
			if srcIdx < 0 {
				srcIdx = 0
			}
			lvl := bars[srcIdx]
			dist := math.Abs(float64(i)-mid) / mid
			envelope := 0.44 + 0.56*math.Cos(dist*math.Pi*0.46)
			h := minH
			if starting {
				if motion {
					shimmer := 0.5 + 0.5*math.Sin(2*math.Pi*phase/1.1+float64(i)*0.55)
					h = minH + float32(4.5*envelope*shimmer)
				} else {
					h = minH + float32(2.5*envelope)
				}
			} else {
				h = minH + (maxH-minH)*float32(lvl*envelope)
				if motion {
					h += float32(layout.WaveIdle(i, lvl, phase) * envelope * 1.15)
				}
			}
			h = min(max(h, minH), maxH)
			x := r.X + float32(i)*(barW+barG)
			bar := ui.Rect{X: x, Y: r.Y + (r.H-h)/2, W: barW, H: h}
			alpha := float32(0.55 + 0.43*envelope)
			if starting {
				alpha *= 0.72
			}
			p.Fill(bar, k.Ink(alpha), barW/2)
		}
	})
}

// typelessWorkingCapsule keeps the exact compact capsule size while polishing,
// displaying smoothly pulsing minimalist dots in the center.
func typelessWorkingCapsule(c *ui.Context, state *sessionOverlayViewState, look pillLook, actions sessionOverlayActions) {
	pill := &state.Pill
	k := tok(c.Theme())
	motion := look.motion
	phase := look.phase
	built := c.Now()
	ui.Row(c.Key("ov-typeless-work")).Fill().Padding(0, 10-layout.Border).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		ui.Box(c.Key("ov-typeless-dots")).Width(46).Height(16).Shrink(0).Label(pill.WorkingLabel).Draw(func(p *ui.Painter, r ui.Rect) {
			t := phase
			if motion {
				p.AnimationFrame()
				t += p.Now().Sub(built).Seconds()
			}
			const (
				nDots = 5
				dotD  = float32(4.2)
				gap   = float32(5.4)
			)
			totalW := nDots*dotD + (nDots-1)*gap
			startX := r.X + (r.W-totalW)/2
			for i := 0; i < nDots; i++ {
				scale, alpha := layout.LoaderDot(t - float64(i)*0.11)
				if !motion {
					scale, alpha = 1, 0.7
				}
				d := dotD * float32(scale)
				cx := startX + float32(i)*(dotD+gap) + dotD/2
				cy := r.Y + r.H/2
				p.Fill(ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}, k.Ink(float32(alpha)), d/2)
			}
		})
		if pill.Slow && actions != nil {
			cancelTip := pill.CancelTip
			if cancelTip == "" {
				cancelTip = i18n.T("Cancel")
			}
			btn := ui.ButtonBase(c.Key("ov-cancel")).Absolute().Right(7 - layout.Border).Top((typelessCapsuleH - 20) / 2).Size(20, 20).Radius(10).Center().Label(i18n.T("Cancel"))
			tooltip(c, btn, cancelTip)
			if btn.Hovered() {
				btn.Background(k.Ink(.14))
			}
			if btn.Children(func() {
				ui.Icon(c, icons.Close.Linear).Size(12, 12).TextColor(k.Ink(.75))
			}).Clicked() {
				actions.cancelSession()
			}
		}
	})
}

// voiceFace is the pill's and the notice's face at the overlay's opacity
// (alpha) and radius (Settings → Overlay).
func voiceFace(c *ui.Context, e ui.Element, radius, alpha float32) ui.Element {
	return faceStyle(c, e, radius, alpha)
}

// voiceFaceFill is the face's colour at the overlay's opacity alpha.
func voiceFaceFill(t *ui.Theme, alpha float32) ui.Color { return popAt(tok(t), alpha) }

// pillName is the mode's name after its icon: dim while it starts (the
// starting icon says what it waits for); named for a screen reader as the
// recording's mode.
func pillName(c *ui.Context, state *sessionOverlayViewState) {
	k := tok(c.Theme())
	color := k.Text
	if state.Mode == ovRecording && state.Pill.Starting {
		color = k.Text2
	}
	ui.Text(c, state.Pill.Title).FontSize(12).FontWeight(600).TextColor(color).SingleLine().Shrink(0).
		Label(i18n.T("Recording mode: %s", state.Pill.Title))
}

// pillRowW is how wide overlayPill draws its row and what shows in it:
// pillRowFit's, as the window was sized; without actions (Settings'
// preview) less the controls it does not draw.
func pillRowW(c *ui.Context, state *sessionOverlayViewState, actions sessionOverlayActions) (float32, pillParts) {
	measure := func(k ovSized) (float32, bool) { w, _ := c.MeasureText(k.wrap, k.span()); return w, true }
	pill := &state.Pill
	scene := float32(0)
	if pill.SceneText != "" {
		scene, _ = measure(sceneText(pill.SceneText))
	}
	row, parts, _ := pillRowFit(pill, scene, measure)
	return float32(row), parts
}

// pillHint is the Tab hint, in text.tertiary.
func pillHint(c *ui.Context, hint string) {
	ui.Text(c, hint).FontSize(layout.HintSize).TextColor(tok(c.Theme()).Text3).SingleLine().Shrink(0)
}

func hintText(text string) ovSized { return ovSized{text, layout.HintSize, 0, 0, "", 0} }

func langText(text string) ovSized { return ovSized{text, layout.HintSize, 500, 0, "", 0} }

// langArrow is the language chip's arrow, langArrowW with the gap before it.
const langArrow, langArrowW = 10, 14

// chipW is the language chip's width for its text width w (the arrow's
// room is always there: the row does not move when the recording ends).
func chipW(w float32) float32 { return w + langArrowW + 2*layout.ChipPadX }

// vTile is a mode's tile: its icon in a small square, neutral (the state's
// one green is its end key or its main action).
const vTile = 22

func voiceModeTile(c *ui.Context, icon icons.Icon, label string) {
	k := tok(c.Theme())
	ui.Box(c).Size(vTile, vTile).Radius(vRadiusKey).Background(k.Fill).Shrink(0).Center().Children(func() {
		ui.Icon(c, icon.Linear).Size(14, 14).TextColor(k.Text70).Shrink(0).Label(label)
	})
}

// voiceKindIcon is a mode's line icon.
func voiceKindIcon(kind string) icons.Icon {
	switch kind {
	case "translate":
		return icons.VoxtTranslate
	case "rewrite":
		return icons.VoxtRewrite
	}
	return icons.VoxtTranscribe
}

// pillModeIcon is the mode's icon on a neutral chip (the end key is the
// state's one green); while the recording may
// switch, a click switches to the next mode, as Tab does.
func pillModeIcon(c *ui.Context, pill *sessionPillViewState, actions sessionOverlayActions) {
	icon := func() {
		voiceModeTile(c, voiceKindIcon(pill.Kind), pill.Title)
	}
	if !pill.CanSwitch || actions == nil {
		ui.Box(c).Size(layout.IconSlot, layout.RowH).Shrink(0).Center().Children(icon)
		return
	}
	button := tooltip(c, ui.ButtonBase(c.Key("ov-mode")).Size(layout.IconSlot, layout.RowH).Shrink(0).Center().
		Label(i18n.T("Switch mode")), withKeys(i18n.T("Switch mode"), "Tab"))
	if button.Children(icon).Clicked() {
		actions.switchNext()
	}
}

// pillLanguage is Translate's target on the row, "→ 中文 ⌄": while the
// recording may change, a click opens the languages.
func pillLanguage(c *ui.Context, pill *sessionPillViewState, actions sessionOverlayActions) {
	k := tok(c.Theme())
	can := pill.CanSwitch && actions != nil
	chip := ui.ButtonBase(c.Key("ov-lang")).Height(layout.ChipH).Shrink(0).Padding(0, layout.ChipPadX).
		Radius(vRadiusKey).Border(hairline, k.PopLine).Label(pill.LangText).Disabled(!can)
	if can {
		chip.Tooltip(i18n.T("Change language"))
		if chip.Hovered() {
			chip.Background(k.Fill)
		}
	}
	if chip.Children(func() {
		ui.Row(c).Gap(langArrowW - langArrow).AlignItems(ui.Center).Children(func() {
			ui.Text(c, pill.LangText).FontSize(layout.HintSize).FontWeight(500).TextColor(k.Text).SingleLine().Shrink(0)
			if can {
				ui.Icon(c, icons.AltArrowDown.Linear).Size(langArrow, langArrow).TextColor(k.Text3).Shrink(0)
			}
		})
	}).Clicked() {
		actions.togglePillLangMenu()
	}
}

// pillControls are the row's end: × (its tooltip names the cancel
// shortcut), and
// while it records the green stop square, the state's one green; only
// a picture in Settings' preview (no actions).
func pillControls(c *ui.Context, recording bool, cancelTip string, actions sessionOverlayActions) {
	if actions == nil {
		ui.Row(c).Height(layout.RowH).Shrink(0).Gap(layout.CtrlGap).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(layout.CtrlBtn, layout.CtrlBtn).Shrink(0).Center().Children(func() {
				ui.Icon(c, icons.Close.Linear).Size(14, 14).TextColor(tok(c.Theme()).Text70)
			})
			voiceEndKey(c)
		})
		return
	}
	k := tok(c.Theme())
	if cancelTip == "" {
		cancelTip = i18n.T("Cancel")
	}
	button := func(key, label, tip string, body func()) bool {
		b := ui.ButtonBase(c.Key(key)).Size(layout.CtrlBtn, layout.CtrlBtn).Radius(vRadiusControl).Center().Shrink(0).Label(label)
		tooltip(c, b, tip)
		if b.Hovered() {
			b.Background(k.Fill)
		}
		return b.Children(body).Clicked()
	}
	ui.Row(c.Key("ov-controls")).Height(layout.RowH).Shrink(0).Gap(layout.CtrlGap).AlignItems(ui.Center).Children(func() {
		if button("ov-cancel", i18n.T("Cancel"), cancelTip, func() {
			ui.Icon(c, icons.Close.Linear).Size(14, 14).TextColor(k.Text70)
		}) {
			actions.cancelSession()
		}
		if !recording {
			return
		}
		if button("ov-stop", i18n.T("Stop"), i18n.T("Stop"), func() {
			voiceEndKey(c)
		}) {
			actions.stopSession()
		}
	})
}

// voiceEndKey is the face of the key that ends a recording: a green
// square with the stop mark in it.
func voiceEndKey(c *ui.Context) {
	k := tok(c.Theme())
	ui.Box(c).Size(layout.CtrlBtn, layout.CtrlBtn).Radius(vRadiusControl).Background(k.Accent).Shrink(0).Center().Children(func() {
		ui.Box(c).Size(layout.StopD, layout.StopD).Radius(2).Background(k.OnAccent)
	})
}

// pillLine is the recording bar's thin line, on its bottom edge,
// vInsetLine in from either side, with no track, in text.secondary (the
// stop square is the green): its length follows the voice, still while
// it starts.
func pillLine(c *ui.Context, state *sessionOverlayViewState, look pillLook) {
	pill := &state.Pill
	level := 0.0
	if pill.Heard {
		for _, v := range pill.Levels[len(pill.Levels)-3:] {
			level = max(level, v)
		}
	}
	line := thinLine{Mode: lineListen, Epoch: c.Now().Add(-secondsDuration(look.phase)), Motion: look.motion, Level: level, Bare: true, Quiet: true}
	w := float32(max(look.w, layout.PillW)) - 2*vInsetLine
	drawThinLine(c, "ov-line", w, line).Label(i18n.T("Input level")).Absolute().Left(vInsetLine - layout.Border).Bottom(0)
}

// vInsetLine is how far in from a surface's sides its bottom line starts.
const vInsetLine = 12

func secondsDuration(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }
