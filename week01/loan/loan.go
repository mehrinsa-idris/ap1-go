package loan

// MaxDays is the longest loan period allowed.
const MaxDays = 30

// ValidatePeriod checks whether a loan period is valid.
func ValidatePeriod(days int) (bool, string) {
	if days < 0 {
		return false, "period cannot be negative"
	}

	if days == 0 {
		return false, "period must be at least 1 day"
	}

	if days > MaxDays {
		return false, "period is longer than 30 days"
	}

	return true, "ok"
}
