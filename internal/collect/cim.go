package collect

import (
	"fmt"
	"strconv"
	"time"
)

// ParseCIMDate lit une date CIM (AAAAMMJJHHMMSS.mmmmmm±UUU, décalage en minutes).
func ParseCIMDate(s string) (time.Time, error) {
	if len(s) < 25 {
		return time.Time{}, fmt.Errorf("date CIM %q", s)
	}
	t, err := time.Parse("20060102150405.000000", s[:21])
	if err != nil {
		return time.Time{}, err
	}
	off, err := strconv.Atoi(s[21:])
	if err != nil {
		return time.Time{}, fmt.Errorf("date CIM %q", s)
	}
	return t.Add(-time.Duration(off) * time.Minute).UTC(), nil
}
