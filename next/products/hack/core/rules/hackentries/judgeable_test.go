package hackentries

import "testing"

func TestJudgeable(t *testing.T) {
	if !Judgeable(true, false) || Judgeable(false, false) || Judgeable(true, true) {
		t.Fatal("judged: past the deadline and not excluded")
	}
}
