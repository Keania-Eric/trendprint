package money

import (
	"strconv"
	"strings"
)

// Naira formats a kobo amount as Nigerian naira, with grouping.
// Decimals are included when cents is true (₦1,250.00) and omitted when the
// amount is whole and cents is false (₦1,250), which is how the rail tags read.
func Naira(kobo int64, cents bool) string {
	sign := ""
	if kobo < 0 {
		sign = "-"
		kobo = -kobo
	}
	whole := kobo / 100
	frac := kobo % 100
	body := group(whole)
	if cents || frac != 0 {
		return sign + "₦" + body + "." + two(frac)
	}
	return sign + "₦" + body
}

func group(n int64) string {
	s := strconv.FormatInt(n, 10)
	if len(s) <= 3 {
		return s
	}
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	parts = append([]string{s}, parts...)
	return strings.Join(parts, ",")
}

func two(n int64) string {
	if n < 10 {
		return "0" + strconv.FormatInt(n, 10)
	}
	return strconv.FormatInt(n, 10)
}

// NairaToKobo converts a whole-naira price to kobo.
func NairaToKobo(naira int64) int64 {
	return naira * 100
}
