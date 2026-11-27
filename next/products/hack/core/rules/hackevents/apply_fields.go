package hackevents

// ApplicationsClosedReason reports why applications are closed, or nil when open.
func ApplicationsClosedReason(open, listed bool, stage string) any {
	if !open {
		return "applications_off"
	}
	if !listed {
		return "not_listed"
	}
	if stage == "open" || stage == "building" {
		return nil
	}
	return "signup_over"
}

func Enum(s string, allowed []string) bool {
	if s == "" {
		return true
	}
	for _, v := range allowed {
		if s == v {
			return true
		}
	}
	return false
}
