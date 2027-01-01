package session

import (
	"errors"
	"time"

	"github.com/sgl-project/sglang-omni/Voxt/internal/asr"
)

// verifyVoiceprint gates recognition/delivery when owner voiceprint matching is enabled.
// When the verifier implements VoiceprintFilter and detects mixed non-owner segments,
// it returns the filtered owner-only PCM so only the owner's speech is transcribed.
func (r *run) verifyVoiceprint(stream asr.Stream) ([]byte, bool) {
	cfg := r.m.cfg
	if !r.settings.Audio.Voiceprint.Enabled || cfg.Voiceprint == nil {
		return nil, true
	}
	pcm, readErr := r.pcm.bytes()
	if readErr != nil || len(pcm) == 0 {
		return nil, true
	}

	if filter, ok := cfg.Voiceprint.(VoiceprintFilter); ok {
		out, vErr := filter.FilterOwner(r.ctx, pcm)
		if vErr != nil {
			r.logf("warning", "voiceprint verification failed: %v", vErr)
			if stream != nil {
				_ = r.stopStreamReader(stream)
			}
			r.m.end(r, Cancelled, func(s *Snapshot) {
				s.Problem = &Problem{Code: ProblemVoiceprintRejected, Err: vErr}
			}, nil)
			return nil, false
		}
		if !out.Matched {
			r.logf("info", "voiceprint rejected (score=%.3f, best=%.3f): discarding non-owner speech", out.Score, out.BestScore)
			if stream != nil {
				_ = r.stopStreamReader(stream)
			}
			r.m.end(r, Cancelled, func(s *Snapshot) {
				s.Problem = &Problem{Code: ProblemVoiceprintRejected, Err: errors.New("speaker did not match enrolled voiceprint")}
			}, nil)
			return nil, false
		}
		if out.Filtered && len(out.PCM) > 0 {
			r.logf(
				"info",
				"voiceprint filtered: kept %d/%d segments (kept %v, dropped %v non-owner speech, score=%.3f, best=%.3f, min=%.3f)",
				out.KeptSegments,
				out.KeptSegments+out.DroppedSegments,
				out.KeptDuration.Round(time.Millisecond),
				out.DroppedDuration.Round(time.Millisecond),
				out.Score,
				out.BestScore,
				out.MinScore,
			)
			return out.PCM, true
		}
		r.logf("info", "voiceprint matched (score=%.3f, %d segments)", out.Score, out.KeptSegments)
		return nil, true
	}

	matched, score, vErr := cfg.Voiceprint.Verify(r.ctx, pcm)
	if vErr != nil {
		r.logf("warning", "voiceprint verification failed: %v", vErr)
		if stream != nil {
			_ = r.stopStreamReader(stream)
		}
		r.m.end(r, Cancelled, func(s *Snapshot) {
			s.Problem = &Problem{Code: ProblemVoiceprintRejected, Err: vErr}
		}, nil)
		return nil, false
	}
	if !matched {
		r.logf("info", "voiceprint rejected (score=%.3f): discarding non-owner speech", score)
		if stream != nil {
			_ = r.stopStreamReader(stream)
		}
		r.m.end(r, Cancelled, func(s *Snapshot) {
			s.Problem = &Problem{Code: ProblemVoiceprintRejected, Err: errors.New("speaker did not match enrolled voiceprint")}
		}, nil)
		return nil, false
	}
	r.logf("info", "voiceprint matched (score=%.3f)", score)
	return nil, true
}
