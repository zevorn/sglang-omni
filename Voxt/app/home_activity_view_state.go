package main

import (
	"fmt"
	"time"

	"github.com/sgl-project/sglang-omni/Voxt/internal/activity"
	"github.com/sgl-project/sglang-omni/Voxt/internal/i18n"
)

// homeActivityWeeks is how many weeks a calendar page shows: about five
// months, so the days keep a readable size beside the numbers.
const homeActivityWeeks = 22

// homeActivityStatViewState is one of the numbers beside the calendar:
// "12,345" and "characters".
type homeActivityStatViewState struct {
	Period string `json:"period,omitempty"`
	Value  string `json:"value"`
	Label  string `json:"label"`
}

type homeActivityDayViewState struct {
	// Level is the square's shade (activity.Level); Future a day after
	// today, drawn empty. TypelessLevel scales active days across 1..4
	// relative to the visible window so heavy daily usage keeps contrast.
	Level         int `json:"level"`
	TypelessLevel int `json:"typeless_level,omitempty"`
	// Date, Count and Characters are the square's tooltip: its day, its
	// results or that it had none, and the characters those results wrote.
	Date       string `json:"date"`
	Count      string `json:"count"`
	Characters string `json:"characters,omitempty"`
	Future     bool   `json:"future,omitempty"`
}

type homeActivityMonthViewState struct {
	Week  int    `json:"week"`
	Label string `json:"label"`
}

type homeTypelessMetricViewState struct {
	Value string `json:"value"`
	Unit  string `json:"unit"`
	Label string `json:"label"`
}

type homeTypelessInsightsViewState struct {
	Cards         [4]homeTypelessMetricViewState `json:"cards"`
	CalendarStats [3]homeTypelessMetricViewState `json:"calendar_stats"`
}

type homeActivityViewState struct {
	// Stats are today's and the selected period's characters, speech rate and
	// average recognition time.
	Stats    []homeActivityStatViewState   `json:"stats"`
	Weekdays [7]string                     `json:"weekdays"`
	Weeks    [][7]homeActivityDayViewState `json:"weeks"`
	Months   []homeActivityMonthViewState  `json:"months"`
	// Levels is how many shades a day with results has (the legend).
	Levels int `json:"levels"`
	// CanBack: an older page has days; CanForward: this is not today's.
	CanBack    bool                          `json:"can_back"`
	CanForward bool                          `json:"can_forward"`
	Insights   homeTypelessInsightsViewState `json:"insights"`
}

// buildHomeActivityViewState lays out page (0: the weeks up to today) of
// the log's calendar.
func buildHomeActivityViewState(translator *i18n.Translator, log activity.Log, page int, now time.Time, usage homeUsage, period string) homeActivityViewState {
	state := homeActivityViewState{
		CanForward: page > 0,
		Levels:     activity.Levels,
		Stats:      homeActivityStats(translator, log, now, usage, period),
		Insights:   buildTypelessInsights(translator, log.Overview(now)),
	}
	names := []rune("SMTWTFS")
	if translator.Locale() == "zh-Hans" {
		names = []rune("日一二三四五六")
	}
	for weekday, name := range names {
		state.Weekdays[weekday] = string(name)
	}
	today := activity.DayKey(now)
	end := now.AddDate(0, 0, -7*homeActivityWeeks*page)
	weeks := activity.Weeks(end, homeActivityWeeks)
	state.Weeks = make([][7]homeActivityDayViewState, len(weeks))
	var activeCounts []int
	for _, days := range weeks {
		for _, day := range days {
			if c := log.Get(day).Count; c > 0 {
				activeCounts = append(activeCounts, c)
			}
		}
	}
	q1, q2, q3 := activityQuantiles(activeCounts)
	for week, days := range weeks {
		for weekday, day := range days {
			key := activity.DayKey(day)
			result := log.Get(day)
			viewDay := homeActivityDayViewState{
				Level:         activity.Level(result.Count),
				TypelessLevel: relativeLevel(result.Count, q1, q2, q3),
				Future:        key > today,
				Date:          homeActivityDate(translator, day),
				Count:         homeActivityCount(translator, result.Count),
			}
			if result.Chars > 0 {
				viewDay.Characters = groupDigits(result.Chars) + " " + translator.N(result.Chars, "character", "characters")
			}
			state.Weeks[week][weekday] = viewDay
			if day.Day() == 1 {
				state.Months = append(state.Months, homeActivityMonthViewState{Week: week, Label: homeActivityMonth(translator, day.Month())})
			}
		}
	}
	first := activity.DayKey(weeks[0][0])
	for key, day := range log.Days {
		if day.Count > 0 && key < first {
			state.CanBack = true
			break
		}
	}
	return state
}

// homeActivityDate is a square's day, as its tooltip's first line says it.
func homeActivityDate(translator *i18n.Translator, day time.Time) string {
	if translator.Locale() == "zh-Hans" {
		return fmt.Sprintf("%d年%d月%d日", day.Year(), day.Month(), day.Day())
	}
	return day.Format("Jan 2, 2006")
}

// homeActivityCount is a square's results, its tooltip's second line.
func homeActivityCount(translator *i18n.Translator, count int) string {
	if count == 0 {
		return translator.T("No activity")
	}
	return translator.N(count, "%d result", "%d results", count)
}

func (day homeActivityDayViewState) summary() string {
	if day.Characters != "" {
		return day.Count + " " + day.Characters
	}
	return day.Count
}

func homeActivityMonth(translator *i18n.Translator, month time.Month) string {
	if translator.Locale() == "zh-Hans" {
		return fmt.Sprintf("%d月", month)
	}
	return month.String()[:3]
}

// homeActivityStats are Home's four usage numbers. Speed and latency are
// dashes until their timings exist.
func homeActivityStats(translator *i18n.Translator, log activity.Log, now time.Time, usage homeUsage, period string) []homeActivityStatViewState {
	s := log.Stats(now)
	total, label := s.MonthChars, translator.T("30 days")
	first := ""
	switch period {
	case "1d":
		first, label = activity.DayKey(now), translator.T("1 day")
	case "1w", "7d":
		period = "1w" // the old persisted id selects the same menu item
		first, label = activity.DayKey(now.AddDate(0, 0, -6)), translator.T("Last week")
	case "30d":
		first, label = activity.DayKey(now.AddDate(0, 0, -29)), translator.T("30 days")
	case "1y":
		first, label = activity.DayKey(now.AddDate(0, 0, -364)), translator.T("Last year")
	case "90d":
		first, label = activity.DayKey(now.AddDate(0, 0, -89)), translator.T("90 days")
	case "all":
		label = translator.T("All time")
	default:
		period = ""
	}
	if period != "" {
		total = 0
		today := activity.DayKey(now)
		for key, day := range log.Days {
			if key >= first && key <= today {
				total += day.Chars
			}
		}
	}
	speed, latency := "—", "—"
	if s.PerMinute > 0 {
		speed = groupDigits(s.PerMinute)
	}
	if usage.asrCount > 0 {
		latency = translator.T("%.1f s", float64(usage.asrMS)/float64(usage.asrCount)/1000)
	}
	return []homeActivityStatViewState{
		{Value: groupDigits(s.TodayChars), Label: translator.T("Today")},
		{Value: groupDigits(total), Label: label, Period: period},
		{Value: speed, Label: translator.T("Per minute")},
		{Value: latency, Label: translator.T("Latency")},
	}
}

func buildTypelessInsights(translator *i18n.Translator, s activity.Overview) homeTypelessInsightsViewState {
	charVal := formatCompactCount(s.Chars)
	charUnit := translator.T("chars")

	audioHours := float64(s.TotalAudioMS) / 3600000.0
	// Assume baseline typing speed of ~40 characters/min for time saved estimate.
	typingHours := float64(s.Chars) / (40.0 * 60.0)
	savedHours := max(0.0, typingHours-audioHours)
	savedVal, savedUnit := formatHoursOrMinutes(translator, savedHours)
	totalVal, totalUnit := formatHoursOrMinutes(translator, audioHours)

	speedVal := "0"
	if s.PerMinute > 0 {
		speedVal = groupDigits(s.PerMinute)
	}
	dayUnit := translator.T("days")
	return homeTypelessInsightsViewState{
		Cards: [4]homeTypelessMetricViewState{
			{Value: charVal, Unit: charUnit, Label: translator.T("Dictated words")},
			{Value: savedVal, Unit: savedUnit, Label: translator.T("Time saved")},
			{Value: speedVal, Unit: translator.T("chars / min"), Label: translator.T("Average dictation speed")},
			{Value: totalVal, Unit: totalUnit, Label: translator.T("Total dictation time")},
		},
		CalendarStats: [3]homeTypelessMetricViewState{
			{Value: groupDigits(s.ActiveDays), Unit: dayUnit, Label: translator.T("Active days")},
			{Value: groupDigits(s.Streak), Unit: dayUnit, Label: translator.T("Current streak")},
			{Value: groupDigits(s.LongestStreak), Unit: dayUnit, Label: translator.T("Longest streak")},
		},
	}
}

func formatCompactCount(n int) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.2fM", float64(n)/1_000_000.0)
	case n >= 10_000:
		return fmt.Sprintf("%dK", (n+500)/1000)
	default:
		return groupDigits(n)
	}
}

func formatHoursOrMinutes(translator *i18n.Translator, hours float64) (string, string) {
	if hours >= 1.0 {
		return groupDigits(int(hours + 0.5)), translator.T("hrs")
	}
	mins := int(hours*60.0 + 0.5)
	return groupDigits(mins), translator.T("min")
}

func activityQuantiles(counts []int) (q1, q2, q3 int) {
	if len(counts) == 0 {
		return 2, 5, 10
	}
	sorted := append([]int(nil), counts...)
	for i := 1; i < len(sorted); i++ {
		cur := sorted[i]
		j := i - 1
		for j >= 0 && sorted[j] > cur {
			sorted[j+1] = sorted[j]
			j--
		}
		sorted[j+1] = cur
	}
	n := len(sorted)
	q1 = sorted[n/4]
	q2 = sorted[n/2]
	q3 = sorted[(3*n)/4]
	return q1, q2, q3
}

func relativeLevel(count, q1, q2, q3 int) int {
	switch {
	case count <= 0:
		return 0
	case count <= q1:
		return 1
	case count <= q2:
		return 2
	case count <= q3:
		return 3
	default:
		return 4
	}
}
