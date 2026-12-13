package money

import "testing"

func TestParse(t *testing.T) {
	tests := []struct {
		in   string
		want int64
	}{
		{"5억 3,000만", 530_000_000},
		{"5억3천만", 530_000_000},
		{"2억5천", 250_000_000},
		{"5억 3,000", 530_000_000},
		{"1.5억", 150_000_000},
		{"250만원", 2_500_000},
		{"250만", 2_500_000},
		{"82,500", 82_500},
		{"3천5백만", 35_000_000},
		{"5천만", 50_000_000},
		{"1조 2,000억", 1_200_000_000_000},
		{"억", 100_000_000},
		{"0", 0},
		{"1억 1,234원", 100_001_234},
	}
	for _, tt := range tests {
		got, err := Parse(tt.in)
		if err != nil {
			t.Errorf("Parse(%q) error: %v", tt.in, err)
			continue
		}
		if got != tt.want {
			t.Errorf("Parse(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

func TestParseErrors(t *testing.T) {
	for _, in := range []string{"", "-5억", "abc", "1.5", "5만 3억", "1..5억", "99999999999조", "5억 12345"} {
		if v, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) = %d, want error", in, v)
		}
	}
}

func TestFormat(t *testing.T) {
	tests := []struct {
		in   int64
		want string
	}{
		{530_000_000, "5억 3,000만"},
		{0, "0"},
		{2_500_000, "250만"},
		{82_500, "8만 2,500"},
		{1_200_000_000_000, "1조 2,000억"},
		{100_000_037, "1억 37원"}, // found by FuzzRoundTrip
		{530_001_234, "5억 3,000만 1,234원"},
	}
	for _, tt := range tests {
		if got := Format(tt.in); got != tt.want {
			t.Errorf("Format(%d) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

// FuzzParse: Parse must never panic or return a negative amount,
// and anything it accepts must survive Format → Parse.
func FuzzParse(f *testing.F) {
	for _, s := range []string{"5억 3,000만", "2억5천", "1.5억", "250만원", "82,500", "3천5백만"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		v, err := Parse(s)
		if err != nil {
			return
		}
		if v < 0 {
			t.Fatalf("Parse(%q) = %d, negative", s, v)
		}
		back, err := Parse(Format(v))
		if err != nil || back != v {
			t.Fatalf("round trip %q → %d → %q → %d (%v)", s, v, Format(v), back, err)
		}
	})
}

// FuzzRoundTrip: for every n >= 0, Parse(Format(n)) == n.
func FuzzRoundTrip(f *testing.F) {
	for _, n := range []int64{0, 530_000_000, 2_500_000, 82_500, 100_000_000} {
		f.Add(n)
	}
	f.Fuzz(func(t *testing.T, n int64) {
		if n < 0 {
			return
		}
		s := Format(n)
		got, err := Parse(s)
		if err != nil || got != n {
			t.Fatalf("Parse(Format(%d)) = Parse(%q) = %d, %v", n, s, got, err)
		}
	})
}
