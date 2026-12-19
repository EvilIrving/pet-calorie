package nutrition

import (
	"fmt"
	"strings"
	"time"
)

const isoDateLayout = "2006-01-02"

// TodayISO returns the local calendar date as YYYY-MM-DD.
func TodayISO() string {
	return time.Now().Format(isoDateLayout)
}

// NormalizeISODate extracts YYYY-MM-DD from either YYYY-MM-DD or an RFC3339 timestamp.
func NormalizeISODate(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) >= 10 {
		if _, err := time.Parse(isoDateLayout, s[:10]); err == nil {
			return s[:10]
		}
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.Local().Format(isoDateLayout)
	}
	return s
}

// ParseISODate parses YYYY-MM-DD as a UTC midnight time.
func ParseISODate(iso string) (time.Time, error) {
	return time.Parse(isoDateLayout, NormalizeISODate(iso))
}

// AddDays adds delta days to a YYYY-MM-DD date string.
func AddDays(isoDate string, days int) string {
	t, err := ParseISODate(isoDate)
	if err != nil {
		return isoDate
	}
	return t.AddDate(0, 0, days).Format(isoDateLayout)
}

// DiffDays returns whole calendar days from fromISO to toISO.
func DiffDays(fromISO, toISO string) int {
	from, err1 := ParseISODate(fromISO)
	to, err2 := ParseISODate(toISO)
	if err1 != nil || err2 != nil {
		return 0
	}
	return int(to.Sub(from).Hours() / 24)
}

// FormatShortDate formats YYYY-MM-DD as M/D.
func FormatShortDate(isoDate string) string {
	t, err := ParseISODate(isoDate)
	if err != nil {
		return isoDate
	}
	return fmt.Sprintf("%d/%d", int(t.Month()), t.Day())
}

// GetLocalWeekKey returns the Monday YYYY-MM-DD for the ISO week containing isoDate.
func GetLocalWeekKey(isoDate string) string {
	t, err := ParseISODate(isoDate)
	if err != nil {
		return isoDate
	}
	dow := int(t.Weekday()) // Sunday=0 .. Saturday=6
	offset := 1 - dow
	if dow == 0 {
		offset = -6
	}
	return t.AddDate(0, 0, offset).Format(isoDateLayout)
}

// CalendarCell is one day in a 6×7 Monday-first month grid.
type CalendarCell struct {
	ISO     string
	Day     int
	InMonth bool
}

// BuildMonthMatrix generates a 6×7 Monday-start calendar matrix for year/month (1–12).
func BuildMonthMatrix(year, month int) [][]CalendarCell {
	first := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	dow := int(first.Weekday())
	leading := dow - 1
	if dow == 0 {
		leading = 6
	}
	cursor := first.AddDate(0, 0, -leading)
	weeks := make([][]CalendarCell, 6)
	for w := 0; w < 6; w++ {
		row := make([]CalendarCell, 7)
		for d := 0; d < 7; d++ {
			row[d] = CalendarCell{
				ISO:     cursor.Format(isoDateLayout),
				Day:     cursor.Day(),
				InMonth: int(cursor.Month()) == month,
			}
			cursor = cursor.AddDate(0, 0, 1)
		}
		weeks[w] = row
	}
	return weeks
}

// ShiftMonth shifts (year, month) by delta months and returns normalized (year, month 1–12).
func ShiftMonth(year, month, delta int) (int, int) {
	base := time.Date(year, time.Month(month)+time.Month(delta), 1, 0, 0, 0, 0, time.UTC)
	return base.Year(), int(base.Month())
}
