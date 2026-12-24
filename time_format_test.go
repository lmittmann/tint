package tint

import (
	"testing"
	"time"
)

func TestTimeAttributeYearWidth(t *testing.T) {
	for _, year := range []int{-1, 9999, 10000} {
		when := time.Date(year, 1, 2, 3, 4, 5, 123456789, time.UTC)
		got := appendRFC3339Millis([]byte("when="), when)
		want := "when=" + when.Format("2006-01-02T15:04:05.000Z07:00")
		if string(got) != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
