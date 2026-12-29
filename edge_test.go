package g

import (
	"math"
	"math/rand"
	"slices"
	"strings"
	"testing"
	"time"
)

// refFilter is the filter written the plain way, with a map of characters.
// The real one is held against it.
func refFilter(s string, keep bool, patterns ...string) string {
	set := map[rune]struct{}{}
	for _, p := range patterns {
		for _, r := range p {
			set[r] = struct{}{}
		}
	}
	var b strings.Builder
	for _, r := range s {
		if _, ok := set[r]; ok == keep {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func refTrim(s string, patterns ...string) string {
	set := map[rune]struct{}{}
	for _, p := range patterns {
		for _, r := range p {
			set[r] = struct{}{}
		}
	}
	return strings.TrimFunc(s, func(r rune) bool {
		_, ok := set[r]
		return ok
	})
}

func checkFilters(t *testing.T, s string, patterns ...string) {
	t.Helper()
	if len(patterns) == 0 {
		if got, want := Weed(s), refFilter(s, false, Hidden); got != want {
			t.Fatalf("Weed(%q) = %q, want %q", s, got, want)
		}
		if got, want := Preserve(s), refFilter(s, true, Letters, Numbers, " "); got != want {
			t.Fatalf("Preserve(%q) = %q, want %q", s, got, want)
		}
		if got, want := Trim(s), refTrim(s, Whitespaces, Breakers); got != want {
			t.Fatalf("Trim(%q) = %q, want %q", s, got, want)
		}
		return
	}
	if got, want := Weed(s, patterns...), refFilter(s, false, patterns...); got != want {
		t.Fatalf("Weed(%q, %q) = %q, want %q", s, patterns, got, want)
	}
	if got, want := Preserve(s, patterns...), refFilter(s, true, patterns...); got != want {
		t.Fatalf("Preserve(%q, %q) = %q, want %q", s, patterns, got, want)
	}
	if got, want := Trim(s, patterns...), refTrim(s, patterns...); got != want {
		t.Fatalf("Trim(%q, %q) = %q, want %q", s, patterns, got, want)
	}
}

var filterSeeds = []string{
	"", "a", " a ", "a\tb\nc", "+38 (044) 123-45-67", "Hello, World! 123", "héllo wörld", "日本語 テキスト",
	"\xff", "a\xffb", "\xf0\x9f", "a\ufffdb", "\x00\x7f", "  \n\t ", strings.Repeat("ab ", 50),
}

func TestFiltersMatchThePlainForm(t *testing.T) {
	patternSets := [][]string{
		nil, {" "}, {" ()-."}, {Letters}, {Numbers, Symbols}, {"é", "本"}, {"a\xff"}, {"\ufffd"}, {""}, {"ab", "ba", "é "},
	}
	for _, s := range filterSeeds {
		for _, p := range patternSets {
			checkFilters(t, s, p...)
		}
	}

	rng := rand.New(rand.NewSource(1))
	alphabet := []string{"a", "b", " ", "\t", "\n", "1", "-", "é", "本", "\xff", "\ufffd", "\x80"}
	for i := 0; i < 20000; i++ {
		var b strings.Builder
		for j, n := 0, rng.Intn(12); j < n; j++ {
			b.WriteString(alphabet[rng.Intn(len(alphabet))])
		}
		checkFilters(t, b.String(), patternSets[rng.Intn(len(patternSets))]...)
	}
}

func FuzzFilters(f *testing.F) {
	for _, s := range filterSeeds {
		f.Add(s, " ()-.")
		f.Add(s, "")
	}
	f.Fuzz(func(t *testing.T, s, pattern string) {
		if pattern == "" {
			checkFilters(t, s)
			return
		}
		checkFilters(t, s, pattern)
	})
}

// A string that needs no change comes back without a copy.
func TestFiltersDoNotCopyACleanString(t *testing.T) {
	const clean = "a clean line of text without breakers"
	if n := testing.AllocsPerRun(100, func() { _ = Weed(clean) }); n != 0 {
		t.Errorf("Weed allocates %v times for a clean string", n)
	}
	if n := testing.AllocsPerRun(100, func() { _ = Preserve("clean 123") }); n != 0 {
		t.Errorf("Preserve allocates %v times for a clean string", n)
	}
}

// refParse tries every built-in layout in order, with no shortcut.
func refParse(s string) (time.Time, bool) {
	for _, layout := range dataTimeFormats {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func checkParse(t *testing.T, s string) {
	t.Helper()
	got, err := StringToDate(s)
	want, ok := refParse(s)
	if (err == nil) != ok || !got.Equal(want) || got.Location().String() != want.Location().String() {
		t.Fatalf("StringToDate(%q) = %v, %v; trying every layout gives %v, %v", s, got, err, want, ok)
	}
}

func TestStringToDateSkipsOnlyWhatCannotMatch(t *testing.T) {
	times := []time.Time{
		time.Date(2026, 12, 29, 10, 11, 12, 123456789, time.UTC),
		time.Date(2001, 2, 3, 4, 5, 6, 0, time.FixedZone("EET", 2*3600)),
		time.Date(1999, 11, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2030, 1, 12, 23, 59, 59, 500000000, time.UTC),
	}

	var values []string
	for _, ts := range times {
		for _, layout := range dataTimeFormats {
			values = append(values, ts.Format(layout))
		}
	}
	values = append(values, "", " ", "not a date", "10:11:12,5", "10:11:12.5", "1-2-06 10:11:12.250",
		"2026-12-29T10:11:12Z", "29.12.2026", "29,12,2026", "2026/12/29 ", " 2026/12/29", "1.2.3", "1/2/3 4:5",
		"2026--12-29", "2026-12-29  10:11", "99-99-99", "12", "1:2", "+1-2-06", "1-2-06x")

	for _, v := range values {
		checkParse(t, v)
		// The same value with one character changed or dropped.
		for i := 0; i < len(v); i++ {
			for _, c := range []string{"", " ", ".", "/", "-", ":", ",", "0", "x"} {
				checkParse(t, v[:i]+c+v[i+1:])
			}
		}
	}

	rng := rand.New(rand.NewSource(2))
	const alphabet = "0123456789 ./-:,T+"
	for i := 0; i < 50000; i++ {
		var b strings.Builder
		for j, n := 0, rng.Intn(20); j < n; j++ {
			b.WriteByte(alphabet[rng.Intn(len(alphabet))])
		}
		checkParse(t, b.String())
	}
}

func FuzzStringToDateShortcut(f *testing.F) {
	for _, s := range []string{"2026-12-29 10:11:12", "29.12.2026", "1/2/06 3:04", "10:11:12,5", "x"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) { checkParse(t, s) })
}

func TestPythonDirectives(t *testing.T) {
	ts := time.Date(2026, 12, 29, 10, 11, 12, 123456000, time.UTC) // a Tuesday
	early := time.Date(2026, 1, 4, 9, 5, 7, 42000, time.UTC)       // a Sunday

	for _, c := range []struct {
		t       time.Time
		pattern string
		want    string
	}{
		{ts, "%w", "2"},
		{early, "%w", "0"},
		{ts, "%H:%M:%S.%f", "10:11:12.123456"},
		{early, "%S.%f", "07.000042"},
		{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), "%f", "000000"},
		{ts, "%S%f", "12123456"},
		{ts, "%c", "Tue Dec 29 10:11:12 2026"},
		{early, "%c", "Sun Jan  4 09:05:07 2026"},
		{ts, "%Y-%m-%d %H:%M:%S", "2026-12-29 10:11:12"},
		{ts, "%a %A %b %B %j", "Tue Tuesday Dec December 363"},
		{ts, "%I %p %y %x %X", "10 AM 26 12/29/26 10:11:12"},
		{ts, "%Y-%m-%dT%H:%M:%S%z %Z", "2026-12-29T10:11:12+0000 UTC"},
		{ts, "%Y%%", "2026%"},
		{ts, "%%d", "%d"},
		{ts, "%", "%"},
		{ts, "%d%", "29%"},
		{ts, "%U week", "%U week"},
		{ts, "%d 2006", "29 2026"}, // the text between directives is still a layout
		{ts, "%d%m%Y", "29122026"},
	} {
		got, err := DateToString(c.t, c.pattern)
		if err != nil || got != c.want {
			t.Errorf("DateToString(%q) = %q, %v, want %q", c.pattern, got, err, c.want)
		}
	}

	// What is written with a directive is read back with it.
	for _, pattern := range []string{"%H:%M:%S.%f", "%Y-%m-%d %H:%M:%S.%f", "%c", "%d.%m.%Y %H:%M", "%x %X"} {
		text, _ := DateToString(ts, pattern)
		back, err := StringToDate(text, pattern)
		if err != nil {
			t.Errorf("StringToDate(%q, %q): %v", text, pattern, err)
			continue
		}
		if again, _ := DateToString(back, pattern); again != text {
			t.Errorf("%q: %q reads back as %q", pattern, text, again)
		}
	}

	// With no pattern and with a layout, nothing has changed.
	if got, _ := DateToStrings(ts); len(got) != 1 || got[0] != "2026-12-29 10:11:12" {
		t.Errorf("DateToStrings() = %q", got)
	}
	if got, _ := DateToStrings(ts, time.RFC3339, "02 Jan 06"); !slices.Equal(got, []string{"2026-12-29T10:11:12Z", "29 Dec 26"}) {
		t.Errorf("DateToStrings(layouts) = %q", got)
	}
}

// The result has one order, and it is the order the elements come in.
func TestSymmetricDifferenceOrder(t *testing.T) {
	a := []int{1, 2, 3, 9, 8, 7, 9, 1}
	b := []int{3, 6, 4, 5, 6, 4}
	want := []int{1, 2, 9, 8, 7, 6, 4, 5}
	for i := 0; i < 50; i++ {
		if got := SymmetricDifference(a, b); !slices.Equal(got, want) {
			t.Fatalf("SymmetricDifference = %v, want %v", got, want)
		}
	}
	if got := SymmetricDifference([]int{}, []int{}); got == nil || len(got) != 0 {
		t.Errorf("empty input gives %v", got)
	}
	if got := Sdiff([]string{"a", "b"}, []string{"b", "a"}); len(got) != 0 {
		t.Errorf("equal sets give %v", got)
	}
}

// A value that is not equal to itself is kept from either slice.
func TestSymmetricDifferenceKeepsNaN(t *testing.T) {
	nan := math.NaN()
	for name, got := range map[string][]float64{
		"second":      SymmetricDifference([]float64{}, []float64{nan}),
		"first":       SymmetricDifference([]float64{nan}, []float64{}),
		"alias":       Sdiff([]float64{}, []float64{nan}),
		"with others": SymmetricDifference([]float64{1, 2}, []float64{2, nan, 3, 3}),
	} {
		nans := 0
		for _, v := range got {
			if math.IsNaN(v) {
				nans++
			}
		}
		if nans != 1 {
			t.Errorf("%s: %v holds %d NaN, want 1", name, got, nans)
		}
	}
	if got := SymmetricDifference([]float64{1, 2}, []float64{2, nan, 3, 3}); len(got) != 3 || got[0] != 1 || got[2] != 3 {
		t.Errorf("order: %v", got)
	}
	if a, b := SymmetricDifference([]float64{nan, nan}, nil), SymmetricDifference(nil, []float64{nan, nan}); len(a) != len(b) {
		t.Errorf("the two orders disagree: %v and %v", a, b)
	}
	type point struct{ X float64 }
	if got := SymmetricDifference([]point{}, []point{{nan}}); len(got) != 1 || !math.IsNaN(got[0].X) {
		t.Errorf("struct: %v", got)
	}
}

func BenchmarkHelpers(b *testing.B) {
	ts := time.Date(2026, 12, 29, 10, 11, 12, 0, time.UTC)
	x, y := Range(0, 200), Range(100, 300)
	for _, c := range []struct {
		name string
		f    func()
	}{
		{"Weed", func() { _ = Weed("+38 (044) 123-45-67", " ()-.") }},
		{"WeedClean", func() { _ = Weed("a clean line of text without breakers") }},
		{"Trim", func() { _ = Trim("  some text \n") }},
		{"Preserve", func() { _ = Preserve("Hello, World! 123") }},
		{"ParseDateTime", func() { _, _ = StringToDate("2026-12-29 10:11:12") }},
		{"ParseDMY", func() { _, _ = StringToDate("29.12.2026") }},
		{"ParseLate", func() { _, _ = StringToDate("2026-1-2 15:04:05") }},
		{"ParseBad", func() { _, _ = StringToDate("not a date") }},
		{"Format", func() { _, _ = DateToString(ts, "%Y-%m-%d %H:%M:%S") }},
		{"SymmetricDifference", func() { _ = SymmetricDifference(x, y) }},
	} {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				c.f()
			}
		})
	}
}
