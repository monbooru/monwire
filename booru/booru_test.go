package booru

import "testing"

func TestRatingRankFollowsTheLevelsLowToHigh(t *testing.T) {
	for i, level := range RatingLevels {
		if got := RatingRank(level); got != i {
			t.Errorf("RatingRank(%q) = %d, want %d", level, got, i)
		}
	}
	if RatingRank("unknown") != -1 || RatingRank("") != -1 {
		t.Error("a word that is no level has a rank")
	}
	if RatingRank(RatingGeneral) >= RatingRank(RatingExplicit) {
		t.Error("explicit does not rank above general")
	}
}
