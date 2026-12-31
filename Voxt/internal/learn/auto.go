package learn

import (
	"context"
	"crypto/sha256"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/sgl-project/sglang-omni/Voxt/internal/core"
	"github.com/sgl-project/sglang-omni/Voxt/internal/dict"
	"github.com/sgl-project/sglang-omni/Voxt/internal/lang"
	"github.com/sgl-project/sglang-omni/Voxt/internal/store"
)

func mandarinPinyin(s string) string { return lang.MandarinPinyin(s) }

var (
	spelling = regexp.MustCompile(`^[A-Za-z]{2,}( [A-Za-z]{2,})?$`)
	product  = regexp.MustCompile(`^[A-Za-z]+[A-Z][A-Za-z]*$`)
)

func confident(s Suggestion) bool {
	heard := s.Heard[0]
	// A phrase may be ordinary prose, and an internal capital can signal
	// an existing name. Keep both eligible for manual suggestions.
	if !spelling.MatchString(heard) || strings.Contains(heard, " ") || product.MatchString(heard) {
		return false
	}
	if !product.MatchString(s.Term) || strings.ToUpper(s.Term) == s.Term {
		return false
	}
	a, b := fold(heard), fold(s.Term)
	if len(a) < 4 || len(b) < 4 || len(b) > 24 || a[0] != b[0] || a != b && (strings.HasPrefix(b, a) || strings.HasPrefix(a, b)) {
		return false
	}
	return levenshtein([]rune(a), []rune(b)) <= min(2, len(a)/4)
}

// Only create a new mapping. A previously learned alias that disappeared
// was edited or removed by the user and must stay manual in this profile.
func (b *Book) autoAdd(ctx context.Context, s Suggestion, profile, note string) (bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.terms.Lock()
	defer b.terms.Unlock()
	profiles, err := b.terms.Profiles(ctx)
	if err != nil || !slices.ContainsFunc(profiles, func(p store.DictionaryProfile) bool { return p.Active && p.ID == profile }) {
		return false, err
	}
	doc, err := b.load(ctx)
	if err != nil {
		return false, err
	}
	if _, ok := doc.Dismissed[s.Key()]; ok {
		return false, nil
	}
	heard := fold(s.Heard[0])
	conflicts := func(word string) bool {
		key := fold(strings.Join(strings.Fields(word), " "))
		return key == heard || key == s.Key()
	}
	for _, p := range doc.Items {
		if conflicts(p.Term) || slices.ContainsFunc(p.Heard, conflicts) {
			return false, nil
		}
	}
	terms, err := b.terms.List(ctx, "")
	if err != nil {
		return false, err
	}
	for _, t := range terms {
		if conflicts(t.Term) || slices.ContainsFunc(t.Aliases, conflicts) {
			return false, nil
		}
	}
	key := fmt.Sprintf("dict:learned:%x", sha256.Sum256([]byte(profile+"\x00"+heard)))
	if _, ok, err := b.docs.Get(ctx, key); err != nil || ok {
		return false, err
	}
	now := b.now()
	t := store.Term{ID: core.NewID(now), ProfileID: profile, Term: s.Term, Aliases: s.Heard, Enabled: true, Note: note, CreatedAt: now, UpdatedAt: now}
	// Write the guard first so an interrupted save can only fall back to manual review.
	if err := b.docs.Put(ctx, key, []byte("true")); err != nil {
		return false, err
	}
	if err := b.terms.Put(ctx, t); err != nil {
		return false, err
	}
	return true, nil
}

// suggestionFromEditAll extends suggestionFromEdit for AutoLearnAll mode:
// it also captures isolated Chinese homophone edits regardless of surrounding
// context words and dotted filename fixes like "agents点md" -> "agents.md".
func suggestionFromEditAll(inserted, baseline, final string) (Suggestion, string) {
	if s, why := suggestionFromEdit(inserted, baseline, final); why == "" {
		return s, ""
	}
	if left, right, ok := strings.Cut(baseline, inserted); ok && inserted != "" && !strings.Contains(right, inserted) &&
		len(final) >= len(left)+len(right) && strings.HasPrefix(final, left) && strings.HasSuffix(final, right) {
		baseline, final = inserted, final[len(left):len(final)-len(right)]
	}
	w := changeWindow(baseline, final)
	if w.before == "" || w.after == "" || fold(w.before) == fold(w.after) {
		return Suggestion{}, skipNotTerm
	}
	// Strip shared Chinese prefix/suffix from the diff window.
	a, b := []rune(strings.TrimSpace(w.before)), []rune(strings.TrimSpace(w.after))
	for len(a) > 0 && len(b) > 0 && a[0] == b[0] && isIdeograph(a[0]) {
		a, b = a[1:], b[1:]
	}
	for len(a) > 0 && len(b) > 0 && a[len(a)-1] == b[len(b)-1] && isIdeograph(a[len(a)-1]) {
		a, b = a[:len(a)-1], b[:len(b)-1]
	}
	heard, term := strings.TrimSpace(string(a)), strings.TrimSpace(string(b))
	if heard == "" || term == "" || fold(heard) == fold(term) {
		return Suggestion{}, skipNotTerm
	}
	// Case 1: Pure Chinese homophone replacement (2..6 Han chars with matching Mandarin pinyin).
	if allHan(heard) && allHan(term) && len([]rune(heard)) == len([]rune(term)) && len([]rune(term)) >= 2 && len([]rune(term)) <= maxChineseRunes {
		if sound := mandarinPinyin(term); sound != "" && sound == mandarinPinyin(heard) {
			return Suggestion{Term: term, Heard: []string{heard}, Source: FromEdit}, ""
		}
	}
	// Case 2: Valid Latin/dotted/technical identifier or Chinese-to-English transliteration.
	if termLike(heard) && termLike(term) && (relatedSpelling(heard, term) || (strings.Contains(term, ".") && strings.Contains(heard, "点"))) {
		beforeBare, termBare := withoutNumbers(heard), withoutNumbers(term)
		if fold(beforeBare) != fold(termBare) && strings.ContainsFunc(termBare, unicode.IsLetter) && dict.Check(store.Term{Term: term}) == nil {
			return Suggestion{Term: term, Heard: []string{heard}, Source: FromEdit}, ""
		}
	}
	return Suggestion{}, skipNotTerm
}

// autoLearnEligible accepts any validated correction that is not a generic
// everyday stopword so Chinese homophones, technical terms, and transliterations
// can be added to the dictionary automatically.
func autoLearnEligible(s Suggestion) bool {
	if s.Term == "" || len(s.Heard) == 0 || s.Heard[0] == "" {
		return false
	}
	lower := strings.ToLower(strings.TrimSpace(s.Term))
	if slices.Contains(genericEnglishTerms, lower) || slices.Contains(genericCJKTerms, s.Term) {
		return false
	}
	return dict.Check(store.Term{Term: s.Term}) == nil
}

// autoAddOrMerge creates a new dictionary term for s or appends s.Heard[0] as
// a new alias on an existing term with the same spelling, while honoring
// dismissed terms and delete-to-undo guards.
func (b *Book) autoAddOrMerge(ctx context.Context, s Suggestion, profile, note string) (bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.terms.Lock()
	defer b.terms.Unlock()
	profiles, err := b.terms.Profiles(ctx)
	if err != nil || !slices.ContainsFunc(profiles, func(p store.DictionaryProfile) bool { return p.Active && p.ID == profile }) {
		return false, err
	}
	doc, err := b.load(ctx)
	if err != nil {
		return false, err
	}
	if _, ok := doc.Dismissed[s.Key()]; ok {
		return false, nil
	}
	cleaned := dict.Clean(store.Term{Term: s.Term, Aliases: s.Heard})
	if cleaned.Term == "" || len(cleaned.Aliases) == 0 {
		return false, nil
	}
	heard := fold(cleaned.Aliases[0])
	key := fmt.Sprintf("dict:learned:%x", sha256.Sum256([]byte(profile+"\x00"+heard)))
	if _, ok, err := b.docs.Get(ctx, key); err != nil || ok {
		return false, err
	}
	terms, err := b.terms.List(ctx, "")
	if err != nil {
		return false, err
	}
	var existing *store.Term
	for i := range terms {
		t := &terms[i]
		if fold(t.Term) == fold(cleaned.Term) {
			existing = t
			continue
		}
		if fold(t.Term) == heard || slices.ContainsFunc(t.Aliases, func(a string) bool { return fold(a) == heard }) {
			return false, nil
		}
	}
	now := b.now()
	if existing != nil {
		if slices.ContainsFunc(existing.Aliases, func(a string) bool { return fold(a) == heard }) {
			return false, nil
		}
		merged := *existing
		merged.Aliases = dict.Clean(store.Term{Term: merged.Term, Aliases: append(slices.Clone(merged.Aliases), cleaned.Aliases...)}).Aliases
		merged.UpdatedAt = now
		if err := b.docs.Put(ctx, key, []byte("true")); err != nil {
			return false, err
		}
		if err := b.terms.Put(ctx, merged); err != nil {
			return false, err
		}
	} else {
		t := store.Term{ID: core.NewID(now), ProfileID: profile, Term: cleaned.Term, Aliases: cleaned.Aliases, Enabled: true, Note: note, CreatedAt: now, UpdatedAt: now}
		if err := b.docs.Put(ctx, key, []byte("true")); err != nil {
			return false, err
		}
		if err := b.terms.Put(ctx, t); err != nil {
			return false, err
		}
	}
	if _, removed := doc.remove(s.Key()); removed {
		_ = b.save(ctx, doc)
	}
	return true, nil
}
