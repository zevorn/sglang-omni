package learn

import (
	"context"
	"slices"
	"testing"

	"github.com/sgl-project/sglang-omni/Voxt/internal/store"
)

func TestAutoLearnAllSavesChineseAndEnglishCorrections(t *testing.T) {
	cases := []struct {
		name, before, after, term, heard string
	}{
		{"chinese homophone", "打开升温功能", "打开声纹功能", "声纹", "升温"},
		{"chinese to english", "打开豆包看看", "打开DouBao看看", "DouBao", "豆包"},
		{"english spelling", "use cloud code", "use Claude code", "Claude", "cloud"},
		{"dotted filename", "编辑agents点md文件", "编辑agents.md文件", "agents.md", "agents点md"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			ins := insertion()
			ins.Text = tc.before
			ins.ProfileID = "default"
			ins.AutoLearnAll = true
			ins.LearnedNote = "Auto"
			var learnedTerm, learnedHeard string
			lt := newLearnTest(t, saw(inField(tc.before)), saw(inField(tc.after)))
			lt.OnLearned = func(term, heard string) {
				learnedTerm, learnedHeard = term, heard
			}
			lt.Learn(ctx, ins)
			terms, err := lt.st.Dictionary().List(ctx, "")
			if err != nil || len(terms) != 1 {
				t.Fatalf("terms = %+v, err = %v, logs = %v", terms, err, *lt.logs)
			}
			if terms[0].Term != tc.term || !slices.Contains(terms[0].Aliases, tc.heard) {
				t.Fatalf("got term=%q aliases=%v, want term=%q heard=%q", terms[0].Term, terms[0].Aliases, tc.term, tc.heard)
			}
			if learnedTerm != tc.term || learnedHeard != tc.heard {
				t.Fatalf("OnLearned = (%q, %q), want (%q, %q)", learnedTerm, learnedHeard, tc.term, tc.heard)
			}
		})
	}
}

func TestAutoLearnAllMergesAliasIntoExistingTermAndHonorsUndo(t *testing.T) {
	ctx := context.Background()
	ins := insertion()
	ins.Text = "打开Vox看看"
	ins.ProfileID = "default"
	ins.AutoLearnAll = true
	ins.LearnedNote = "Auto"
	base, edit := saw(inField(ins.Text)), saw(inField("打开Voxt看看"))
	lt := newLearnTest(t, base, edit)
	repo := lt.st.Dictionary()
	if err := repo.Put(ctx, store.Term{ID: "existing", ProfileID: "default", Term: "Voxt", Aliases: []string{"VoxtNew"}, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	lt.Learn(ctx, ins)
	terms, err := repo.List(ctx, "")
	if err != nil || len(terms) != 1 {
		t.Fatalf("terms = %+v, err = %v", terms, err)
	}
	if !slices.Contains(terms[0].Aliases, "Vox") || !slices.Contains(terms[0].Aliases, "VoxtNew") {
		t.Fatalf("aliases = %v, want Vox merged alongside VoxtNew", terms[0].Aliases)
	}
	// Deleting the learned alias prevents automatic re-adding of the same heard form.
	terms[0].Aliases = []string{"VoxtNew"}
	if err := repo.Put(ctx, terms[0]); err != nil {
		t.Fatal(err)
	}
	lt.Read = &fakeField{script: []fieldRead{base, edit}}
	lt.Learn(ctx, ins)
	terms, err = repo.List(ctx, "")
	if err != nil || slices.Contains(terms[0].Aliases, "Vox") {
		t.Fatalf("undo guard failed: aliases = %v", terms[0].Aliases)
	}
}
