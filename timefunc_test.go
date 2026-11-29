package main

import (
	"testing"
	"time"
)

func TestISO8601ToRFC3339(t *testing.T) {
	cases := []struct {
		in   string
		want string
		err  string
	}{{
		in:   "2019-03-30 10:00:00 +0900",
		want: "2019-03-30T10:00:00+09:00",
		err:  "",
	}, {
		in:   "",
		want: "",
		err:  "time string is not ISO8601 format",
	}}
	for _, c := range cases {
		got, err := ISO8601ToRFC3339(c.in)
		// check err
		if err != nil {
			if err.Error() != c.err {
				t.Fatalf("ISO8601ToRFC3339(%v): got err %s, want err %v", c.in, err.Error(), c.err)
			}
		}
		// check value
		if got != c.want {
			t.Fatalf("ISO8601ToRFC3339(%v): got %s, want %s", c.in, got, c.want)
		}
	}
}

func TestPreviousMonthRange(t *testing.T) {
	cases := []struct {
		now         time.Time
		since, last string
	}{
		{time.Date(2025, time.March, 15, 12, 0, 0, 0, time.UTC), "2025-02-01", "2025-02-28"},
		{time.Date(2024, time.March, 1, 0, 0, 0, 0, time.UTC), "2024-02-01", "2024-02-29"}, // leap year
		{time.Date(2025, time.January, 10, 0, 0, 0, 0, time.UTC), "2024-12-01", "2024-12-31"},
		{time.Date(2025, time.December, 31, 23, 59, 59, 0, time.UTC), "2025-11-01", "2025-11-30"},
	}
	for _, c := range cases {
		since, last := previousMonthRange(c.now)
		if since != c.since || last != c.last {
			t.Errorf("previousMonthRange(%v) = %s, %s; want %s, %s", c.now, since, last, c.since, c.last)
		}
	}
}
