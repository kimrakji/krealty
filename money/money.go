// Package money parses and formats Korean won amounts as written in
// real-estate listings, such as "5억 3,000만", "2억5천" or "250만원".
package money

import (
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"unicode"
)

var (
	// ErrEmpty is returned for an empty input.
	ErrEmpty = errors.New("money: empty amount")
	// ErrNegative is returned for a negative amount.
	ErrNegative = errors.New("money: negative amount")
	// ErrTooLarge is returned when the amount does not fit in int64.
	ErrTooLarge = errors.New("money: amount too large")
	// ErrFraction is returned when the amount is not a whole number of won.
	ErrFraction = errors.New("money: amount is not a whole number of won")
)

const (
	man = 10_000
	eok = 100_000_000
	jo  = 1_000_000_000_000
)

var bigUnits = map[rune]int64{'조': jo, '억': eok, '만': man}
var smallUnits = map[rune]int64{'천': 1000, '백': 100, '십': 10}

// Parse turns a Korean amount into won.
//
// Supported forms: "5억 3,000만", "5억3천만", "1.5억", "250만원", "82,500",
// "3천5백만". As in real-estate listings, a trailing number after 억 without
// a unit is read in 만: "2억5천" and "5억 3,000" both mean 5억 3천만 / 2억 5천만.
// End the input with "원" to read the tail literally: "1억 1,234원".
func Parse(s string) (int64, error) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, ",", "")
	hadWon := false
	if strings.HasSuffix(s, "원") {
		s = strings.TrimSpace(strings.TrimSuffix(s, "원"))
		hadWon = true
	}
	if s == "" {
		return 0, ErrEmpty
	}
	if strings.HasPrefix(s, "-") {
		return 0, ErrNegative
	}

	total := new(big.Rat)
	group := new(big.Rat)
	groupHasTok := false
	var pending *big.Rat
	var lastBig int64       // last 조/억/만 seen, 0 if none
	lastSmall := int64(man) // last 천/백/십 in current group
	sawNumber := false

	rs := []rune(s)
	for i := 0; i < len(rs); {
		r := rs[i]
		switch {
		case unicode.IsSpace(r):
			i++
		case (r >= '0' && r <= '9') || r == '.':
			if pending != nil {
				return 0, fmt.Errorf("money: unexpected number in %q", s)
			}
			j := i
			for j < len(rs) && ((rs[j] >= '0' && rs[j] <= '9') || rs[j] == '.') {
				j++
			}
			lit := string(rs[i:j])
			if strings.Count(lit, ".") > 1 || lit == "." || strings.HasPrefix(lit, ".") || strings.HasSuffix(lit, ".") {
				return 0, fmt.Errorf("money: bad number %q", lit)
			}
			v, ok := new(big.Rat).SetString(lit)
			if !ok {
				return 0, fmt.Errorf("money: bad number %q", lit)
			}
			pending = v
			groupHasTok = true
			sawNumber = true
			i = j
		case smallUnits[r] != 0:
			u := smallUnits[r]
			if u >= lastSmall {
				return 0, fmt.Errorf("money: unit %q out of order in %q", string(r), s)
			}
			coef := pending
			if coef == nil {
				coef = big.NewRat(1, 1)
			}
			group.Add(group, new(big.Rat).Mul(coef, big.NewRat(u, 1)))
			pending = nil
			lastSmall = u
			groupHasTok = true
			i++
		case bigUnits[r] != 0:
			u := bigUnits[r]
			if lastBig != 0 && u >= lastBig {
				return 0, fmt.Errorf("money: unit %q out of order in %q", string(r), s)
			}
			if pending != nil {
				group.Add(group, pending)
				pending = nil
			}
			if !groupHasTok {
				group.SetInt64(1)
			}
			total.Add(total, new(big.Rat).Mul(group, big.NewRat(u, 1)))
			group = new(big.Rat)
			groupHasTok = false
			lastSmall = man
			lastBig = u
			i++
		default:
			return 0, fmt.Errorf("money: unexpected character %q in %q", string(r), s)
		}
	}
	if pending != nil {
		group.Add(group, pending)
	}
	if groupHasTok {
		mult := int64(1)
		if !hadWon {
			switch lastBig {
			case eok:
				mult = man // "2억5천" = 2억 5천만
			case jo:
				mult = eok // "1조5천" = 1조 5천억
			}
		}
		if mult != 1 && group.Cmp(big.NewRat(man, 1)) >= 0 {
			return 0, fmt.Errorf("money: ambiguous tail in %q (add a unit)", s)
		}
		total.Add(total, new(big.Rat).Mul(group, big.NewRat(mult, 1)))
	}
	if !sawNumber && lastBig == 0 {
		return 0, fmt.Errorf("money: no number in %q", s)
	}
	if !total.IsInt() {
		return 0, ErrFraction
	}
	n := total.Num()
	if !n.IsInt64() {
		return 0, ErrTooLarge
	}
	return n.Int64(), nil
}

// Format writes won in the listing style: 530000000 → "5억 3,000만".
func Format(n int64) string {
	if n == 0 {
		return "0"
	}
	if n < 0 {
		return "-" + new(big.Int).Neg(big.NewInt(n)).String() // rare; Parse rejects negatives
	}
	parts := []string{}
	if v := n / jo; v > 0 {
		parts = append(parts, comma(v)+"조")
	}
	if v := n / eok % man; v > 0 {
		parts = append(parts, comma(v)+"억")
	}
	if v := n / man % man; v > 0 {
		parts = append(parts, comma(v)+"만")
	}
	if v := n % man; v > 0 {
		tail := comma(v)
		if n >= eok {
			// Without "원", "1억 37" would read as 1억 37만 (listing style).
			// The fuzzer found this: Parse(Format(100000037)) != 100000037.
			tail += "원"
		}
		parts = append(parts, tail)
	}
	return strings.Join(parts, " ")
}

func comma(v int64) string {
	s := strconv.FormatInt(v, 10)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	return b.String()
}
