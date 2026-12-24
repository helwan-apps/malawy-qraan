package quran

import "testing"

func TestNormalizeHandlesSpellingVariants(t *testing.T) {
	if got := Normalize("ٱلرَّحْمَٰنِ"); got != "الرحمن" {
		t.Errorf("Normalize = %q", got)
	}
	if NormalizeLoose("الرحمان") != NormalizeLoose("ٱلرَّحْمَٰنِ") {
		t.Error("imla'i and uthmani spellings should match loosely")
	}
	if NormalizeLoose("إسماعيل") != NormalizeLoose("اسماعيل") {
		t.Error("hamza variants should match loosely")
	}
}

func TestDiffFindsTheOneDifferentWord(t *testing.T) {
	a := "وَلَا تَقْتُلُوٓا۟ أَوْلَـٰدَكُمْ خَشْيَةَ إِمْلَـٰقٍ"
	b := "وَلَا تَقْتُلُوٓا۟ أَوْلَـٰدَكُم مِّنْ إِمْلَـٰقٍ"
	score, ad, bd, blocks := diffWords(a, b)
	if score < 70 || score > 90 {
		t.Errorf("score = %d", score)
	}
	if len(blocks) != 1 || blocks[0] != (Block{3, 4, 3, 4}) {
		t.Errorf("blocks = %v", blocks)
	}
	if !ad[3].Diff || !bd[3].Diff || ad[0].Diff {
		t.Error("the differing words should be flagged")
	}
}

func TestSpansCoverTheMatchAndItsMarks(t *testing.T) {
	spans := spansFor("ٱلرَّحْمَٰنِ ٱلرَّحِيمِ", []string{"الرحمن"}, false, false)
	if len(spans) != 1 || spans[0][0] != 0 {
		t.Errorf("spans = %v", spans)
	}
}
