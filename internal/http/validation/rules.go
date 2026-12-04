package validation

func RuleLengthString(str string, start, end int) bool {
	if len(str) > start && len(str) < end {
		return true
	}
	return false
}
