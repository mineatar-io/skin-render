package skin

import "strings"

// IsSlimFromUUID returns whether the player with the UUID wears the default skin of the slim player model, Alex,
// rather than Steve. The UUID may contain hyphens and upper-case letters, and an invalid UUID returns false.
// Credit: https://github.com/LapisBlue/Lapitar/blob/55ede80ce4ebb5ecc2b968164afb40f61b4cc509/mc/uuid.go#L34
func IsSlimFromUUID(uuid string) bool {
	uuid = strings.ToLower(strings.ReplaceAll(uuid, "-", ""))

	if len(uuid) != 32 {
		return false
	}

	// The player wears Alex when the hash of their UUID is odd, which is when an odd number of the last digits of its
	// four 32-bit words are odd
	odd := false

	for _, index := range [4]int{7, 15, 23, 31} {
		value, ok := isOddDigit(uuid[index])

		if !ok {
			return false
		}

		odd = odd != value
	}

	return odd
}

// isOddDigit returns whether the lower-case hexadecimal digit has an odd value, and false for its second value if the
// character is not a lower-case hexadecimal digit.
func isOddDigit(c byte) (bool, bool) {
	switch {
	case c >= '0' && c <= '9':
		return (c-'0')&1 == 1, true
	case c >= 'a' && c <= 'f':
		return (c-'a'+10)&1 == 1, true
	default:
		return false, false
	}
}
