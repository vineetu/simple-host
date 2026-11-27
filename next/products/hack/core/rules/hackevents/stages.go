package hackevents

// Stages is the six stages in order (HK3: no "Entries closed" stage; the
// deadline is the one lock fact). archived is Ended, and is final.
var Stages = []string{"draft", "open", "building", "judging", "results", "archived"}

// StageIndex is the stage's place in Stages, -1 for none.
func StageIndex(stage string) int {
	for i, s := range Stages {
		if s == stage {
			return i
		}
	}
	return -1
}

// SubmissionsClosedStage: a stage in which every team is closed, whatever its
// deadline (starting Judging closes every team, extra time included).
func SubmissionsClosedStage(stage string) bool {
	return stage == "judging" || stage == "results" || stage == "archived"
}
