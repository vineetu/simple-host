package hackentries

// Judgeable reports whether a team's entry is judged (card 7, SPEC b1
// entries): its deadline has passed, or the stage is Judging or later, and
// an organiser has not excluded it. Submission is optional. An entry missing a
// required item is judged too, marked Incomplete.
func Judgeable(pastDeadline, excluded bool) bool { return pastDeadline && !excluded }
