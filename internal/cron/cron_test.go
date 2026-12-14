package cron

import (
	"testing"
	"time"
)

func TestParseAndMatches(t *testing.T) {
	s, err := Parse("0 */6 * * *")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	loc := time.FixedZone("CST", 8*3600)
	if !s.Matches(time.Date(2026, 12, 15, 6, 0, 0, 0, loc)) {
		t.Fatal("expected 06:00 to match 0 */6 * * *")
	}
	if s.Matches(time.Date(2026, 12, 15, 7, 0, 0, 0, loc)) {
		t.Fatal("expected 07:00 not to match 0 */6 * * *")
	}
	if s.Matches(time.Date(2026, 12, 15, 6, 1, 0, 0, loc)) {
		t.Fatal("expected 06:01 not to match 0 */6 * * *")
	}
}

func TestSundaySevenAndStepRanges(t *testing.T) {
	s, err := Parse("15-45/15 3 * * 7")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	loc := time.UTC
	// 2026-12-13 is Sunday
	if !s.Matches(time.Date(2026, 12, 13, 3, 15, 0, 0, loc)) {
		t.Fatal("expected Sunday 03:15 to match")
	}
	if !s.Matches(time.Date(2026, 12, 13, 3, 45, 0, 0, loc)) {
		t.Fatal("expected Sunday 03:45 to match")
	}
	if s.Matches(time.Date(2026, 12, 14, 3, 15, 0, 0, loc)) {
		t.Fatal("expected Monday 03:15 not to match")
	}
}

func TestDOMAndDOWUnion(t *testing.T) {
	s, err := Parse("0 0 1 * 1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	loc := time.UTC
	// 2026-12-01 is Tuesday (DOM matches)
	if !s.Matches(time.Date(2026, 12, 1, 0, 0, 0, 0, loc)) {
		t.Fatal("expected 1st of month to match via DOM")
	}
	// 2026-12-14 is Monday (DOW matches)
	if !s.Matches(time.Date(2026, 12, 14, 0, 0, 0, 0, loc)) {
		t.Fatal("expected Monday to match via DOW")
	}
}

func TestNext(t *testing.T) {
	s, err := Parse("30 3 * * *")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	loc := time.FixedZone("CST", 8*3600)
	after := time.Date(2026, 12, 15, 4, 0, 20, 0, loc)
	got := s.Next(after)
	want := time.Date(2026, 12, 16, 3, 30, 0, 0, loc)
	if !got.Equal(want) {
		t.Fatalf("Next() = %v, want %v", got, want)
	}
}

func TestParseInvalid(t *testing.T) {
	cases := []string{
		"",
		"* * *",
		"* * * * * *",
		"60 * * * *",
		"* 24 * * *",
		"* * 0 * *",
		"* * * 13 *",
		"* * * * 8",
		"*/0 * * * *",
		"5-2 * * * *",
	}
	for _, tc := range cases {
		if _, err := Parse(tc); err == nil {
			t.Errorf("expected error for invalid expr %q", tc)
		}
	}
}
