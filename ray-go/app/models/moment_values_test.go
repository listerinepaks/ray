package models_test

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"ray/ray-go/app/models"
)

func TestMomentScalarStorage(t *testing.T) {
	for _, input := range []any{"2026-12-20", []byte("2026-12-20"), time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)} {
		var value models.CalendarDate
		if err := value.Scan(input); err != nil || value != "2026-12-20" {
			t.Fatalf("calendar date mapping: %v", err)
		}
		encoded, err := json.Marshal(value)
		if err != nil || string(encoded) != `"2026-12-20"` {
			t.Fatal("date became a timestamp")
		}
		stored, err := value.Value()
		if err != nil || stored != "2026-12-20" {
			t.Fatal("date SQL value changed")
		}
	}
	for _, input := range []any{nil, "2026-02-29", "2026-12-20T00:00:00Z", time.Date(2026, 12, 20, 1, 0, 0, 0, time.UTC)} {
		value := models.CalendarDate("2000-01-01")
		if err := value.Scan(input); err == nil || value != "" {
			t.Fatal("invalid calendar storage silently coerced")
		}
	}
	for _, test := range []struct {
		input    any
		expected string
	}{
		{41.123456, "41.123456"}, {-87.123456, "-87.123456"}, {int64(0), "0.000000"},
		{"0.000001", "0.000001"}, {[]byte("-00087.1200"), "-87.120000"}, {"-0", "0.000000"},
	} {
		var value models.Decimal6
		if err := value.Scan(test.input); err != nil || string(value) != test.expected {
			t.Fatalf("fixed decimal mapping: %v", err)
		}
		stored, err := value.Value()
		if err != nil || stored != test.expected {
			t.Fatal("fixed decimal SQL value changed")
		}
	}
	for _, input := range []any{nil, math.Inf(1), math.NaN(), "41.1234567", "bad", "1e2", true} {
		value := models.Decimal6("1.000000")
		if err := value.Scan(input); err == nil || value != "" {
			t.Fatal("invalid decimal storage rounded or silently coerced")
		}
	}
}
