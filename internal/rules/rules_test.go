package rules

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/HGV/alpinebits"
	"github.com/HGV/x/timex"
)

type span struct{ start, end, key string }

func (s span) DateRange() timex.DateRange {
	start, _ := timex.ParseDate(s.start)
	end, _ := timex.ParseDate(s.end)
	return timex.DateRange{Start: start, End: end}
}

func TestOverlaps(t *testing.T) {
	tests := []struct {
		name  string
		items []span
		want  []string
	}{
		{"shared last day", []span{{"2026-01-05", "2026-01-10", "a"}, {"2026-01-01", "2026-01-05", "a"}}, []string{"X[0]: overlaps X[1]"}},
		{"adjacent", []span{{"2026-01-01", "2026-01-05", "a"}, {"2026-01-06", "2026-01-10", "a"}}, nil},
		{"single days", []span{{"2026-01-01", "2026-01-01", "a"}, {"2026-01-02", "2026-01-02", "a"}}, nil},
		{"same single day", []span{{"2026-01-01", "2026-01-01", "a"}, {"2026-01-01", "2026-01-01", "a"}}, []string{"X[1]: overlaps X[0]"}},
		{"one long range", []span{{"2026-01-01", "2026-01-31", "a"}, {"2026-01-02", "2026-01-03", "a"}, {"2026-01-10", "2026-01-12", "a"}},
			[]string{"X[1]: overlaps X[0]", "X[2]: overlaps X[0]"}},
		{"different keys", []span{{"2026-01-01", "2026-01-05", "a"}, {"2026-01-01", "2026-01-05", "b"}}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New(nil)
			idx := make([]int, len(tt.items))
			for i := range idx {
				idx[i] = i
			}
			Overlaps(c, "", "X", tt.items, idx, func(s span) string { return s.key })
			var got []string
			for _, e := range c.Errors() {
				got = append(got, e.Message)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNeedReportsOnce(t *testing.T) {
	c := New([]alpinebits.Capability{"b"})
	c.Need(alpinebits.At("X", 0), "a", "a")
	c.Need(alpinebits.At("X", 1), "a", "a")
	c.Need(alpinebits.At("X", 2), "b", "b")
	if got := c.Errors(); len(got) != 1 || got[0].Message != "X[0]: a not supported" {
		t.Errorf("got %v", got)
	}
}

func TestCurrency(t *testing.T) {
	tests := []struct {
		code   string
		amount alpinebits.Decimal
		want   []string
	}{
		{"EUR", 76.8, nil},
		{"EUR", 76.805, []string{"X: A has more than 2 decimal digits for EUR"}},
		{"JPY", 100, nil},
		{"JPY", 100.5, []string{"X: A has more than 0 decimal digits for JPY"}},
		{"BHD", 1.125, nil},
		{"eur", 1, []string{"X: CurrencyCode eur is not an ISO 4217 code"}},
		{"EUX", 1.12345, []string{"X: CurrencyCode EUX is not an ISO 4217 code"}},
	}
	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			c := New(nil)
			c.Currency("X", tt.code)
			c.Amount("X", "A", tt.amount, tt.code)
			var got []string
			for _, e := range c.Errors() {
				got = append(got, e.Message)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		code   string
		amount alpinebits.Decimal
		want   alpinebits.Decimal
		warn   string
	}{
		{"EUR", 76.8, 76.8, ""},
		{"EUR", 76.805, 76.8, "X: A 76.805 has more than 2 decimal digits for EUR, truncated to 76.8"},
		{"EUR", 103.971, 103.97, "X: A 103.971 has more than 2 decimal digits for EUR, truncated to 103.97"},
		{"EUR", 32.857, 32.85, "X: A 32.857 has more than 2 decimal digits for EUR, truncated to 32.85"},
		{"EUR", 0.009, 0, "X: A 0.009 has more than 2 decimal digits for EUR, truncated to 0"},
		{"JPY", 100.5, 100, "X: A 100.5 has more than 0 decimal digits for JPY, truncated to 100"},
		{"BHD", 1.1259, 1.125, "X: A 1.1259 has more than 3 decimal digits for BHD, truncated to 1.125"},
		{"EUX", 1.12345, 1.12345, ""},
		{"", 1.12345, 1.12345, ""},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.code, tt.amount), func(t *testing.T) {
			c := New(nil)
			amount := tt.amount
			c.Truncate("X", "A", &amount, tt.code)
			if amount != tt.want {
				t.Errorf("amount %v, want %v", amount, tt.want)
			}
			var got string
			if ws := c.Warnings(); len(ws) == 1 {
				got = ws[0].Message
				if ws[0].Type != alpinebits.ErrTypeAdvisory {
					t.Errorf("warning Type %d, want %d", ws[0].Type, alpinebits.ErrTypeAdvisory)
				}
			} else if len(ws) > 1 {
				t.Fatalf("got %d warnings", len(ws))
			}
			if got != tt.warn {
				t.Errorf("warning %q, want %q", got, tt.warn)
			}
			if c.Errors() != nil {
				t.Errorf("errors %v", c.Errors())
			}
		})
	}
}
