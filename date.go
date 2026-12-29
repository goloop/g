package g

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ErrParseDate is returned by StringToDate when the input string cannot be
// recognized by any of the candidate layouts. It can be tested with
// errors.Is.
var ErrParseDate = errors.New("g: date and time could not be recognized")

var (
	// The dataTimeFormats is predefined layouts for use
	// in DateToString, DateToStrings and StringToDate functions.
	// Each element shows by example the formatting of an element of
	// the reference time. Only these values are recognized.
	// Text in the layout string that is not recognized as part of the
	// reference time is echoed verbatim during Format and expected to appear
	// verbatim in the input to Parse.
	//
	//	Year: "2006" "06"
	//	Month: "Jan" "January" "01" "1"
	//	Day of the week: "Mon" "Monday"
	//	Day of the month: "2" "_2" "02"
	//	Day of the year: "__2" "002"
	//	Hour: "15" "3" "03" (PM or AM)
	//	Minute: "4" "04"
	//	Second: "5" "05"
	//	AM/PM mark: "PM"
	//
	// Numeric time zone offsets format as follows:
	//
	//	"-0700"     ±hhmm
	//	"-07:00"    ±hh:mm
	//	"-07"       ±hh
	//	"-070000"   ±hhmmss
	//	"-07:00:00" ±hh:mm:ss
	//
	// Replacing the sign in the format with a Z triggers
	// the ISO 8601 behavior of printing Z instead of an
	// offset for the UTC zone. Thus:
	//
	//	"Z0700"      Z or ±hhmm
	//	"Z07:00"     Z or ±hh:mm
	//	"Z07"        Z or ±hh
	//	"Z070000"    Z or ±hhmmss
	//	"Z07:00:00"  Z or ±hh:mm:ss
	dataTimeFormats = []string{
		time.Layout,
		time.ANSIC,
		time.UnixDate,
		time.RubyDate,
		time.RFC822,
		time.RFC822Z,
		time.RFC850,
		time.RFC1123,
		time.RFC1123Z,
		time.RFC3339,
		time.RFC3339Nano,
		time.Kitchen,
		time.Stamp,
		time.StampMilli,
		time.StampMicro,
		time.StampNano,
		time.DateTime,
		time.DateOnly,
		time.TimeOnly,

		"15:04", // short time: hours and minutes

		"2.1.06",
		"2.1.2006",
		"2.01.06",
		"2.01.2006",
		"02.01.2006",
		"02.1.06",
		"02.1.2006",

		"2.1.06 15:04",
		"2.1.2006 15:04",
		"2.01.06 15:04",
		"2.01.2006 15:04",
		"02.01.2006 15:04",
		"02.1.06 15:04",
		"02.1.2006 15:04",

		"2.1.06 15:04:05",
		"2.1.2006 15:04:05",
		"2.01.06 15:04:05",
		"2.01.2006 15:04:05",
		"02.01.2006 15:04:05",
		"02.1.06 15:04:05",
		"02.1.2006 15:04:05",

		"2/1/06",
		"2/1/2006",
		"2/01/06",
		"2/01/2006",
		"02/01/2006",
		"02/1/06",
		"02/1/2006",

		"2/1/06 15:04",
		"2/1/2006 15:04",
		"2/01/06 15:04",
		"2/01/2006 15:04",
		"02/01/2006 15:04",
		"02/1/06 15:04",
		"02/1/2006 15:04",

		"2/1/06 15:04:05",
		"2/1/2006 15:04:05",
		"2/01/06 15:04:05",
		"2/01/2006 15:04:05",
		"02/01/2006 15:04:05",
		"02/1/06 15:04:05",
		"02/1/2006 15:04:05",

		"2-1-06",
		"2-1-2006",
		"2-01-06",
		"2-01-2006",
		"02-01-2006",
		"02-1-06",
		"02-1-2006",

		"2-1-06 15:04",
		"2-1-2006 15:04",
		"2-01-06 15:04",
		"2-01-2006 15:04",
		"02-01-2006 15:04",
		"02-1-06 15:04",
		"02-1-2006 15:04",

		"2-1-06 15:04:05",
		"2-1-2006 15:04:05",
		"2-01-06 15:04:05",
		"2-01-2006 15:04:05",
		"02-01-2006 15:04:05",
		"02-1-06 15:04:05",
		"02-1-2006 15:04:05",

		"06/2/1",
		"2006/2/1",
		"06/2/01",
		"2006/2/01",
		"2006/02/01",
		"06/02/1",
		"2006/02/1",

		"06/2/1 15:04",
		"2006/2/1 15:04",
		"06/2/01 15:04",
		"2006/2/01 15:04",
		"2006/02/01 15:04",
		"06/02/1 15:04",
		"2006/02/1 15:04",

		"06/2/1 15:04:05",
		"2006/2/1 15:04:05",
		"06/2/01 15:04:05",
		"2006/2/01 15:04:05",
		"2006/02/01 15:04:05",
		"06/02/1 15:04:05",
		"2006/02/1 15:04:05",

		"06-2-1",
		"2006-2-1",
		"06-2-01",
		"2006-2-01",
		"2006-02-01",
		"06-02-1",
		"2006-02-1",

		"06-2-1 15:04",
		"2006-2-1 15:04",
		"06-2-01 15:04",
		"2006-2-01 15:04",
		"2006-02-01 15:04",
		"06-02-1 15:04",
		"2006-02-1 15:04",

		"06-2-1 15:04:05",
		"2006-2-1 15:04:05",
		"06-2-01 15:04:05",
		"2006-2-01 15:04:05",
		"2006-02-01 15:04:05",
		"06-02-1 15:04:05",
		"2006-02-1 15:04:05",

		"06/1/2",
		"2006/1/2",
		"06/01/2",
		"2006/01/2",
		"2006/01/02",
		"06/1/02",
		"2006/1/02",

		"06/1/2 15:04",
		"2006/1/2 15:04",
		"06/01/2 15:04",
		"2006/01/2 15:04",
		"2006/01/02 15:04",
		"06/1/02 15:04",
		"2006/1/02 15:04",

		"06/1/2 15:04:05",
		"2006/1/2 15:04:05",
		"06/01/2 15:04:05",
		"2006/01/2 15:04:05",
		"2006/01/02 15:04:05",
		"06/1/02 15:04:05",
		"2006/1/02 15:04:05",

		"06-1-2",
		"2006-1-2",
		"06-01-2",
		"2006-01-2",
		"06-1-02",
		"2006-1-02",

		"06-1-2 15:04",
		"2006-1-2 15:04",
		"06-01-2 15:04",
		"2006-01-2 15:04",
		"2006-01-02 15:04",
		"06-1-02 15:04",
		"2006-1-02 15:04",

		"06-1-2 15:04:05",
		"2006-1-2 15:04:05",
		"06-01-2 15:04:05",
		"2006-01-2 15:04:05",
		"06-1-02 15:04:05",
		"2006-1-02 15:04:05",
	}

	// The pythonToGolangFormats maps Python date format specifiers
	// to GoLang date format specifiers.
	//
	// Note that Python specifiers such as %U and %W have no
	// counterparts in GoLang.
	pythonToGolangFormats = map[string]string{
		"%d": "02",
		"%m": "01",
		"%Y": "2006",
		"%H": "15",
		"%M": "04",
		"%S": "05",
		"%a": "Mon",
		"%A": "Monday",
		"%w": "0", // no layout stands for it; see strftime
		"%b": "Jan",
		"%B": "January",
		"%y": "06",
		"%I": "03",
		"%p": "PM",
		"%f": "000000",
		"%z": "-0700",
		"%Z": "MST",
		"%j": "002",
		//"%U": "00", // ignored
		//"%W": "00", // ignored
		"%c": time.ANSIC,
		"%x": "01/02/06",
		"%X": "15:04:05",
		"%%": "%",
	}
)

// The pythonToGolangFormat converts a Python date format specifier to a
// GoLang date format specifier. It is what parsing uses; formatting goes
// through strftime, which can also write what no layout stands for.
//
// A directive is a percent sign and one letter. One that is not known is left
// in the layout as it is.
func pythonToGolangFormat(format string) string {
	var b strings.Builder
	b.Grow(len(format) + 16)
	for i := 0; i < len(format); i++ {
		if format[i] == '%' && i+1 < len(format) {
			if layout, ok := pythonToGolangFormats[format[i:i+2]]; ok {
				b.WriteString(layout)
				i++
				continue
			}
		}
		b.WriteByte(format[i])
	}

	return b.String()
}

// strftime formats t by a pattern with Python directives.
//
// Each directive is written from the time itself, and the text between
// directives is formatted as a Go layout, as it always was. Going through one
// converted layout instead cannot work for every directive: the number of the
// weekday has no layout at all, and microseconds are a layout only next to a
// decimal point.
func strftime(t time.Time, pattern string) string {
	var b strings.Builder
	b.Grow(len(pattern) + 16)

	text := 0 // where the text not yet written starts
	for i := 0; i+1 < len(pattern); i++ {
		if pattern[i] != '%' {
			continue
		}

		var value string
		switch pattern[i+1] {
		case 'w':
			value = strconv.Itoa(int(t.Weekday()))
		case 'f':
			micro := strconv.Itoa(t.Nanosecond() / 1000)
			value = "000000"[len(micro):] + micro
		case '%':
			value = "%"
		default:
			layout, ok := pythonToGolangFormats[pattern[i:i+2]]
			if !ok {
				continue // not a directive: part of the text
			}
			value = t.Format(layout)
		}

		if text < i {
			b.WriteString(t.Format(pattern[text:i]))
		}
		b.WriteString(value)
		i++
		text = i + 1
	}
	if text < len(pattern) {
		b.WriteString(t.Format(pattern[text:]))
	}

	return b.String()
}

// firstNumericFormat is where the layouts made of numbers and separators
// alone start in dataTimeFormats; the ones before it come from the time
// package and can hold names, zones and signs.
var firstNumericFormat = slices.Index(dataTimeFormats, "15:04")

// numericFormatSeps holds, for every layout from firstNumericFormat on, the
// separators it is written with. All of them are literal there, so a value
// that lacks one cannot match that layout.
var numericFormatSeps = func() []uint8 {
	seps := make([]uint8, len(dataTimeFormats)-firstNumericFormat)
	for i, layout := range dataTimeFormats[firstNumericFormat:] {
		seps[i], _ = dateSeparators(layout)
	}
	return seps
}()

// dateSeparators reports which separators s holds, one bit for each, and
// whether s holds nothing but what a numeric layout can read: digits, the
// separators, a comma, after which a fraction of a second may follow, and a
// plus sign, which a two-digit year may carry.
func dateSeparators(s string) (seps uint8, numeric bool) {
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case ' ':
			seps |= 1
		case '.':
			seps |= 2
		case '/':
			seps |= 4
		case '-':
			seps |= 8
		case ':':
			seps |= 16
		case ',', '+':
		default:
			if c < '0' || c > '9' {
				return seps, false
			}
		}
	}
	return seps, true
}

// parseKnownFormats tries the built-in layouts in order. A numeric layout is
// skipped when the value plainly cannot match it, which spares most of the
// attempts and changes nothing about which layout wins.
func parseKnownFormats(s string) (time.Time, bool) {
	seps, numeric := dateSeparators(s)
	for i, layout := range dataTimeFormats {
		if i >= firstNumericFormat {
			if !numeric {
				break
			}
			if need := numericFormatSeps[i-firstNumericFormat]; need&^seps != 0 {
				continue
			}
		}
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// StringToDate converts a string to a time.Time object using the provided
// formats. If no format is given, it uses default date-time formats.
//
// The candidate layouts are tried in order and the first one that parses
// the input wins. If none match, the function returns an error that wraps
// ErrParseDate (testable with errors.Is).
//
// Example usage:
//
//	// Automatic pattern detection.
//	t, err := StringToDate("2006-01-02")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Println(t)
//
//	t, err = StringToDate("2006/01/02 15:04:05")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Println(t)
//
//	// Using custom formats as Python.
//	t, err = StringToDate("Jan 02, 2006", "%b %d, %Y")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Println(t)
//
//	// Using Go's date formatting
//	t, err = StringToDate("Jan 02, 2006", "Jan 02, 2006")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Println(t)
func StringToDate(s string, patterns ...string) (time.Time, error) {
	formats := make([]string, 0, len(patterns))
	for _, pattern := range patterns {
		if strings.Contains(pattern, "%") {
			formats = append(formats, pythonToGolangFormat(pattern))
		} else {
			formats = append(formats, pattern)
		}
	}

	if len(formats) == 0 {
		if t, ok := parseKnownFormats(s); ok {
			return t, nil
		}
		return time.Time{}, fmt.Errorf("%w: %q", ErrParseDate, s)
	}

	for _, layout := range formats {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("%w: %q", ErrParseDate, s)
}

// DateToString converts a Date to a string based on the provided format.
//
// If multiple formats are provided, only the first one will be processed.
//
// Example usage:
//
//	date := time.Date(2023, 7, 17, 0, 0, 0, 0, time.UTC)
//	s, err := DateToString(date, "2006-01-02")
//	if err != nil {
//	  log.Fatal(err)
//	}
//	fmt.Println(s)  // Output: "2023-07-17"
func DateToString(t time.Time, patterns ...string) (string, error) {
	var formats []string
	if len(patterns) != 0 {
		formats = append(formats, patterns[0]) // first only value
	}

	s, err := DateToStrings(t, formats...)
	if err != nil {
		return "", err
	}

	return s[0], nil
}

// DateToStrings converts a Time object into string(s) using the
// provided formats. The function uses time.DateTime format as a default
// option if no format is provided. In case the pattern includes
// a percentage ("%") character, it converts Python strftime format
// to Go's time format before applying it.
//
// It returns one formatted string per pattern. Formatting never fails - an
// unrecognized layout simply echoes its literal text - so the returned error
// is always nil and kept only for signature compatibility.
//
// Example usage:
//
//	t := time.Now()
//	patterns := []string{"%Y-%m-%d", "02 Jan 06", time.RFC3339}
//	results, err := DateToStrings(t, patterns...)
//
//	if err != nil {
//		log.Fatal(err)
//		return
//	}
//
//	for i, str := range results {
//		fmt.Printf("Date in format %s: %s\n", patterns[i], str)
//	}
func DateToStrings(t time.Time, patterns ...string) ([]string, error) {
	if len(patterns) == 0 {
		return []string{t.Format(time.DateTime)}, nil
	}

	results := make([]string, 0, len(patterns))
	for _, pattern := range patterns {
		if strings.Contains(pattern, "%") {
			results = append(results, strftime(t, pattern))
		} else {
			results = append(results, t.Format(pattern))
		}
	}

	return results, nil
}

// ChangeTimeZone returns a time where the hour and minute are the same
// as the input time, but the time zone is changed. This can be used to
// convert a local time to a different time zone while keeping the "clock
// time" the same.
//
// Example usage:
//
//	t, _ := time.Parse(time.RFC3339, "2023-06-17T08:15:45Z")
//	newTime, err := ChangeTimeZone(t, "America/New_York")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Println(newTime)
//	// Output: 2023-06-17 08:15:45 -0400 EDT
func ChangeTimeZone(t time.Time, timezone string) (time.Time, error) {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return time.Time{}, err
	}

	return time.Date(
		t.Year(),
		t.Month(),
		t.Day(),
		t.Hour(),
		t.Minute(),
		t.Second(),
		t.Nanosecond(),
		loc,
	), nil
}

// SetTimeZone changes the time zone, and changes the local time
// according to the new time zone. This can be used to convert the time from
// one time zone to another. The time value will adjust to maintain the same
// moment in time, but the hour, minute, and second may change.
//
// Example usage:
//
//	t, _ := time.Parse(time.RFC3339, "2023-06-17T08:15:45Z")
//	newTime, err := SetTimeZone(t, "America/New_York")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Println(newTime)
//	// Output: 2023-06-17 04:15:45 -0400 EDT
func SetTimeZone(t time.Time, timezone string) (time.Time, error) {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return time.Time{}, err
	}

	return t.In(loc), nil
}

// MoveTimeZone adds or subtracts multiple time zones from a given time.
// The function uses the time.Duration type to add/subtract hours from
// the current time. Positive 'tz' values move the time forward, and
// negative values move it backward.
//
// Example usage:
//
//	t := time.Now()
//	newTime := MoveTimeZone(t, -3)
//	fmt.Println(newTime)
//	// Output: <current time minus 3 hours>
func MoveTimeZone(t time.Time, tz int) time.Time {
	return t.Add(time.Duration(tz) * time.Hour)
}
