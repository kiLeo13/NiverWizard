package postalcode

const length = 8

type PostalCode string

func (p PostalCode) IsValid() bool {
	return len(p) == length && isDigits(string(p))
}

func isDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
