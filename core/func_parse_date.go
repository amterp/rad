package core

import (
	"fmt"
	"strings"
	"time"

	"github.com/amterp/rad/rts/rl"
)

// Ordered longest-first so e.g. YYYY is replaced before a hypothetical YY.
var dateFormatTokens = []struct {
	token    string
	goLayout string
}{
	{"YYYY", "2006"},
	{"MM", "01"},
	{"DD", "02"},
	{"HH", "15"},
	{"mm", "04"},
	{"ss", "05"},
	// Go's Z0700 reads "+0000", "-0500" or "Z". Not a single "Z": formats
	// such as "YYYY-MM-DDTHH:mm:ssZ" already use that as a literal.
	{"ZZ", "Z0700"},
}

// Auto-detect formats tried in order. More specific formats come first so we
// don't accidentally match a datetime string as just a date. hasTz marks
// formats that capture timezone from the input string; timeOnly marks a bare
// time of day, which takes today's date.
//
// Go's .999999999 layout gracefully accepts absent fractional seconds, so
// each entry covers both fractional and non-fractional variants. Z07:00 needs
// a colon in the offset and Z0700 needs none, so the two never overlap.
var autoDetectFormats = []struct {
	layout   string
	hasTz    bool
	timeOnly bool
}{
	{time.RFC3339Nano, true, false},                      // 2006-01-02T15:04:05[.nnn]Z or +HH:MM
	{"2006-01-02T15:04:05.999999999Z0700", true, false},  // T separator, +HHMM offset
	{"2006-01-02 15:04:05.999999999Z07:00", true, false}, // space separator, +HH:MM offset
	{"2006-01-02 15:04:05.999999999Z0700", true, false},  // space separator, +HHMM offset
	{"2006-01-02T15:04:05.999999999", false, false},      // T separator, no tz
	{"2006-01-02 15:04:05.999999999", false, false},      // space separator, no tz
	{"2006-01-02T15:04Z07:00", true, false},              // minute precision variants
	{"2006-01-02T15:04Z0700", true, false},
	{"2006-01-02 15:04Z07:00", true, false},
	{"2006-01-02 15:04Z0700", true, false},
	{"2006-01-02T15:04", false, false},
	{"2006-01-02 15:04", false, false},
	{"2006-01-02", false, false},        // date only
	{"15:04:05.999999999", false, true}, // time of day, today
	{"15:04", false, true},
}

func convertFormatToGoLayout(format string) string {
	result := format
	for _, tok := range dateFormatTokens {
		result = strings.ReplaceAll(result, tok.token, tok.goLayout)
	}
	return result
}

var FuncParseDate = BuiltInFunc{
	Name: FUNC_PARSE_DATE,
	Execute: func(f FuncInvocation) RadValue {
		dateStr := f.GetStr("_date").Plain()
		formatArg := f.GetArg("format")
		tz := f.GetStr("tz").Plain()

		// Resolve output timezone
		var location *time.Location
		if tz == "local" {
			location = RClock.Local()
		} else {
			var err error
			location, err = time.LoadLocation(tz)
			if err != nil {
				return f.ReturnErrf(rl.ErrInvalidTimeZone, "Invalid time zone '%s'", tz)
			}
		}

		if dateStr == "" {
			return f.Return(NewErrorStr("Cannot parse an empty date string").SetCode(rl.ErrParseDate))
		}

		var parsedTime time.Time

		if !formatArg.IsNull() {
			// Explicit format: convert tokens to Go layout, parse in target tz
			format := formatArg.RequireStr(f.i, f.callNode).Plain()
			if format == "" {
				return f.Return(NewErrorStr("Cannot parse date with an empty format string").SetCode(rl.ErrParseDate))
			}
			goLayout := convertFormatToGoLayout(format)

			t, err := time.ParseInLocation(goLayout, dateStr, location)
			if err != nil {
				errMsg := fmt.Sprintf("Failed to parse date %q with format %q", dateStr, format)
				return f.Return(NewErrorStr(errMsg).SetCode(rl.ErrParseDate))
			}
			// A ZZ offset in the input parses into that offset's zone.
			parsedTime = t.In(location)
		} else {
			// Auto-detect: try known unambiguous formats
			var parsed bool
			for _, af := range autoDetectFormats {
				if af.hasTz {
					t, err := time.Parse(af.layout, dateStr)
					if err == nil {
						parsedTime = t.In(location)
						parsed = true
						break
					}
				} else if af.timeOnly {
					t, err := time.Parse(af.layout, dateStr)
					if err == nil {
						today := RClock.Now().In(location)
						parsedTime = time.Date(today.Year(), today.Month(), today.Day(),
							t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), location)
						parsed = true
						break
					}
				} else {
					t, err := time.ParseInLocation(af.layout, dateStr, location)
					if err == nil {
						parsedTime = t
						parsed = true
						break
					}
				}
			}

			if !parsed {
				errMsg := fmt.Sprintf(
					"Failed to parse date %q. Supported formats: YYYY-MM-DD, YYYY-MM-DDTHH:mm[:ss], "+
						"YYYY-MM-DD HH:mm[:ss] (with optional timezone offset and fractional seconds), "+
						"and HH:mm[:ss] for a time today. "+
						"Use 'format' to specify a custom format, e.g. parse_date(%q, format=\"DD/MM/YYYY\").",
					dateStr, dateStr,
				)
				return f.Return(NewErrorStr(errMsg).SetCode(rl.ErrParseDate))
			}
		}

		return f.Return(NewTimeMap(parsedTime))
	},
}
