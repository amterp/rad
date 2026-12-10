package core

import (
	"time"

	"github.com/amterp/rad/rts/rl"

	"github.com/amterp/rad/rts"
)

var FuncSleep = BuiltInFunc{
	Name: FUNC_SLEEP,
	Execute: func(f FuncInvocation) RadValue {
		duration := f.GetArg("_duration")
		dur, ok := durationFromRadValue(duration)
		if !ok {
			return f.ReturnErrf(rl.ErrSleepStr, "Invalid string argument: %q", ToPrintableQuoteStr(duration.Val, false))
		}
		err := sleep(f.i, dur, f.namedArgs)
		if err != nil {
			return f.Return(err)
		}
		return VOID_SENTINEL
	},
}

// durationFromRadValue reads a duration the way sleep() takes one: ints and
// floats are seconds, as are numeric strings; other strings use the duration
// format ("1h30m", "500ms"). ok is false only for an unparseable string.
func durationFromRadValue(v RadValue) (dur time.Duration, ok bool) {
	switch coerced := v.Val.(type) {
	case int64:
		return time.Duration(coerced) * time.Second, true
	case float64:
		return time.Duration(coerced*1000) * time.Millisecond, true
	case RadString:
		durStr := coerced.Plain()
		if floatVal, err := rts.ParseFloat(durStr); err == nil {
			return time.Duration(floatVal*1000) * time.Millisecond, true
		}
		if nanos, err := ParseDurationString(durStr); err == nil {
			return time.Duration(nanos), true
		}
		return 0, false
	default:
		panic("Bug! durationFromRadValue takes only int, float or str")
	}
}

func sleep(i *Interpreter, dur time.Duration, namedArgs map[string]namedArg) *RadError {
	if dur < 0 {
		return NewErrorStrf("Cannot take a negative duration: %q", dur.String())
	}

	if title, ok := namedArgs[namedArgTitle]; ok {
		RP.Printf(ToPrintableQuoteStr(title.value, false) + "\n")
	}

	// Use the interpreter's signal context so a signal handler can wake us
	// up early. If the sleep returns due to ctx cancellation, the signal
	// will be dispatched at the next checkpoint after this builtin returns.
	RSleep(i.signals.Ctx(), dur)
	return nil
}
