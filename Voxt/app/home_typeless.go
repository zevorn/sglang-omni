package main

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/sgl-project/sglang-omni/Voxt/internal/i18n"
	"github.com/sgl-project/sglang-omni/Voxt/internal/icons"
)

var (
	typelessCanvasPanelBg = ui.Hex("#F5F6F8")
	typelessCardBorder    = ui.RGBA(17, 24, 39, .055)
	typelessCardShadow    = ui.RGBA(15, 23, 42, .04)
	typelessDotColor      = ui.RGBA(148, 163, 184, .20)
	typelessKeyBorder     = ui.Hex("#E2E5EC")
	typelessHeatEmpty     = ui.Hex("#F3F4F6")
	typelessHeatLevels    = [4]ui.Color{
		ui.Hex("#DCE8FD"),
		ui.Hex("#A6C5FA"),
		ui.Hex("#6498F6"),
		ui.Hex("#2563EB"),
	}
)

func homeTypelessPage(c *ui.Context, state *homeViewState, actions homeActions) {
	t := c.Theme()
	k := tok(t)
	ui.Box(c).Height(px(t, 10)).Shrink(0).DragWindow()
	pageScroll(c, "home-scroll").Grow(1).MinHeight(0).Children(func() {
		ui.Column(c).FillWidth().MaxWidth(px(t, 980)).AlignSelf(ui.Center).
			Padding(px(t, 4), px(t, 20), px(t, 14)).Gap(px(t, 10)).Children(func() {
			if state.Error != "" {
				notice(c, "home-history-error", noticeError, i18n.T("Could not read the history."), state.Error, nil, nil)
			}
			ui.Text(c, i18n.T("Speak, don't type")).
				FontSize(px(t, 24)).FontWeight(700).TextColor(k.Text).SingleLine().LineHeight(1.15)

			ui.Row(c.Key("typeless-home-body")).Wrap().Gap(px(t, 12)).AlignItems(ui.Start).Children(func() {
				ui.Column(c.Key("typeless-home-main")).Grow(1).Basis(px(t, 340)).MinWidth(0).Gap(px(t, 10)).Children(func() {
					homeTypelessInsightsPanel(c, state, actions)
					if len(state.Missing) > 0 {
						homeReadiness(c, state, actions)
					}
				})
				homeTypelessRightRail(c, state, actions)
			})
		})
	})
}

func homeTypelessInsightsPanel(c *ui.Context, state *homeViewState, actions homeActions) {
	t := c.Theme()
	k := tok(t)
	act := state.Activity
	panel := ui.Column(c.Key("typeless-insights")).
		Background(typelessCanvasPanelBg).
		Radius(px(t, 16)).
		Padding(px(t, 12), px(t, 14)).
		Gap(px(t, 8)).
		Clip().
		Draw(func(p *ui.Painter, r ui.Rect) {
			step := px(t, 14)
			dot := px(t, 1.5)
			for y := r.Y + step; y < r.Y+r.H-step/2; y += step {
				for x := r.X + step; x < r.X+r.W-step/2; x += step {
					p.Fill(ui.Rect{X: x, Y: y, W: dot, H: dot}, typelessDotColor, dot/2)
				}
			}
		})
	panel.Children(func() {
		ui.Row(c.Key("typeless-insights-header")).AlignItems(ui.Center).Children(func() {
			ui.Text(c, i18n.T("Insights")).FontSize(px(t, 15)).FontWeight(600).TextColor(k.Text70).SingleLine()
			ui.Spacer(c)
			shareBtn := ui.ButtonBase(c.Key("home-share")).
				Height(px(t, 24)).Padding(0, px(t, 10)).Radius(px(t, 12)).
				Gap(px(t, 5)).AlignItems(ui.Center).
				Background(ui.Hex("#FFFFFF")).Border(1, typelessKeyBorder).
				Shadow(0, 1, 2, 0, typelessCardShadow).
				Label(i18n.T("Share"))
			if shareBtn.Hovered() {
				shareBtn.Background(ui.Hex("#F9FAFB"))
			}
			shareBtn.Children(func() {
				ui.Icon(c, icons.UploadMinimalistic.Linear).Size(px(t, 12), px(t, 12)).TextColor(k.Text)
				ui.Text(c, i18n.T("Share")).FontSize(px(t, 11.5)).FontWeight(500).TextColor(k.Text).SingleLine()
			})
			if shareBtn.Clicked() {
				actions.openInsightsShare()
			}
		})

		if !state.KeepHistory {
			caption(c, i18n.T("History is off, so nothing is counted."))
			return
		}
		if act == nil {
			return
		}

		cards := act.Insights.Cards
		ui.Row(c.Key("typeless-metrics-row-0")).Gap(px(t, 8)).AlignItems(ui.Stretch).Children(func() {
			homeTypelessMetricCard(c, "metric-0", cards[0])
			homeTypelessMetricCard(c, "metric-1", cards[1])
		})
		ui.Row(c.Key("typeless-metrics-row-1")).Gap(px(t, 8)).AlignItems(ui.Stretch).Children(func() {
			homeTypelessMetricCard(c, "metric-2", cards[2])
			homeTypelessMetricCard(c, "metric-3", cards[3])
		})

		homeTypelessCalendarCard(c, act, actions)
	})
}

func homeTypelessMetricCard(c *ui.Context, key string, m homeTypelessMetricViewState) {
	t := c.Theme()
	k := tok(t)
	ui.Column(c.Key(key)).Grow(1).Basis(0).MinWidth(0).
		Background(ui.Hex("#FFFFFF")).
		Radius(px(t, 12)).
		Border(1, typelessCardBorder).
		Shadow(0, 1, 2, 0, typelessCardShadow).
		Padding(px(t, 10), px(t, 14)).
		Gap(px(t, 2)).
		Children(func() {
			ui.Row(c).Gap(px(t, 4)).AlignItems(ui.End).Children(func() {
				ui.Text(c, m.Value).FontSize(px(t, 20)).FontWeight(700).TextColor(k.Text).FontFeatures("tnum").SingleLine().LineHeight(1.15)
				ui.Text(c, m.Unit).FontSize(px(t, 11)).FontWeight(600).TextColor(k.Text).SingleLine().Margin(0, 0, px(t, 2), 0)
			})
			ui.Text(c, m.Label).FontSize(px(t, 11)).TextColor(k.Text2).SingleLine()
		})
}

func homeTypelessCalendarCard(c *ui.Context, act *homeActivityViewState, actions homeActions) {
	t := c.Theme()
	k := tok(t)
	ui.Column(c.Key("home-activity")).
		Background(ui.Hex("#FFFFFF")).
		Radius(px(t, 12)).
		Border(1, typelessCardBorder).
		Shadow(0, 1, 2, 0, typelessCardShadow).
		Padding(px(t, 12), px(t, 14)).
		Gap(px(t, 8)).
		Children(func() {
			ui.Row(c.Key("typeless-cal-stats")).Gap(px(t, 28)).Wrap().Children(func() {
				for idx, stat := range act.Insights.CalendarStats {
					ui.Column(c.Key("cal-stat-" + strconv.Itoa(idx))).Gap(px(t, 2)).Shrink(0).Children(func() {
						ui.Row(c).Gap(px(t, 3)).AlignItems(ui.End).Children(func() {
							ui.Text(c, stat.Value).FontSize(px(t, 18)).FontWeight(700).TextColor(k.Text).FontFeatures("tnum").SingleLine().LineHeight(1.15)
							ui.Text(c, stat.Unit).FontSize(px(t, 10.5)).FontWeight(600).TextColor(k.Text).SingleLine().Margin(0, 0, px(t, 2), 0)
						})
						ui.Text(c, stat.Label).FontSize(px(t, 10.5)).TextColor(k.Text2).SingleLine()
					})
				}
			})

			homeTypelessActivityGrid(c, act, actions)

			ui.Row(c.Key("activity-legend")).Gap(px(t, 5)).AlignItems(ui.Center).Children(func() {
				ui.Text(c, i18n.T("Less")).FontSize(px(t, 10)).TextColor(k.Text2).SingleLine()
				ui.Row(c.Key("legend-squares")).Gap(px(t, 3)).Children(func() {
					for level := 0; level <= act.Levels; level++ {
						typelessHeatSquare(c.Key("legend-"+strconv.Itoa(level)), level, false, 1).
							Size(px(t, 9), px(t, 9))
					}
				})
				ui.Text(c, i18n.T("More")).FontSize(px(t, 10)).TextColor(k.Text2).SingleLine()
			})
		})
}

func homeTypelessActivityGrid(c *ui.Context, act *homeActivityViewState, actions homeActions) {
	t := c.Theme()
	k := tok(t)
	gap := px(t, 3)
	maxGridW := px(t, 14) + float32(len(act.Weeks))*(px(t, 12)+gap)
	grid := ui.Column(c.Key("activity-grid")).Gap(gap).FillWidth().MaxWidth(maxGridW)
	tl := grid.Timeline("light", ui.TimelineOptions{})
	lit := make([]float32, len(act.Weeks))
	for week := range lit {
		lit[week] = tl.Tween(ui.Tween{From: 0, To: 1, Duration: activityLight, Ease: ui.EaseOut}, ui.AtTime(time.Duration(week)*activityStagger))
	}
	dayLetters := [7]string{"S", "M", "T", "W", "T", "F", "S"}
	grid.Children(func() {
		for weekday := range 7 {
			ui.Row(c.Key("weekday-" + strconv.Itoa(weekday))).Gap(gap).AlignItems(ui.Center).Children(func() {
				ui.Text(c, dayLetters[weekday]).FontSize(px(t, 9.5)).TextColor(k.Text3).SingleLine().Width(px(t, 12)).Shrink(0)
				for week, days := range act.Weeks {
					day := days[weekday]
					lvl := day.TypelessLevel
					if lvl == 0 && day.Level > 0 {
						lvl = day.Level
					}
					sq := typelessHeatSquare(c.Key(strconv.Itoa(week)), lvl, day.Future, lit[week]).Grow(1).Basis(0).AspectRatio(1)
					if !day.Future {
						sq.Label(day.Date + " " + day.summary())
						activityTip(c, sq, day)
					}
				}
			})
		}
		ui.Row(c.Key("activity-months")).Gap(gap).AlignItems(ui.Center).Padding(px(t, 2), 0, 0, 0).Children(func() {
			if activityArrow(c.Key("activity-back"), icons.AltArrowLeft, i18n.T("Earlier weeks"), act.CanBack) {
				actions.activityBack()
			}
			labels := map[int]string{}
			last := -3
			for _, month := range act.Months {
				if month.Week-last >= 3 {
					labels[month.Week], last = month.Label, month.Week
				}
			}
			for week := range act.Weeks {
				ui.Box(c.Key(strconv.Itoa(week))).Grow(1).Basis(0).Children(func() {
					if label := labels[week]; label != "" {
						ui.Text(c, label).FontSize(px(t, 10)).TextColor(k.Text3).SingleLine().Width(px(t, 36)).Absolute().Left(0).Top(px(t, -6))
					}
				})
			}
			if activityArrow(c.Key("activity-forward"), icons.AltArrowRight, i18n.T("Later weeks"), act.CanForward) {
				actions.activityForward()
			}
		})
	})
}

func typelessHeatSquare(c *ui.Context, level int, future bool, lit float32) ui.Element {
	t := c.Theme()
	rad := px(t, 3)
	sq := ui.Box(c).Radius(rad).Shrink(0)
	switch {
	case future:
		sq.Border(1, ui.Hex("#E5E7EB"))
	case level <= 0:
		sq.Background(typelessHeatEmpty)
	default:
		idx := min(level, len(typelessHeatLevels)) - 1
		sq.Background(typelessHeatEmpty).Children(func() {
			ui.Box(c).Fill().Radius(rad).Background(typelessHeatLevels[idx]).Opacity(lit)
		})
	}
	return sq
}

func homeTypelessRightRail(c *ui.Context, state *homeViewState, actions homeActions) {
	t := c.Theme()
	k := tok(t)
	if len(state.Shortcuts) == 0 {
		return
	}
	ui.Column(c.Key("typeless-home-rail")).Width(px(t, 152)).Shrink(0).Gap(px(t, 10)).Children(func() {
		box := ui.ButtonBase(c.Key("typeless-shortcuts-card")).
			Column().AlignItems(ui.Start).
			Background(typelessCanvasPanelBg).
			Radius(px(t, 14)).
			Padding(px(t, 12), px(t, 14)).
			Gap(px(t, 10)).
			Label(i18n.T("Shortcuts"))
		if box.Hovered() {
			box.Background(ui.Hex("#EFF1F5"))
		}
		box.Children(func() {
			for idx, sc := range state.Shortcuts {
				ui.Column(c.Key("sc-" + strconv.Itoa(idx))).Gap(px(t, 4)).Children(func() {
					ui.Text(c, sc.Label).FontSize(px(t, 11.5)).TextColor(k.Text2).SingleLine()
					ui.Row(c).Wrap().Gap(px(t, 4)).Children(func() {
						for ki, keyText := range sc.Keys {
							typelessKeycap(c, "k-"+strconv.Itoa(ki), keyText)
						}
					})
				})
			}
		})
		if box.Clicked() {
			actions.navigate("/settings/shortcuts")
		}
	})
}

func typelessKeycap(c *ui.Context, key, text string) {
	t := c.Theme()
	k := tok(t)
	ui.Row(c.Key(key)).
		Background(ui.Hex("#FFFFFF")).
		Border(1, typelessKeyBorder).
		Radius(px(t, 6)).
		Shadow(0, 1, 1, 0, typelessCardShadow).
		Padding(px(t, 3), px(t, 8)).
		AlignItems(ui.Center).
		Shrink(0).
		Children(func() {
			ui.Text(c, text).FontSize(px(t, 11.5)).FontWeight(600).TextColor(k.Text).SingleLine()
		})
}
