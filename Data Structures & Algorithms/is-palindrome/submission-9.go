func isPalindrome(s string) bool {
    var formated_s string 

	for _, l := range s {
		if isAlphanum(rune(l)) {
			formated_s += strings.ToLower(string(l))
		}
	}

	l, r := 0, len(formated_s) - 1
	for l < r {
		if formated_s[l] != formated_s[r] {
			return false
		}
		
		l++
		r--
	}

    return true
}

func isAlphanum(l rune) bool {
	return unicode.IsLetter(l) || unicode.IsDigit(l)
}