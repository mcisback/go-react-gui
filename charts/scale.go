package charts

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// ticks returns round values between lo and hi, about as many as wanted, and their distance.
func ticks(lo, hi float64, wanted int) (at []float64, step float64) {
	if !(hi > lo) || math.IsInf(hi-lo, 0) {
		return []float64{lo}, 1
	}
	raw := (hi - lo) / float64(max(1, wanted))
	size := math.Pow(10, math.Floor(math.Log10(raw)))
	step = 10 * size
	for _, m := range []float64{1, 2, 5} {
		if m*size >= raw*0.999 {
			step = m * size
			break
		}
	}
	first := math.Ceil(lo/step - 1e-9)
	if first == 0 {
		first = 0 // and not -0, which would be visible in texts
	}
	for i := first; i*step <= hi+step*1e-9; i++ {
		at = append(at, i*step)
	}
	return at, step
}

// round enlarges a range to the next ticks.
func round(lo, hi float64, wanted int) (float64, float64) {
	if lo == hi {
		if lo == 0 {
			return 0, 1
		}
		d := math.Abs(lo) / 2
		lo, hi = lo-d, hi+d
	}
	_, step := ticks(lo, hi, wanted)
	return math.Floor(lo/step+1e-9) * step, math.Ceil(hi/step-1e-9) * step
}

// FormatNumber writes a number with commas between thousands, and only as many decimals as a
// scale with the given step needs. It is the default for axes.
func FormatNumber(v, step float64) string {
	decimals := 0
	if step > 0 && step < 1 {
		decimals = min(10, int(math.Ceil(-math.Log10(step)-1e-9)))
	}
	if math.Abs(v) < step*1e-6 {
		v = 0 // not "-0"
	}
	s := strconv.FormatFloat(math.Abs(v), 'f', decimals, 64)
	whole, frac, _ := strings.Cut(s, ".")
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	if frac != "" {
		whole += "." + frac
	}
	if v < 0 {
		whole = "-" + whole
	}
	return whole
}

// timeSteps are the distances between ticks of a time axis, in seconds.
var timeSteps = []float64{
	1, 2, 5, 10, 15, 30, 60, 120, 300, 600, 900, 1800, 3600, 7200, 3 * 3600, 6 * 3600, 12 * 3600, 86400, 2 * 86400, 7 * 86400,
}

// timeTicks returns ticks at full minutes, hours, days, months or years.
func timeTicks(lo, hi float64, wanted int, zone *time.Location) (at []float64, format string) {
	if !(hi > lo) {
		return []float64{lo}, "2 Jan 15:04"
	}
	raw := (hi - lo) / float64(max(1, wanted))
	for _, s := range timeSteps {
		if s < raw {
			continue
		}
		start := time.Unix(int64(lo), 0).In(zone)
		midnight := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, zone)
		if s >= 86400 {
			for t, i := midnight, 0; float64(t.Unix()) <= hi && i < 1000; i++ {
				if float64(t.Unix()) >= lo {
					at = append(at, float64(t.Unix()))
				}
				t = t.AddDate(0, 0, int(s/86400))
			}
			return at, "2 Jan"
		}
		base := float64(midnight.Unix())
		for v := base + math.Ceil((lo-base)/s)*s; v <= hi; v += s {
			at = append(at, v)
		}
		if s < 60 {
			return at, "15:04:05"
		}
		return at, "15:04"
	}
	months := 1
	for _, m := range []int{1, 3, 6, 12, 24, 60, 120, 240, 600} {
		if months = m; float64(m)*30.4*86400 >= raw {
			break
		}
	}
	start := time.Unix(int64(lo), 0).In(zone)
	t := time.Date(start.Year(), 1, 1, 0, 0, 0, 0, zone)
	if months > 12 {
		t = time.Date(start.Year()/(months/12)*(months/12), 1, 1, 0, 0, 0, 0, zone)
	}
	for i := 0; float64(t.Unix()) <= hi && i < 1000; i++ {
		if float64(t.Unix()) >= lo {
			at = append(at, float64(t.Unix()))
		}
		t = t.AddDate(0, months, 0)
	}
	if months >= 12 {
		return at, "2006"
	}
	return at, "Jan 2006"
}
