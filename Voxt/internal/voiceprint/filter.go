package voiceprint

import (
	"context"
	"encoding/binary"
	"time"

	"github.com/sgl-project/sglang-omni/Voxt/internal/vad"
)

const (
	filterMergeGapMS    = 350
	filterMinWinMS      = 450
	filterSplitTurnMS   = 2400
	filterWindowMS      = 1800
	filterHopMS         = 900
	filterTailMinMS     = 600
	filterTinyAttachMS  = 500
	filterEdgePadMS     = 80
	filterFadeMS        = 6
	filterCutSilenceMS  = 160
	filterWindowRelax   = 0.10
	filterShortClipRelax = 0.05
)

// FilterResult is the outcome of segment-level owner speech filtering.
type FilterResult struct {
	Matched         bool
	Filtered        bool
	PCM             []byte
	Score           float64
	BestScore       float64
	MinScore        float64
	Threshold       float64
	KeptSegments    int
	DroppedSegments int
	KeptDuration    time.Duration
	DroppedDuration time.Duration
}

type sampleSpan struct {
	start int
	end   int
}

type scoredWindow struct {
	span  sampleSpan
	score float64
	keep  bool
}

// FilterOwnerPCM scores voiced segments against the enrolled owner profile and
// excises non-owner speech segments instead of discarding the entire recording.
// When all voiced segments belong to the owner, Filtered is false and the
// caller may keep its live streaming transcript with zero extra ASR latency.
func FilterOwnerPCM(ctx context.Context, enc Encoder, p Profile, pcm []byte, threshold float64) (FilterResult, error) {
	if !p.Valid() {
		return FilterResult{}, ErrNotEnrolled
	}
	if len(pcm) < 2 {
		return FilterResult{Threshold: ClampThreshold(threshold)}, ErrTooShort
	}
	pcm = pcm[:len(pcm)&^1]
	th := ClampThreshold(threshold)
	totalSamples := len(pcm) / 2

	analysis := vad.Analyze(pcm, SampleRate, vad.Defaults())
	turns := mergeSpeechTurns(analysis.Segments, totalSamples, msToSamples(filterMergeGapMS))

	windows, tinyFragments := buildScoringWindows(turns)
	if len(windows) <= 1 {
		res, err := VerifyPCM(ctx, enc, p, pcm, th)
		if err != nil {
			return FilterResult{Threshold: th}, err
		}
		matched := res.Matched
		if !matched && res.SpeechDuration < 2500*time.Millisecond {
			shortTh := max(MinThreshold, th-filterShortClipRelax)
			matched = res.Score >= shortTh
		}
		return FilterResult{
			Matched:         matched,
			Filtered:        false,
			Score:           res.Score,
			BestScore:       res.Score,
			MinScore:        res.Score,
			Threshold:       th,
			KeptSegments:    boolInt(matched),
			DroppedSegments: boolInt(!matched),
			KeptDuration:    durIf(matched, res.SpeechDuration),
			DroppedDuration: durIf(!matched, res.SpeechDuration),
		}, nil
	}

	winTh := max(MinThreshold, th-filterWindowRelax)
	scored := make([]scoredWindow, 0, len(windows))
	bestScore := -1.0
	minScore := 2.0
	keptWins := 0
	droppedWins := 0

	for _, w := range windows {
		chunk := pcm[w.start*2 : w.end*2]
		vec, err := enc.Encode(ctx, chunk)
		if err != nil {
			return FilterResult{}, err
		}
		sc, err := Score(p, vec)
		if err != nil {
			return FilterResult{}, err
		}
		if sc > bestScore {
			bestScore = sc
		}
		if sc < minScore {
			minScore = sc
		}
		keep := sc >= winTh
		if keep {
			keptWins++
		} else {
			droppedWins++
		}
		scored = append(scored, scoredWindow{span: w, score: sc, keep: keep})
	}

	if keptWins == 0 {
		return FilterResult{
			Matched:         false,
			Filtered:        false,
			Score:           bestScore,
			BestScore:       bestScore,
			MinScore:        minScore,
			Threshold:       th,
			KeptSegments:    0,
			DroppedSegments: droppedWins,
			DroppedDuration: spansDuration(turns),
		}, nil
	}

	if droppedWins == 0 {
		finalScore := bestScore
		matched := bestScore >= th
		if !matched {
			res, err := VerifyPCM(ctx, enc, p, pcm, th)
			if err != nil {
				return FilterResult{}, err
			}
			finalScore = res.Score
			matched = res.Matched
		}
		return FilterResult{
			Matched:         matched,
			Filtered:        false,
			Score:           finalScore,
			BestScore:       bestScore,
			MinScore:        minScore,
			Threshold:       th,
			KeptSegments:    keptWins,
			DroppedSegments: 0,
			KeptDuration:    spansDuration(turns),
		}, nil
	}

	var keptSpans []sampleSpan
	var rejectedSpans []sampleSpan
	for _, sw := range scored {
		if sw.keep {
			keptSpans = append(keptSpans, sw.span)
		} else {
			rejectedSpans = append(rejectedSpans, sw.span)
		}
	}
	keptSpans = unionSpans(keptSpans)
	rejectedOnly := subtractSpans(unionSpans(rejectedSpans), keptSpans)

	// Attach tiny voiced fragments near kept owner spans when they do not overlap rejected speech.
	attachGap := msToSamples(filterTinyAttachMS)
	for _, frag := range tinyFragments {
		if overlapsAny(frag, rejectedOnly) {
			continue
		}
		if nearAny(frag, keptSpans, attachGap) {
			keptSpans = append(keptSpans, frag)
		}
	}
	keptSpans = unionSpans(keptSpans)
	keptSpans = padSpansSafely(keptSpans, rejectedOnly, totalSamples, msToSamples(filterEdgePadMS))

	filteredPCM := extractSpansPCM(pcm, keptSpans, msToSamples(filterFadeMS), msToSamples(filterCutSilenceMS))
	keptDur := pcmDuration(len(filteredPCM))
	if keptDur < MinSpeechDuration {
		return FilterResult{
			Matched:         false,
			Filtered:        false,
			Score:           bestScore,
			BestScore:       bestScore,
			MinScore:        minScore,
			Threshold:       th,
			KeptSegments:    0,
			DroppedSegments: len(windows),
			DroppedDuration: spansDuration(turns),
		}, nil
	}

	// Verify the combined kept audio against the owner's full threshold so a borderline
	// non-owner clip cannot pass through solely via the relaxed window threshold.
	verifyAudio := filteredPCM
	maxBytes := int(MaxVerifyDuration/time.Second) * SampleRate * 2
	if len(verifyAudio) > maxBytes {
		verifyAudio = verifyAudio[:maxBytes]
	}
	vec, err := enc.Encode(ctx, verifyAudio)
	if err != nil {
		return FilterResult{}, err
	}
	combinedScore, err := Score(p, vec)
	if err != nil {
		return FilterResult{}, err
	}
	matched := combinedScore >= th || (keptDur < 2500*time.Millisecond && bestScore >= th && combinedScore >= winTh)
	if !matched {
		return FilterResult{
			Matched:         false,
			Filtered:        false,
			Score:           combinedScore,
			BestScore:       bestScore,
			MinScore:        minScore,
			Threshold:       th,
			KeptSegments:    0,
			DroppedSegments: len(windows),
			DroppedDuration: spansDuration(turns),
		}, nil
	}

	return FilterResult{
		Matched:         true,
		Filtered:        true,
		PCM:             filteredPCM,
		Score:           combinedScore,
		BestScore:       bestScore,
		MinScore:        minScore,
		Threshold:       th,
		KeptSegments:    keptWins,
		DroppedSegments: droppedWins,
		KeptDuration:    spansDuration(keptSpans),
		DroppedDuration: spansDuration(rejectedOnly),
	}, nil
}

func msToSamples(ms int) int {
	return ms * SampleRate / 1000
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func durIf(ok bool, d time.Duration) time.Duration {
	if ok {
		return d
	}
	return 0
}

func mergeSpeechTurns(segs []vad.Segment, n, maxGap int) []sampleSpan {
	var out []sampleSpan
	for _, s := range segs {
		st := max(0, s.Start)
		en := min(n, s.End)
		if en <= st {
			continue
		}
		if len(out) > 0 && st-out[len(out)-1].end <= maxGap {
			if en > out[len(out)-1].end {
				out[len(out)-1].end = en
			}
			continue
		}
		out = append(out, sampleSpan{start: st, end: en})
	}
	return out
}

func buildScoringWindows(turns []sampleSpan) (windows []sampleSpan, tiny []sampleSpan) {
	minWin := msToSamples(filterMinWinMS)
	splitTurn := msToSamples(filterSplitTurnMS)
	winLen := msToSamples(filterWindowMS)
	hop := msToSamples(filterHopMS)
	tailMin := msToSamples(filterTailMinMS)

	for _, t := range turns {
		dur := t.end - t.start
		if dur < minWin {
			tiny = append(tiny, t)
			continue
		}
		if dur <= splitTurn {
			windows = append(windows, t)
			continue
		}
		for pos := t.start; pos < t.end; pos += hop {
			end := pos + winLen
			if end >= t.end {
				rem := t.end - pos
				if len(windows) > 0 && windows[len(windows)-1].end > t.start && rem < tailMin {
					windows[len(windows)-1].end = t.end
				} else {
					st := max(t.start, t.end-winLen)
					if len(windows) == 0 || windows[len(windows)-1].start != st || windows[len(windows)-1].end != t.end {
						windows = append(windows, sampleSpan{start: st, end: t.end})
					}
				}
				break
			}
			windows = append(windows, sampleSpan{start: pos, end: end})
		}
	}
	return windows, tiny
}

func unionSpans(spans []sampleSpan) []sampleSpan {
	if len(spans) <= 1 {
		return spans
	}
	cp := append([]sampleSpan(nil), spans...)
	// Insertion sort is optimal for small segment counts (typically 2-30).
	for i := 1; i < len(cp); i++ {
		cur := cp[i]
		j := i - 1
		for j >= 0 && cp[j].start > cur.start {
			cp[j+1] = cp[j]
			j--
		}
		cp[j+1] = cur
	}
	out := []sampleSpan{cp[0]}
	for _, s := range cp[1:] {
		last := &out[len(out)-1]
		if s.start <= last.end {
			if s.end > last.end {
				last.end = s.end
			}
		} else {
			out = append(out, s)
		}
	}
	return out
}

func subtractSpans(base, cut []sampleSpan) []sampleSpan {
	if len(base) == 0 || len(cut) == 0 {
		return base
	}
	var out []sampleSpan
	for _, b := range base {
		cur := []sampleSpan{b}
		for _, c := range cut {
			var next []sampleSpan
			for _, seg := range cur {
				if c.end <= seg.start || c.start >= seg.end {
					next = append(next, seg)
					continue
				}
				if c.start > seg.start {
					next = append(next, sampleSpan{start: seg.start, end: c.start})
				}
				if c.end < seg.end {
					next = append(next, sampleSpan{start: c.end, end: seg.end})
				}
			}
			cur = next
		}
		out = append(out, cur...)
	}
	return out
}

func overlapsAny(s sampleSpan, list []sampleSpan) bool {
	for _, o := range list {
		if s.start < o.end && o.start < s.end {
			return true
		}
	}
	return false
}

func nearAny(s sampleSpan, list []sampleSpan, maxGap int) bool {
	for _, o := range list {
		if s.end+maxGap >= o.start && s.start <= o.end+maxGap {
			return true
		}
	}
	return false
}

func padSpansSafely(kept, rejected []sampleSpan, totalSamples, pad int) []sampleSpan {
	out := make([]sampleSpan, len(kept))
	for i, s := range kept {
		st := max(0, s.start-pad)
		en := min(totalSamples, s.end+pad)
		for _, r := range rejected {
			if r.end <= s.start && r.end > st {
				st = r.end
			}
			if r.start >= s.end && r.start < en {
				en = r.start
			}
		}
		out[i] = sampleSpan{start: st, end: en}
	}
	return unionSpans(out)
}

func spansDuration(spans []sampleSpan) time.Duration {
	var total int
	for _, s := range spans {
		if s.end > s.start {
			total += s.end - s.start
		}
	}
	return time.Duration(total) * time.Second / SampleRate
}

func extractSpansPCM(pcm []byte, spans []sampleSpan, fadeSamples, gapSilenceSamples int) []byte {
	totalSamples := 0
	for i, s := range spans {
		totalSamples += s.end - s.start
		if i > 0 {
			totalSamples += gapSilenceSamples
		}
	}
	out := make([]byte, 0, totalSamples*2)
	silence := make([]byte, gapSilenceSamples*2)
	for i, s := range spans {
		if i > 0 && len(silence) > 0 {
			out = append(out, silence...)
		}
		startByte := len(out)
		segLen := s.end - s.start
		out = append(out, pcm[s.start*2:s.end*2]...)
		f := min(fadeSamples, segLen/2)
		if f > 0 {
			fadePCM(out[startByte:], f, true)
			fadePCM(out[startByte+(segLen-f)*2:], f, false)
		}
	}
	return out
}

func fadePCM(b []byte, samples int, up bool) {
	for i := range samples {
		g := (float64(i) + 0.5) / float64(samples)
		if !up {
			g = 1.0 - g
		}
		v := int16(binary.LittleEndian.Uint16(b[i*2:]))
		binary.LittleEndian.PutUint16(b[i*2:], uint16(int16(float64(v)*g)))
	}
}
