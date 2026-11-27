package hackevents

// LeaveCaseFor names which of the three ways of leaving applies (HK3 card 3:
// participant, judge, co-organiser), or last_organiser, who cannot leave. An
// applicant still waiting leaves as a participant.
func LeaveCaseFor(role string, otherOrganisers int) string {
	switch role {
	case "participant":
		return "participant"
	case "judge":
		return "judge"
	case "organiser":
		if otherOrganisers == 0 {
			return "last_organiser"
		}
		return "co_organiser"
	}
	return ""
}
