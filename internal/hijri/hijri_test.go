package hijri

import (
	"testing"
	"time"
)

func TestUmmAlQuraKnownDates(t *testing.T) {
	SetMethod("umalqura")
	cases := []struct {
		g          time.Time
		y, m, d    int
	}{
		{time.Date(2026, 2, 18, 12, 0, 0, 0, time.UTC), 1447, 9, 1},  // 1 Ramadan 1447
		{time.Date(2026, 3, 20, 12, 0, 0, 0, time.UTC), 1447, 10, 1}, // Eid al-Fitr 1447
		{time.Date(2026, 6, 16, 12, 0, 0, 0, time.UTC), 1448, 1, 1},  // 1 Muharram 1448
	}
	for _, c := range cases {
		if got := To(c.g, 0); got != (Date{c.y, c.m, c.d}) {
			t.Errorf("To(%s) = %v, want %d-%d-%d", c.g.Format("2006-01-02"), got, c.y, c.m, c.d)
		}
		back, ok := From(c.y, c.m, c.d, 0, time.UTC)
		if !ok || back.Format("2006-01-02") != c.g.Format("2006-01-02") {
			t.Errorf("From(%d-%d-%d) = %v, %v", c.y, c.m, c.d, back, ok)
		}
	}
}

func TestOffsetShiftsTheDate(t *testing.T) {
	SetMethod("umalqura")
	g := time.Date(2026, 3, 20, 12, 0, 0, 0, time.UTC)
	if d := To(g, -1); d != (Date{1447, 9, 30}) && d != (Date{1447, 9, 29}) {
		t.Errorf("offset -1 gave %v", d)
	}
}

func TestMonthLengths(t *testing.T) {
	SetMethod("umalqura")
	for _, m := range []int{9, 10} {
		_, n := Month(1447, m, 0, time.UTC)
		if n != 29 && n != 30 {
			t.Errorf("month %d has %d days", m, n)
		}
	}
}
