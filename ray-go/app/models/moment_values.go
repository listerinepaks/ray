package models

import (
	"database/sql/driver"
	"errors"
	"strconv"
	"strings"
	"time"
)

// CalendarDate preserves a Django DateField as a calendar value, not an instant
// that can change day under a timezone conversion. Storage models are not DTOs.
type CalendarDate string

func (d *CalendarDate) Scan(value any) error {
	*d = ""
	var text string
	switch value := value.(type) {
	case time.Time:
		if value.Hour() != 0 || value.Minute() != 0 || value.Second() != 0 || value.Nanosecond() != 0 {
			return errors.New("calendar_date_storage_invalid")
		}
		text = value.Format("2006-01-02")
	case string:
		text = value
	case []byte:
		text = string(value)
	default:
		return errors.New("calendar_date_storage_invalid")
	}
	if _, err := time.Parse("2006-01-02", text); err != nil {
		return errors.New("calendar_date_storage_invalid")
	}
	*d = CalendarDate(text)
	return nil
}
func (d CalendarDate) Value() (driver.Value, error) { return string(d), nil }
func (CalendarDate) GormDataType() string           { return "date" }

// Decimal6 represents the declared six-place coordinate scale without keeping
// a binary float in the storage model. Nullable columns use *Decimal6. This is
// not a latitude/longitude range validator or an arbitrary-precision framework.
type Decimal6 string

func (d *Decimal6) Scan(value any) error {
	*d = ""
	var text string
	switch value := value.(type) {
	case string:
		text = value
	case []byte:
		text = string(value)
	case int64:
		text = strconv.FormatInt(value, 10)
	case float64:
		text = strconv.FormatFloat(value, 'f', -1, 64)
	default:
		return errors.New("decimal6_storage_invalid")
	}
	sign := ""
	if strings.HasPrefix(text, "-") {
		sign = "-"
		text = text[1:]
	}
	parts := strings.Split(text, ".")
	if len(parts) > 2 || len(parts[0]) == 0 {
		return errors.New("decimal6_storage_invalid")
	}
	for _, part := range parts {
		for _, r := range part {
			if r < '0' || r > '9' {
				return errors.New("decimal6_storage_invalid")
			}
		}
	}
	fraction := ""
	if len(parts) == 2 {
		fraction = parts[1]
	}
	// Never silently round away legacy precision outside the declared scale.
	if len(fraction) > 6 {
		return errors.New("decimal6_storage_invalid")
	}
	integer := strings.TrimLeft(parts[0], "0")
	if integer == "" {
		integer = "0"
	}
	fraction += strings.Repeat("0", 6-len(fraction))
	if integer == "0" && fraction == "000000" {
		sign = ""
	}
	*d = Decimal6(sign + integer + "." + fraction)
	return nil
}
func (d Decimal6) Value() (driver.Value, error) { return string(d), nil }
func (Decimal6) GormDataType() string           { return "decimal" }
