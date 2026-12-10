package core

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	com "github.com/amterp/rad/core/common"

	"github.com/amterp/rad/rts/prompts"
	"github.com/amterp/rad/rts/rl"

	"github.com/amterp/radish"

	fid "github.com/amterp/flexid"

	"github.com/google/uuid"

	"github.com/amterp/rad/rts"
	"github.com/samber/lo"
)

// Note: when adding functions, update the docs! docs-web/docs/reference/functions.md
const (
	FUNC_PRINT              = "print"
	FUNC_PRINT_ERR          = "print_err"
	FUNC_PPRINT             = "pprint"
	FUNC_DEBUG              = "debug"
	FUNC_EXIT               = "exit"
	FUNC_SLEEP              = "sleep"
	FUNC_SEED_RANDOM        = "seed_random"
	FUNC_RAND               = "rand"
	FUNC_RAND_INT           = "rand_int"
	FUNC_REPLACE            = "replace"
	FUNC_LEN                = "len"
	FUNC_SORT               = "sort"
	FUNC_NOW                = "now"
	FUNC_PARSE_EPOCH        = "parse_epoch"
	FUNC_PARSE_DATE         = "parse_date"
	FUNC_TYPE_OF            = "type_of"
	FUNC_JOIN               = "join"
	FUNC_UPPER              = "upper"
	FUNC_LOWER              = "lower"
	FUNC_STARTS_WITH        = "starts_with"
	FUNC_ENDS_WITH          = "ends_with"
	FUNC_PICK               = "pick"
	FUNC_PICK_KV            = "pick_kv"
	FUNC_PICK_FROM_RESOURCE = "pick_from_resource"
	FUNC_MULTIPICK          = "multipick"
	FUNC_KEYS               = "keys"
	FUNC_VALUES             = "values"
	FUNC_TRUNCATE           = "truncate"
	FUNC_SPLIT              = "split"
	FUNC_SPLIT_LINES        = "split_lines"
	FUNC_RANGE              = "range"
	FUNC_UNIQUE             = "unique"
	FUNC_INDEX_OF           = "index_of"
	FUNC_CONFIRM            = "confirm"
	FUNC_INPUT              = "input"
	FUNC_PARSE_JSON         = "parse_json"
	FUNC_TO_JSON            = "to_json"
	FUNC_PARSE_INT          = "parse_int"
	FUNC_PARSE_FLOAT        = "parse_float"
	FUNC_HTTP_GET           = "http_get"
	FUNC_HTTP_POST          = "http_post"
	FUNC_HTTP_PUT           = "http_put"
	FUNC_HTTP_PATCH         = "http_patch"
	FUNC_HTTP_DELETE        = "http_delete"
	FUNC_HTTP_HEAD          = "http_head"
	FUNC_HTTP_OPTIONS       = "http_options"
	FUNC_HTTP_TRACE         = "http_trace"
	FUNC_HTTP_CONNECT       = "http_connect"
	FUNC_ABS                = "abs"
	FUNC_POW                = "pow"
	FUNC_ERROR              = "error"
	FUNC_GET_PATH           = "get_path"
	FUNC_FIND_PATHS         = "find_paths"
	FUNC_DELETE_PATH        = "delete_path"
	FUNC_MKDIR              = "mkdir"
	FUNC_BASE_NAME          = "base_name"
	FUNC_DIR_NAME           = "dir_name"
	FUNC_JOIN_PATHS         = "join_paths"
	FUNC_GET_OS             = "get_os"
	FUNC_FORMAT_EPOCH       = "format_epoch"
	FUNC_COUNT              = "count"
	FUNC_ZIP                = "zip"
	FUNC_STR                = "str"
	FUNC_INT                = "int"
	FUNC_FLOAT              = "float"
	FUNC_SUM                = "sum"
	FUNC_TRIM               = "trim"
	FUNC_TRIM_PREFIX        = "trim_prefix"
	FUNC_TRIM_SUFFIX        = "trim_suffix"
	FUNC_TRIM_LEFT          = "trim_left"
	FUNC_TRIM_RIGHT         = "trim_right"
	FUNC_READ_FILE          = "read_file"
	FUNC_WRITE_FILE         = "write_file"
	FUNC_READ_STDIN         = "read_stdin"
	FUNC_HAS_STDIN          = "has_stdin"
	FUNC_ROUND              = "round"
	FUNC_CEIL               = "ceil"
	FUNC_FLOOR              = "floor"
	FUNC_MIN                = "min"
	FUNC_MAX                = "max"
	FUNC_MATCHES            = "matches"
	FUNC_CLAMP              = "clamp"
	FUNC_REVERSE            = "reverse"
	FUNC_IS_DEFINED         = "is_defined" // todo might be poorly named. should focus on vars. Or maybe just embrace works for anything, name it 'exists'?
	FUNC_HYPERLINK          = "hyperlink"
	FUNC_UUID_V4            = "uuid_v4"
	FUNC_UUID_V7            = "uuid_v7"
	FUNC_GEN_FID            = "gen_fid"
	FUNC_GET_RAD_HOME       = "get_rad_home"
	FUNC_GET_STASH_PATH     = "get_stash_path"
	FUNC_LOAD_STATE         = "load_state"
	FUNC_SAVE_STATE         = "save_state"
	FUNC_LOAD_STASH_FILE    = "load_stash_file"
	FUNC_WRITE_STASH_FILE   = "write_stash_file"
	FUNC_GET_ENV            = "get_env"
	FUNC_SET_ENV            = "set_env"
	FUNC_UNSET_ENV          = "unset_env"
	FUNC_URL_ENCODE         = "url_encode"
	FUNC_GET_PID            = "get_pid"
	FUNC_HASH               = "hash"
	FUNC_ENCODE_BASE64      = "encode_base64"
	FUNC_DECODE_BASE64      = "decode_base64"
	FUNC_ENCODE_BASE16      = "encode_base16"
	FUNC_DECODE_BASE16      = "decode_base16"
	FUNC_MAP                = "map"
	FUNC_FILTER             = "filter"
	FUNC_FLAT_MAP           = "flat_map"
	FUNC_LOAD               = "load"
	FUNC_COLOR_RGB          = "color_rgb"
	FUNC_COLORIZE           = "colorize"
	FUNC_PARSE_DURATION     = "parse_duration"
	FUNC_CONVERT_DURATION   = "convert_duration"
	FUNC_GET_ARGS           = "get_args"
	FUNC_SIGNAL_IGNORE      = "signal_ignore"
	FUNC_SIGNAL_TRAP        = "signal_trap"

	INTERNAL_FUNC_GET_STASH_ID    = "_rad_get_stash_id"
	INTERNAL_FUNC_DELETE_STASH    = "_rad_delete_stash"
	INTERNAL_FUNC_RUN_CHECK       = "_rad_run_check"
	INTERNAL_FUNC_FMT             = "_rad_fmt"
	INTERNAL_FUNC_CHECK_FROM_LOGS = "_rad_check_from_logs"
	INTERNAL_FUNC_EXPLAIN         = "_rad_explain"
	INTERNAL_FUNC_EXPLAIN_LIST    = "_rad_explain_list"
	INTERNAL_FUNC_DOCS_TOC        = "_rad_docs_toc"
	INTERNAL_FUNC_DOCS_GET        = "_rad_docs_get"
	INTERNAL_FUNC_DOCS_FULL       = "_rad_docs_full"
	INTERNAL_FUNC_DOCS_URL        = "_rad_docs_url"
	INTERNAL_FUNC_RENDER          = "_rad_render"

	namedArgPreferExact    = "prefer_exact"
	namedArgReverse        = "reverse"
	namedArgTitle          = "title"
	namedArgPrompt         = "prompt"
	namedArgHeaders        = "headers"
	namedArgBody           = "body"
	namedArgJson           = "json"
	namedArgHint           = "hint"
	namedArgDefault        = "default"
	namedArgSecret         = "secret"
	namedArgEnd            = "end"
	namedArgSep            = "sep"
	namedArgFill           = "fill"
	namedArgStrict         = "strict"
	namedArgMode           = "mode"
	namedArgDepth          = "depth"
	namedArgRelative       = "relative"
	namedArgAppend         = "append"
	namedArgTickSizeMs     = "tick_size_ms"
	namedArgNumRandomChars = "num_random_chars"
	namedArgAlphabet       = "alphabet"
	namedArgInsecure       = "insecure"
	namedArgQuery          = "query"
	namedArgTimeout        = "timeout"
	namedArgUrlSafe        = "url_safe"
	namedArgPadding        = "padding"
	namedArgReload         = "reload"
	namedArgOverride       = "override"
	namedArgUnit           = "unit"
	namedArgTz             = "tz"

	constContent        = "content" // todo rename to 'contents'? feels more natural
	constCreated        = "created"
	constSizeBytes      = "size_bytes"
	constBytesWritten   = "bytes_written"
	constText           = "text"
	constBytes          = "bytes"
	constCode           = "code"
	constMsg            = "msg"
	constTarget         = "target"
	constCwd            = "cwd"
	constAbsolute       = "absolute"
	constPath           = "path"
	constAlgo           = "algo"
	constSha1           = "sha1"
	constSha256         = "sha256"
	constSha512         = "sha512"
	constMd5            = "md5"
	constExists         = "exists"
	constFullPath       = "full_path"
	constBaseName       = "base_name"
	constPermissions    = "permissions"
	constType           = "type"
	constModifiedMillis = "modified_millis"
	constAccessedMillis = "accessed_millis"
	constDir            = "dir"
	constFile           = "file"
	constDefault        = "default"
	constAuto           = "auto"
	constSeconds        = "seconds"
	constMillis         = "millis"
	constMicros         = "micros"
	constNanos          = "nanos"
	constMilliseconds   = "milliseconds" // deprecated, kept for migration errors
	constMicroseconds   = "microseconds" // deprecated, kept for migration errors
	constNanoseconds    = "nanoseconds"  // deprecated, kept for migration errors
)

var (
	NO_NAMED_ARGS_INPUT = map[string]namedArg{}
)

type FuncInvocation struct {
	i            *Interpreter
	callNode     rl.Node
	args         []PosArg
	namedArgs    map[string]namedArg
	panicIfError bool
}

func NewFnInvocation(
	i *Interpreter,
	callNode rl.Node,
	funcName string,
	args []PosArg,
	namedArgs map[string]namedArg,
	isBuiltIn bool,
) FuncInvocation {
	return FuncInvocation{
		i:            i,
		callNode:     callNode,
		args:         args,
		namedArgs:    namedArgs,
		panicIfError: !(funcName == FUNC_ERROR && isBuiltIn),
	}
}

// IsNamedArgSet reports whether the caller passed the named argument, which tells
// an explicit null apart from an omitted argument that defaulted to null.
func (f FuncInvocation) IsNamedArgSet(name string) bool {
	_, ok := f.namedArgs[name]
	return ok
}

func (f FuncInvocation) GetArg(name string) RadValue {
	val, ok := f.i.env.GetVar(name)
	if !ok {
		panic(fmt.Sprintf("Bug!! In built function requested undefined arg '%s', is your signature correct?",
			name))
	}
	return val
}

func (f FuncInvocation) GetBool(name string) bool {
	return f.GetArg(name).RequireBool(f.i, f.callNode)
}

func (f FuncInvocation) GetInt(name string) int64 {
	return f.GetArg(name).RequireInt(f.i, f.callNode)
}

func (f FuncInvocation) GetIntAllowingBool(name string) int64 {
	return f.GetArg(name).RequireIntAllowingBool(f.i, f.callNode)
}

func (f FuncInvocation) GetFloat(name string) float64 {
	return f.GetArg(name).RequireFloatAllowingInt(f.i, f.callNode)
}

func (f FuncInvocation) GetStr(name string) RadString {
	return f.GetArg(name).RequireStr(f.i, f.callNode)
}

func (f FuncInvocation) GetList(name string) *RadList {
	return f.GetArg(name).RequireList(f.i, f.callNode)
}

func (f FuncInvocation) GetMap(name string) *RadMap {
	return f.GetArg(name).RequireMap(f.i, f.callNode)
}

func (f FuncInvocation) GetFn(name string) RadFn {
	return f.GetArg(name).RequireFn(f.i, f.callNode)
}

func (f FuncInvocation) Return(vals ...interface{}) RadValue {
	return newRadValues(f.i, f.callNode, vals...)
}

func (f FuncInvocation) ReturnErrf(code rl.Error, msg string, args ...interface{}) RadValue {
	return f.Return(NewErrorStrf(msg, args...).SetCode(code).SetSpan(nodeSpanPtr(f.callNode)))
}

// todo add 'usage' to each function? self-documenting errors when incorrectly using
type BuiltInFunc struct {
	Name      string
	Signature *rts.FnSignature
	Execute   func(FuncInvocation) RadValue
}

var FunctionsByName map[string]BuiltInFunc

func init() {
	functions := []BuiltInFunc{
		FuncPrint,
		FuncPPrint,
		FuncDebug,
		FuncPrintErr,
		FuncExit,
		FuncSleep,
		FuncSignalIgnore,
		FuncSignalTrap,
		FuncParseDuration,
		FuncToJson,
		FuncConvertDuration,
		FuncParseDate,
		FuncFormatEpoch,
		FuncMkdir,
		FuncBaseName,
		FuncDirName,
		FuncJoinPaths,
		FuncSeedRandom,
		FuncRand,
		FuncRandInt,
		FuncReplace,
		FuncMatches,
		FuncPick,
		FuncPickKv,
		FuncPickFromResource,
		FuncMultipick,
		FuncSplit,
		FuncSplitLines,
		FuncRange,
		FuncColorize,
		{
			Name: FUNC_LEN,
			Execute: func(f FuncInvocation) RadValue {
				coll := f.GetArg("_val")
				switch v := coll.Val.(type) {
				case RadString:
					return f.Return(v.Len())
				case *RadList:
					return f.Return(v.Len())
				case *RadMap:
					return f.Return(v.Len())
				default:
					bugIncorrectTypes(FUNC_LEN)
					panic(UNREACHABLE)
				}
			},
		},
		{
			Name: FUNC_SORT,
			Execute: func(f FuncInvocation) RadValue {
				reverse := f.GetBool("reverse")
				primary := f.GetArg("_primary")
				others := f.GetList("_others")

				switch coerced := primary.Val.(type) {
				case RadString:
					if others.Len() > 0 {
						return f.ReturnErrf(rl.ErrGenericRuntime, "Can only parallel sort lists.")
					}
					runes := []rune(coerced.Plain())
					if reverse {
						sort.Slice(runes, func(i, j int) bool { return runes[i] > runes[j] })
					} else {
						sort.Slice(runes, func(i, j int) bool { return runes[i] < runes[j] })
					}
					return f.Return(string(runes))

				case *RadList:
					n := coerced.Len()
					dir := Asc
					if reverse {
						dir = Desc
					}

					if others.Len() == 0 {
						sortedVals, _ := sortListParallel(f.i, f.callNode, coerced, dir)
						out := NewRadList()
						for _, v := range sortedVals {
							out.Append(v)
						}
						return f.Return(out)
					}

					// validate and collect the parallel lists
					otherLists := make([]*RadList, others.Len())
					for i, otherVal := range others.Values {
						lst, ok := otherVal.Val.(*RadList)
						if !ok || lst.Len() != n {
							return f.ReturnErrf(rl.ErrGenericRuntime,
								"Input lists were not the same length: %d vs %d", n, lst.Len())
						}
						otherLists[i] = lst
					}

					// sort primary and get the index permutation
					_, idxs := sortListParallel(f.i, f.callNode, coerced, dir)

					// rebuild the primary in sorted order
					sortedPrimary := NewRadList()
					for _, orig := range idxs {
						sortedPrimary.Append(coerced.Values[orig])
					}

					// rebuild each parallel list in lock-step
					sortedOthers := make([]RadValue, len(otherLists))
					for k, lst := range otherLists {
						newLst := NewRadList()
						for _, orig := range idxs {
							newLst.Append(lst.Values[orig])
						}
						sortedOthers[k] = newRadValueList(newLst)
					}

					// if there are parallels, return [primary, …others] as one RadList tuple
					tuple := NewRadList()
					tuple.Append(newRadValueList(sortedPrimary))
					for _, v := range sortedOthers {
						tuple.Append(v)
					}
					return f.Return(tuple)

				default:
					bugIncorrectTypes(FUNC_SORT)
					panic(UNREACHABLE)
				}
			},
		},
		{
			Name: FUNC_NOW,
			Execute: func(f FuncInvocation) RadValue {
				tz := f.GetStr("tz").Plain()
				var location *time.Location
				if tz == "local" {
					location = RClock.Local()
				} else {
					var err error
					location, err = time.LoadLocation(tz)
					if err != nil {
						errMsg := fmt.Sprintf("Invalid time zone '%s'", tz)
						return f.Return(NewErrorStr(errMsg).SetCode(rl.ErrInvalidTimeZone))
					}
				}

				nowMap := NewTimeMap(RClock.Now().In(location))
				return f.Return(nowMap)
			},
		},
		{
			Name: FUNC_PARSE_EPOCH,
			Execute: func(f FuncInvocation) RadValue {
				epochArg := f.GetArg("_epoch")
				tz := f.GetStr("tz").Plain()
				unit := f.GetStr("unit").Plain()

				var isFloat bool
				var epochInt int64
				var fracPart float64
				var isNegative bool

				switch epochArg.Type() {
				case rl.RadIntT:
					epochInt = epochArg.RequireInt(f.i, f.callNode)
					isNegative = epochInt < 0
				case rl.RadFloatT:
					isFloat = true
					epochFloat := epochArg.RequireFloatAllowingInt(f.i, f.callNode)
					isNegative = epochFloat < 0
					epochInt = int64(epochFloat)
					fracPart = epochFloat - float64(epochInt)
				default:
					bugIncorrectTypes(FUNC_PARSE_EPOCH)
				}

				absEpoch := epochInt
				absFracPart := fracPart
				if isNegative {
					absEpoch = -absEpoch
					absFracPart = -absFracPart
				}

				second, nanoSecond, fracMultiplier, errVal := resolveEpochUnit(f, FUNC_PARSE_EPOCH, absEpoch, unit)
				if errVal != nil {
					return *errVal
				}

				if isFloat {
					nanoSecond += int64(math.Round(absFracPart * fracMultiplier))
				}

				if isNegative {
					second = -second
					nanoSecond = -nanoSecond
				}

				location, errVal := resolveTimeLocation(f, tz)
				if errVal != nil {
					return *errVal
				}

				goTime := time.Unix(second, nanoSecond).In(location)
				timeMap := NewTimeMap(goTime)
				return f.Return(timeMap)
			},
		},
		{
			Name: FUNC_TYPE_OF,
			Execute: func(f FuncInvocation) RadValue {
				return f.Return(NewRadString(TypeAsString(f.GetArg("_var"))))
			},
		},
		{
			Name: FUNC_JOIN,
			Execute: func(f FuncInvocation) RadValue {
				list := f.GetList("_list")
				sep := f.GetStr("sep").Plain()
				prefix := f.GetStr("prefix").Plain()
				suffix := f.GetStr("suffix").Plain()
				return f.Return(list.Join(sep, prefix, suffix))
			},
		},
		{
			Name: FUNC_UPPER,
			Execute: func(f FuncInvocation) RadValue {
				return f.Return(f.GetStr("_val").Upper())
			},
		},
		{
			Name: FUNC_LOWER,
			Execute: func(f FuncInvocation) RadValue {
				return f.Return(f.GetStr("_val").Lower())
			},
		},
		{
			Name: FUNC_STARTS_WITH,
			Execute: func(f FuncInvocation) RadValue {
				val := f.GetStr("_val")
				start := f.GetStr("_start")
				return f.Return(strings.HasPrefix(val.Plain(), start.Plain()))
			},
		},
		{
			Name: FUNC_ENDS_WITH,
			Execute: func(f FuncInvocation) RadValue {
				val := f.GetStr("_val")
				end := f.GetStr("_end")
				return f.Return(strings.HasSuffix(val.Plain(), end.Plain()))
			},
		},
		{
			Name: FUNC_KEYS,
			Execute: func(f FuncInvocation) RadValue {
				return f.Return(f.GetMap("_map").Keys())
			},
		},
		{
			Name: FUNC_VALUES,
			Execute: func(f FuncInvocation) RadValue {
				return f.Return(f.GetMap("_map").Values())
			},
		},
		{
			Name: FUNC_TRUNCATE,
			Execute: func(f FuncInvocation) RadValue {
				str := f.GetStr("_str")
				maxLen := f.GetInt("_len")

				// Minimum length depends on ellipsis: "…" (1 char) vs "..." (3 chars)
				minLen := int64(1)
				if !com.TerminalIsUtf8 {
					minLen = 3
				}
				if maxLen < minLen {
					return f.ReturnErrf(rl.ErrNumInvalidRange, "Requires at least %d, got %d", minLen, maxLen)
				}

				strLen := str.Len()
				if maxLen >= strLen {
					return f.Return(str)
				}

				newStr := str.Plain() // todo should maintain attributes
				newStr = com.Truncate(newStr, maxLen)

				return f.Return(newStr)
			},
		},
		{
			Name: FUNC_UNIQUE,
			Execute: func(f FuncInvocation) RadValue {
				output := NewRadList()

				seen := make(map[string]struct{})
				list := f.GetList("_list")
				for _, item := range list.Values {
					key := ToPrintable(item) // todo not a solid approach
					if _, exists := seen[key]; !exists {
						seen[key] = struct{}{}
						output.Append(item)
					}
				}

				return f.Return(output)
			},
		},
		{
			Name: FUNC_INDEX_OF,
			Execute: func(f FuncInvocation) RadValue {
				subject := f.GetArg("_subject")
				target := f.GetArg("_target")
				n := f.GetInt("n")
				start := f.GetInt("start")

				switch v := subject.Val.(type) {
				case RadString:
					targetStr := target.RequireStr(f.i, f.callNode)
					return f.Return(findStringOccurrence(v.Plain(), targetStr.Plain(), int(n), int(start)))
				case *RadList:
					return f.Return(findListOccurrence(v, target, int(n), int(start)))
				default:
					bugIncorrectTypes(FUNC_INDEX_OF)
					panic(UNREACHABLE)
				}
			},
		},
		{
			Name: FUNC_CONFIRM,
			Execute: func(f FuncInvocation) RadValue {
				prompt := f.GetStr("prompt").Plain()

				// Checked here rather than inside RConfirm: that seam is shared
				// with the shell-command gate and carries no call position, so
				// each caller has to look up its own answer.
				if answer, outcome := takeReply(f.callNode); outcome != prompts.NoReply {
					if outcome != prompts.Answered {
						return f.Return(unansweredPromptErr(f.callNode, outcome, fmt.Sprintf("The confirm %q", prompt)))
					}
					return f.Return(answer.Bool)
				}

				response, err := RConfirm("", prompt)
				if err != nil {
					// Cancel (Esc/Ctrl-C) and not-a-TTY both surface here as errors.
					if errors.Is(err, radish.ErrNotInteractive) {
						return f.Return(unansweredPromptErr(f.callNode, prompts.NoReply, fmt.Sprintf("The confirm %q", prompt)))
					}
					return f.ReturnErrf(rl.ErrUserInput, "Error reading input: %v", err)
				}

				return f.Return(response)
			},
		},
		{
			Name: FUNC_PARSE_JSON,
			Execute: func(f FuncInvocation) RadValue {
				out, err := TryConvertJsonToNativeTypes(f.i, f.callNode, f.GetStr("_str").Plain())
				if err != nil {
					return f.ReturnErrf(rl.ErrParseJson, "Error parsing JSON: %v", err)
				}
				return f.Return(out)
			},
		},
		{
			Name: FUNC_PARSE_INT,
			Execute: func(f FuncInvocation) RadValue {
				str := f.GetStr("_str").Plain()
				parsed, err := rts.ParseInt(str)

				if err == nil {
					return f.Return(parsed)
				} else {
					errMsg := fmt.Sprintf("%s() failed to parse %q", FUNC_PARSE_INT, str)
					return f.Return(NewErrorStr(errMsg).SetCode(rl.ErrParseIntFailed))
				}
			},
		},
		{
			Name: FUNC_PARSE_FLOAT,
			Execute: func(f FuncInvocation) RadValue {
				str := f.GetStr("_str").Plain()
				parsed, err := rts.ParseFloat(str)

				if err == nil {
					return f.Return(parsed)
				} else {
					errMsg := fmt.Sprintf("%s() failed to parse %q", FUNC_PARSE_FLOAT, str)
					return f.Return(NewErrorStr(errMsg).SetCode(rl.ErrParseFloatFailed))
				}
			},
		},
		{
			Name: FUNC_ABS,
			Execute: func(f FuncInvocation) RadValue {
				switch coerced := f.GetArg("_num").Val.(type) {
				case int64:
					return f.Return(AbsInt(coerced))
				case float64:
					return f.Return(AbsFloat(coerced))
				default:
					bugIncorrectTypes(FUNC_ABS)
					panic(UNREACHABLE)
				}
			},
		},
		{
			Name: FUNC_POW,
			Execute: func(f FuncInvocation) RadValue {
				base := f.GetFloat("_base")
				exponent := f.GetFloat("_exponent")
				result := math.Pow(base, exponent)
				return f.Return(result)
			},
		},
		{
			Name: FUNC_ERROR,
			Execute: func(f FuncInvocation) RadValue {
				err := f.GetStr("_msg")
				return f.Return(NewError(err))
			},
		},
		{
			Name: FUNC_INPUT,
			Execute: func(f FuncInvocation) RadValue {
				prompt := f.GetStr("prompt").Plain()
				hint := f.GetStr("hint").Plain()
				default_ := f.GetStr("default").Plain()
				secret := f.GetBool("secret")

				if answer, outcome := takeReply(f.callNode); outcome != prompts.NoReply {
					if outcome != prompts.Answered {
						return f.Return(unansweredPromptErr(f.callNode, outcome, fmt.Sprintf("The input %q", prompt)))
					}
					// Checked here as well as up front: the static walk only sees
					// `secret=true` written literally, so a computed one would
					// otherwise take a password straight off the command line.
					if secret {
						return f.Return(secretNeedsTerminalErr(prompt))
					}
					// Empty takes the default, exactly as submitting an empty
					// field at a terminal does. An answer should produce what
					// the person would have produced, not a second behavior.
					if answer.Text == "" {
						return f.Return(NewRadString(default_))
					}
					return f.Return(NewRadString(answer.Text))
				}

				response, err := InputText(prompt, hint, default_, secret)
				if err != nil {
					if errors.Is(err, radish.ErrNotInteractive) {
						if secret {
							return f.Return(secretNeedsTerminalErr(prompt))
						}
						return f.Return(unansweredPromptErr(f.callNode, prompts.NoReply, fmt.Sprintf("The input %q", prompt)))
					}
					return f.ReturnErrf(rl.ErrUserInput, "Error reading input: %v", err)
				}
				return f.Return(response)
			},
		},
		{
			Name: FUNC_GET_PATH,
			Execute: func(f FuncInvocation) RadValue {
				path := f.GetStr("_path").Plain()

				radMap := NewRadMap()
				radMap.SetPrimitiveBool(constExists, false)

				// todo os. calls should be abstracted away for testing
				absPath := com.ToAbsolutePath(path)
				RP.RadDebugf("Abs path: '%s'", absPath)

				radMap.SetPrimitiveStr(constFullPath, NormalizePath(absPath))

				stat, err1 := os.Stat(absPath)
				if err1 == nil {
					radMap.SetPrimitiveStr(constBaseName, stat.Name())
					radMap.SetPrimitiveStr(constPermissions, stat.Mode().Perm().String())
					fileType := lo.Ternary(stat.IsDir(), constDir, constFile)
					radMap.SetPrimitiveStr(constType, fileType)
					if fileType == constFile {
						radMap.SetPrimitiveInt64(constSizeBytes, stat.Size())
					}
					radMap.SetPrimitiveInt64(constModifiedMillis, stat.ModTime().UnixMilli())
					if atimeMillis, ok := getAccessTimeMillis(stat); ok {
						radMap.SetPrimitiveInt64(constAccessedMillis, atimeMillis)
					}
					radMap.SetPrimitiveBool(constExists, true)
				}

				return f.Return(radMap)
			},
		},
		{
			Name: FUNC_GET_ENV,
			Execute: func(f FuncInvocation) RadValue {
				envVar := f.GetStr("_var").Plain()
				envValue := os.Getenv(envVar)
				return f.Return(envValue)
			},
		},
		{
			Name: FUNC_SET_ENV,
			Execute: func(f FuncInvocation) RadValue {
				name := f.GetStr("_var").Plain()
				if err := validateEnvVarName(f, name); err != nil {
					return f.Return(err)
				}
				if err := os.Setenv(name, f.GetStr("_value").Plain()); err != nil {
					return f.ReturnErrf(rl.ErrGenericRuntime, "Failed to set environment variable %q: %v", name, err)
				}
				return f.Return()
			},
		},
		{
			Name: FUNC_UNSET_ENV,
			Execute: func(f FuncInvocation) RadValue {
				name := f.GetStr("_var").Plain()
				if err := validateEnvVarName(f, name); err != nil {
					return f.Return(err)
				}
				if err := os.Unsetenv(name); err != nil {
					return f.ReturnErrf(rl.ErrGenericRuntime, "Failed to unset environment variable %q: %v", name, err)
				}
				return f.Return()
			},
		},
		{
			Name: FUNC_GET_PID,
			Execute: func(f FuncInvocation) RadValue {
				return f.Return(int64(os.Getpid()))
			},
		},
		{
			Name: FUNC_GET_OS,
			Execute: func(f FuncInvocation) RadValue {
				return f.Return(com.OSName())
			},
		},
		{
			Name: FUNC_FIND_PATHS,
			// todo: filtering by name, file type
			//  potentially allow `include_root`
			Execute: func(f FuncInvocation) RadValue {
				path := f.GetStr("_path").Plain()
				depth := f.GetInt("depth")

				relativeMode := f.GetStr("relative").Plain()

				switch relativeMode {
				case constTarget, constCwd, constAbsolute:
					// no-op, valid values
				default:
					return f.ReturnErrf(rl.ErrBugTypeCheck, "Invalid target mode %q. Allowed: %v",
						relativeMode, []string{constTarget, constCwd, constAbsolute})
				}

				absTarget, err := filepath.Abs(com.ExpandTilde(path)) // todo should be abstracted away for testing
				if err != nil {
					return f.ReturnErrf(rl.ErrGenericRuntime, "Error resolving absolute path for target: %v", err)
				}

				list := NewRadList()
				err = filepath.WalkDir(absTarget, func(currPath string, d os.DirEntry, err error) error {
					if err != nil {
						return err
					}

					pathRelativeToTarget, err := filepath.Rel(absTarget, currPath)
					if err != nil {
						return err
					}

					if pathRelativeToTarget == "." {
						// don't include root
						return nil
					}

					if depth >= 0 && int64(strings.Count(pathRelativeToTarget, string(os.PathSeparator))) >= depth {
						if d.IsDir() {
							return filepath.SkipDir
						}
						return nil
					}

					var formattedPath string
					switch relativeMode {
					case constTarget:
						formattedPath = pathRelativeToTarget
					case constCwd:
						cwd, err := os.Getwd() // todo should be abstracted away for testing
						if err != nil {
							return err
						}
						relToCwd, err := filepath.Rel(cwd, currPath)
						if err != nil {
							return err
						}
						formattedPath = relToCwd
					case constAbsolute:
						absPath, err := filepath.Abs(currPath)
						if err != nil {
							return err
						}
						formattedPath = absPath
					default:
						panic(fmt.Sprintf("Bug! Invalid target mode %q, should've been caught earlier.", relativeMode))
					}
					list.Append(newRadValueStr(NormalizePath(formattedPath)))
					return nil
				})

				if err != nil {
					return f.ReturnErrf(rl.ErrFileWalk, "Error walking directory: %v", err)
				}

				return f.Return(list)
			},
		},
		{
			// todo should offer args like find_paths
			Name: FUNC_DELETE_PATH,
			Execute: func(f FuncInvocation) RadValue {
				path := com.ExpandTilde(f.GetStr("_path").Plain())
				deleted := false

				if _, err := os.Stat(path); err == nil {
					// The path exists, so attempt to delete it.
					err = os.RemoveAll(path)
					deleted = err == nil
				}

				return f.Return(deleted)
			},
		},
		{
			// todo should support counting matches in a list as well
			Name: FUNC_COUNT,
			Execute: func(f FuncInvocation) RadValue {
				outer := f.GetStr("_str").Plain()
				inner := f.GetStr("_substr").Plain()

				count := strings.Count(outer, inner)
				return f.Return(count)
			},
		},
		{
			Name: FUNC_ZIP,
			Execute: func(f FuncInvocation) RadValue {
				strict := f.GetBool("strict")
				fill := f.GetArg(namedArgFill)
				fillSet := f.IsNamedArgSet(namedArgFill)

				if strict && fillSet {
					return f.ReturnErrf(rl.ErrMutualExclArgs, "Cannot enable 'strict' with 'fill' specified")
				}

				lists := f.GetList("_lists")
				if lists.LenInt() == 0 {
					return f.Return(NewRadList())
				}

				length := int64(-1)
				for _, subList := range lists.Values {
					list := subList.RequireList(f.i, f.callNode)
					if length == -1 {
						length = list.Len()
					} else if length != list.Len() {
						if strict {
							return f.ReturnErrf(rl.ErrZipStrict,
								"Strict mode enabled: all lists must have the same length, but got %d and %d", length, list.Len())
						}
						if !fillSet {
							length = com.Int64Min(length, list.Len())
						} else {
							length = com.Int64Max(length, list.Len())
						}
					}
				}

				out := NewRadList()

				for idx := int64(0); idx < length; idx++ {
					listAtIdx := NewRadList()
					out.Append(newRadValueList(listAtIdx))
					for _, subListVal := range lists.Values {
						subList := subListVal.RequireList(f.i, f.callNode)

						if idx < subList.Len() {
							listAtIdx.Append(subList.IndexAt(f.i, f.callNode, idx))
						} else {
							// logically: this should only happen if fill is provided
							listAtIdx.Append(fill)
						}
					}
				}

				return f.Return(out)
			},
		},
		{
			Name: FUNC_STR,
			Execute: func(f FuncInvocation) RadValue {
				asStr := ToPrintableQuoteStr(f.GetArg("_var"), false)
				return f.Return(asStr)
			},
		},
		{
			Name: FUNC_INT,
			Execute: func(f FuncInvocation) RadValue {
				arg := f.GetArg("_var")

				switch coerced := arg.Val.(type) {
				case int64:
					return f.Return(coerced)
				case float64:
					if math.IsInf(coerced, 0) {
						return f.ReturnErrf(rl.ErrCast, "Cannot cast %v to int", coerced)
					}
					if math.IsNaN(coerced) {
						return f.ReturnErrf(rl.ErrCast, "Cannot cast NaN to int")
					}
					return f.Return(int64(coerced))
				case bool:
					if coerced {
						return f.Return(int64(1))
					} else {
						return f.Return(int64(0))
					}
				case RadString:
					return f.ReturnErrf(
						rl.ErrCast,
						"Cannot cast string to int. Did you mean to use '%s' to parse the given string?",
						FUNC_PARSE_INT)
				default:
					return f.ReturnErrf(rl.ErrCast, "Cannot cast %q to int", arg.Type().AsString())
				}
			},
		},
		{
			Name: FUNC_FLOAT,
			Execute: func(f FuncInvocation) RadValue {
				arg := f.GetArg("_var")

				switch coerced := arg.Val.(type) {
				case int64:
					return f.Return(float64(coerced))
				case float64:
					return f.Return(coerced)
				case bool:
					if coerced {
						return f.Return(float64(1))
					} else {
						return f.Return(float64(0))
					}
				case RadString:
					return f.ReturnErrf(
						rl.ErrCast,
						"Cannot cast string to float. Did you mean to use '%s' to parse the given string?",
						FUNC_PARSE_FLOAT)
				default:
					return f.ReturnErrf(rl.ErrCast, "Cannot cast %q to float", arg.Type().AsString())
				}
			},
		},
		{
			Name: FUNC_SUM,
			Execute: func(f FuncInvocation) RadValue {
				list := f.GetList("_nums")

				sum := 0.0
				// Ints are also summed separately because float64 can't hold every int64
				// exactly. Overflow wraps, like int `+`.
				var intSum int64
				allInts := true
				for idx, item := range list.Values {
					if i, isInt := item.Val.(int64); isInt {
						intSum += i
					} else {
						allInts = false
					}
					num, ok := item.TryGetFloatAllowingInt()
					if !ok {
						return f.ReturnErrf(
							rl.ErrBugTypeCheck,
							"Requires a list of numbers, got %q at index %d",
							TypeAsString(item),
							idx)
					}
					sum += num
				}

				if allInts {
					return f.Return(intSum)
				}
				return f.Return(sum)
			},
		},
		{
			Name: FUNC_TRIM,
			Execute: func(f FuncInvocation) RadValue {
				return runTrim(f, func(str RadString, chars string) RadString {
					return str.Trim(chars)
				})
			},
		},
		{
			Name: FUNC_TRIM_PREFIX,
			Execute: func(f FuncInvocation) RadValue {
				subject := f.GetStr("_subject")
				prefix := f.GetStr("_prefix").Plain()
				return f.Return(subject.TrimPrefix(prefix))
			},
		},
		{
			Name: FUNC_TRIM_SUFFIX,
			Execute: func(f FuncInvocation) RadValue {
				subject := f.GetStr("_subject")
				suffix := f.GetStr("_suffix").Plain()
				return f.Return(subject.TrimSuffix(suffix))
			},
		},
		{
			Name: FUNC_TRIM_LEFT,
			Execute: func(f FuncInvocation) RadValue {
				return runTrim(f, func(str RadString, chars string) RadString {
					return str.TrimLeft(chars)
				})
			},
		},
		{
			Name: FUNC_TRIM_RIGHT,
			Execute: func(f FuncInvocation) RadValue {
				return runTrim(f, func(str RadString, chars string) RadString {
					return str.TrimRight(chars)
				})
			},
		},
		{
			// todo potential additional named args
			//   - encoding="utf-8", # Or null for raw bytes
			//   - start             # Byte offset start
			//   - length            # Number of bytes to read
			//   - head              # First N bytes
			//   - tail              # Last N bytes
			Name: FUNC_READ_FILE,
			Execute: func(f FuncInvocation) RadValue {
				path := com.ExpandTilde(f.GetStr("_path").Plain())
				mode := f.GetStr("mode").Plain()

				data, err := os.ReadFile(path)
				if err == nil {
					resultMap := NewRadMap()
					resultMap.SetPrimitiveInt64(constSizeBytes, int64(len(data)))

					switch strings.ToLower(mode) {
					case constText:
						resultMap.SetPrimitiveStr(constContent, string(data))
					case constBytes:
						byteList := NewRadList()
						for _, b := range data {
							byteList.Append(newRadValueInt64(int64(b)))
						}
						resultMap.SetPrimitiveList(constContent, byteList)
					default:
						return f.ReturnErrf(
							rl.ErrBugTypeCheck,
							"Bug! Invalid mode %q in %s; expected %q or %q",
							mode,
							FUNC_READ_FILE,
							constText,
							constBytes)
					}
					return f.Return(resultMap)
				} else if os.IsNotExist(err) {
					return f.Return(NewErrorStr(err.Error()).SetCode(rl.ErrFileNoExist))
				} else if os.IsPermission(err) {
					return f.Return(NewErrorStr(err.Error()).SetCode(rl.ErrFileNoPermission))
				} else {
					return f.Return(NewErrorStr(err.Error()).SetCode(rl.ErrFileRead))
				}
			},
		},
		{
			Name: FUNC_WRITE_FILE,
			Execute: func(f FuncInvocation) RadValue {
				path := com.ExpandTilde(f.GetStr("_path").Plain())
				content := f.GetStr("_content").Plain()
				appendFlag := f.GetBool("append")

				data := []byte(content)
				var err error
				var bytesWritten int

				if appendFlag {
					// Open the file in append mode (create if it doesn't exist).
					file, fileErr := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
					if fileErr != nil {
						err = fileErr
					} else {
						defer file.Close()
						bytesWritten, err = file.Write(data)
					}
				} else {
					// Overwrite the file (or create it if it doesn't exist).
					err = os.WriteFile(path, data, 0644)
					if err == nil {
						bytesWritten = len(data)
					}
				}

				if err == nil {
					resultMap := NewRadMap()
					resultMap.SetPrimitiveInt64(constBytesWritten, int64(bytesWritten))
					resultMap.SetPrimitiveStr(constPath, NormalizePath(path))
					return f.Return(resultMap)
				} else if os.IsNotExist(err) {
					return f.Return(NewErrorStr(err.Error()).SetCode(rl.ErrFileNoExist))
				} else if os.IsPermission(err) {
					return f.Return(NewErrorStr(err.Error()).SetCode(rl.ErrFileNoPermission))
				} else {
					return f.Return(NewErrorStr(err.Error()).SetCode(rl.ErrFileWrite))
				}
			},
		},
		{
			Name: FUNC_READ_STDIN,
			Execute: func(f FuncInvocation) RadValue {
				// Check if stdin has content (is piped)
				if !RIo.StdIn.HasContent() {
					return f.Return(RAD_NULL_VAL)
				}

				// Read all stdin content
				data, err := io.ReadAll(RIo.StdIn)
				if err != nil {
					return f.Return(NewErrorStrf("Failed to read from stdin: %v", err).SetCode(rl.ErrStdinRead))
				}

				return f.Return(string(data))
			},
		},
		{
			Name: FUNC_HAS_STDIN,
			Execute: func(f FuncInvocation) RadValue {
				return f.Return(RIo.StdIn.HasContent())
			},
		},
		{
			Name: FUNC_ROUND,
			Execute: func(f FuncInvocation) RadValue {
				precision := f.GetInt("_decimals")
				if precision < 0 {
					return f.ReturnErrf(rl.ErrNumInvalidRange, "Precision must be non-negative, got %d", precision)
				}

				if i, isInt := f.GetArg("_num").Val.(int64); isInt && precision == 0 {
					return f.Return(i)
				}

				num := f.GetFloat("_num")
				if precision == 0 {
					return f.Return(int64(math.Round(num)))
				}

				factor := math.Pow10(int(precision))
				rounded := math.Round(num*factor) / factor
				return f.Return(rounded)
			},
		},
		{
			Name: FUNC_CEIL,
			Execute: func(f FuncInvocation) RadValue {
				if i, isInt := f.GetArg("_num").Val.(int64); isInt {
					return f.Return(i)
				}
				num := f.GetFloat("_num")
				return f.Return(int64(math.Ceil(num)))
			},
		},
		{
			Name: FUNC_FLOOR,
			Execute: func(f FuncInvocation) RadValue {
				if i, isInt := f.GetArg("_num").Val.(int64); isInt {
					return f.Return(i)
				}
				num := f.GetFloat("_num")
				return f.Return(int64(math.Floor(num)))
			},
		},
		{
			Name: FUNC_MIN,
			Execute: func(f FuncInvocation) RadValue {
				nums, allInts, errVal := extractMinMaxNums(f, FUNC_MIN)
				if errVal != nil {
					return *errVal
				}

				if allInts {
					minVal := nums[0].Val.(int64)
					for _, val := range nums[1:] {
						minVal = min(minVal, val.Val.(int64))
					}
					return f.Return(minVal)
				}

				minVal := math.MaxFloat64
				for _, val := range nums {
					minVal = math.Min(minVal, val.RequireFloatAllowingInt(f.i, f.callNode))
				}
				return f.Return(minVal)
			},
		},
		{
			Name: FUNC_MAX,
			Execute: func(f FuncInvocation) RadValue {
				nums, allInts, errVal := extractMinMaxNums(f, FUNC_MAX)
				if errVal != nil {
					return *errVal
				}

				if allInts {
					maxVal := nums[0].Val.(int64)
					for _, val := range nums[1:] {
						maxVal = max(maxVal, val.Val.(int64))
					}
					return f.Return(maxVal)
				}

				maxVal := -math.MaxFloat64
				for _, val := range nums {
					maxVal = math.Max(maxVal, val.RequireFloatAllowingInt(f.i, f.callNode))
				}
				return f.Return(maxVal)
			},
		},
		{
			Name: FUNC_CLAMP,
			Execute: func(f FuncInvocation) RadValue {
				valArg := f.GetArg("val")
				minArg := f.GetArg("min")
				maxArg := f.GetArg("max")

				valInt, valIsInt := valArg.Val.(int64)
				minInt, minIsInt := minArg.Val.(int64)
				maxInt, maxIsInt := maxArg.Val.(int64)
				if valIsInt && minIsInt && maxIsInt {
					if minInt > maxInt {
						return f.ReturnErrf(rl.ErrArgsContradict, "min must be <= max, got %d and %d", minInt, maxInt)
					}
					return f.Return(min(max(valInt, minInt), maxInt))
				}

				valNum := valArg.RequireFloatAllowingInt(f.i, f.callNode)
				minNum := minArg.RequireFloatAllowingInt(f.i, f.callNode)
				maxNum := maxArg.RequireFloatAllowingInt(f.i, f.callNode)

				if minNum > maxNum {
					return f.ReturnErrf(rl.ErrArgsContradict, "min must be <= max, got %f and %f", minNum, maxNum)
				}

				return f.Return(math.Min(math.Max(valNum, minNum), maxNum))
			},
		},
		{
			Name: FUNC_REVERSE,
			Execute: func(f FuncInvocation) RadValue {
				val := f.GetArg("_val")
				switch v := val.Val.(type) {
				case RadString:
					return f.Return(v.Reverse())
				case *RadList:
					return f.Return(v.Reverse())
				default:
					bugIncorrectTypes(FUNC_REVERSE)
					panic(UNREACHABLE)
				}
			},
		},
		{
			Name: FUNC_IS_DEFINED,
			Execute: func(f FuncInvocation) RadValue {
				name := f.GetStr("_var").Plain()
				val, ok := f.i.env.GetVar(name)
				if !ok {
					return f.Return(false)
				}
				return f.Return(val.Type() != rl.RadNullT)
			},
		},
		{
			Name: FUNC_HYPERLINK,
			Execute: func(f FuncInvocation) RadValue {
				text := f.GetArg("_val")
				link := f.GetStr("_link")
				switch coerced := text.Val.(type) {
				case RadString:
					return f.Return(coerced.Hyperlink(link))
				default:
					s := NewRadString(ToPrintable(text))
					s.SetSegmentsHyperlink(link)
					return f.Return(s)
				}
			},
		},
		{
			Name: FUNC_UUID_V4,
			Execute: func(f FuncInvocation) RadValue {
				id, _ := uuid.NewRandom()
				return f.Return(id.String())
			},
		},
		{
			Name: FUNC_UUID_V7,
			Execute: func(f FuncInvocation) RadValue {
				id, _ := uuid.NewV7()
				return f.Return(id.String())
			},
		},
		{
			Name: FUNC_GEN_FID,
			Execute: func(f FuncInvocation) RadValue {
				// defaults
				config := fid.NewConfig().
					WithTickSize(fid.Millisecond).
					WithNumRandomChars(6).
					WithAlphabet(fid.Base62Alphabet)

				alphabet := f.GetArg("alphabet")
				if !alphabet.IsNull() {
					config = config.WithAlphabet(alphabet.RequireStr(f.i, f.callNode).Plain())
				}

				tickSizeMs := f.GetArg("tick_size_ms")
				if !tickSizeMs.IsNull() {
					tickSize := tickSizeMs.RequireInt(f.i, f.callNode)
					config = config.WithTickSize(time.Duration(tickSize) * time.Millisecond)
				}

				numRandomCharsArg := f.GetArg("num_random_chars")
				if !numRandomCharsArg.IsNull() {
					numRandomChars := numRandomCharsArg.RequireInt(f.i, f.callNode)
					if numRandomChars < 0 {
						return f.ReturnErrf(
							rl.ErrNumInvalidRange,
							"Number of random chars must be non-negative, got %d",
							numRandomChars)
					}
					config = config.WithNumRandomChars(int(numRandomChars))
				}

				generator, err := fid.NewGenerator(config)
				if err != nil {
					return f.ReturnErrf(rl.ErrFid, "Error creating FID generator: %v", err)
				}

				id, err := generator.Generate()
				if err != nil {
					return f.ReturnErrf(rl.ErrFid, "Error generating FID: %v", err)
				}

				return f.Return(id)
			},
		},
		{
			Name: FUNC_GET_RAD_HOME,
			Execute: func(f FuncInvocation) RadValue {
				radHome := RadHomeInst.HomeDir
				return f.Return(NormalizePath(radHome))
			},
		},
		{
			Name: FUNC_GET_STASH_PATH,
			Execute: func(f FuncInvocation) RadValue {
				stashPath := RadHomeInst.GetStash()
				if stashPath == nil {
					return f.Return(errNoStashId(f.callNode))
				}

				subPath := f.GetStr("_sub_path").Plain()
				path := filepath.Join(*stashPath, subPath)

				return f.Return(NormalizePath(path))
			},
		},
		{
			Name: FUNC_LOAD_STATE,
			Execute: func(f FuncInvocation) RadValue {
				state, _, err := RadHomeInst.LoadState(f.i, f.callNode)
				if err != nil {
					return f.Return(err)
				}
				state.RequireMap(f.i, f.callNode)
				return f.Return(state)
			},
		},
		{
			Name: FUNC_SAVE_STATE,
			Execute: func(f FuncInvocation) RadValue {
				err := RadHomeInst.SaveState(f.i, f.callNode, f.GetArg("_state"))
				if err != nil {
					return f.Return(err)
				}
				return f.Return()
			},
		},
		{
			Name: FUNC_LOAD_STASH_FILE,
			Execute: func(f FuncInvocation) RadValue {
				pathStr := f.GetStr("_path").Plain()
				def := f.GetStr("_default").Plain()

				path, err := RadHomeInst.GetStashSub(pathStr, f.callNode)
				if err != nil {
					return f.Return(err)
				}

				output := NewRadMap()
				output.SetPrimitiveStr(constFullPath, NormalizePath(path))

				if !com.FileExists(path) {
					err := com.CreateFilePathAndWriteString(path, def)
					if err != nil {
						errMsg := fmt.Sprintf("Failed to create file %q: %v", path, err)
						return f.Return(NewErrorStr(errMsg).SetCode(rl.ErrFileWrite))
					}

					output.SetPrimitiveStr(constContent, def)
					output.SetPrimitiveBool(constCreated, true)
					return f.Return(output) // signal not existed
				}

				loadResult := com.LoadFile(path)
				if loadResult.Error != nil {
					errMsg := fmt.Sprintf("Error loading file %q: %v", path, loadResult.Error)
					return f.Return(NewErrorStr(errMsg).SetCode(rl.ErrFileRead))
				}

				output.SetPrimitiveStr(constContent, loadResult.Content)
				output.SetPrimitiveBool(constCreated, false)
				return f.Return(output) // signal existed
			},
		},
		{
			Name: FUNC_WRITE_STASH_FILE,
			Execute: func(f FuncInvocation) RadValue {
				pathStr := f.GetStr("_path").Plain()
				content := f.GetStr("_content").Plain()

				path, err1 := RadHomeInst.GetStashSub(pathStr, f.callNode)
				if err1 != nil {
					return f.Return(err1)
				}

				err := com.CreateFilePathAndWriteString(path, content)
				if err != nil {
					errMsg := fmt.Sprintf("Error writing stash file %q: %v", path, err)
					return f.Return(NewErrorStr(errMsg).SetCode(rl.ErrFileWrite))
				}

				return f.Return()
			},
		},
		{
			Name: FUNC_HASH,
			Execute: func(f FuncInvocation) RadValue {
				content := f.GetStr("_val").Plain()
				algo := f.GetStr("algo").Plain()

				var digest string
				switch algo {
				case constSha1:
					sum := sha1.Sum([]byte(content))
					digest = hex.EncodeToString(sum[:])
				case constSha256:
					sum := sha256.Sum256([]byte(content))
					digest = hex.EncodeToString(sum[:])
				case constSha512:
					sum := sha512.Sum512([]byte(content))
					digest = hex.EncodeToString(sum[:])
				case constMd5:
					sum := md5.Sum([]byte(content))
					digest = hex.EncodeToString(sum[:])
				default:
					errMsg := fmt.Sprintf("Unsupported hash algorithm %q; supported: %s, %s, %s, %s",
						algo, constSha1, constSha256, constSha512, constMd5)
					return f.Return(NewErrorStr(errMsg).SetCode(rl.ErrInvalidArgType))
				}
				return f.Return(newRadValueStr(digest))
			},
		},
		{
			Name: FUNC_ENCODE_BASE64,
			Execute: func(f FuncInvocation) RadValue {
				content := f.GetStr("_content").Plain()
				urlSafe := f.GetBool("url_safe")
				padding := f.GetBool("padding")

				encoder := base64.StdEncoding
				if urlSafe {
					encoder = base64.URLEncoding
				}
				if !padding {
					encoder = encoder.WithPadding(base64.NoPadding)
				}

				encoded := encoder.EncodeToString([]byte(content))
				return f.Return(newRadValueStr(encoded))
			},
		},
		{
			Name: FUNC_URL_ENCODE,
			Execute: func(f FuncInvocation) RadValue {
				return f.Return(newRadValueStr(safeQueryEscape(f.GetStr("_s").Plain())))
			},
		},
		{
			Name: FUNC_DECODE_BASE64,
			Execute: func(f FuncInvocation) RadValue {
				content := f.GetStr("_content").Plain()
				urlSafe := f.GetBool("url_safe")
				padding := f.GetBool("padding")

				encoder := base64.StdEncoding
				if urlSafe {
					encoder = base64.URLEncoding
				}
				if !padding {
					encoder = encoder.WithPadding(base64.NoPadding)
				}

				decodedBytes, err := encoder.DecodeString(content)
				if err != nil {
					return f.ReturnErrf(rl.ErrDecode, "Error decoding base64: %v", err)
				}
				decoded := string(decodedBytes)
				return f.Return(newRadValueStr(decoded))
			},
		},
		{
			Name: FUNC_ENCODE_BASE16,
			Execute: func(f FuncInvocation) RadValue {
				content := f.GetStr("_content").Plain()
				encoded := hex.EncodeToString([]byte(content))
				return f.Return(newRadValueStr(encoded))
			},
		},
		{
			Name: FUNC_DECODE_BASE16,
			Execute: func(f FuncInvocation) RadValue {
				content := f.GetStr("_content").Plain()
				decodedBytes, err := hex.DecodeString(content)
				if err != nil {
					return f.ReturnErrf(rl.ErrDecode, "Error decoding base16: %v", err)
				}
				decoded := string(decodedBytes)
				return f.Return(newRadValueStr(decoded))
			},
		},
		{
			Name: FUNC_MAP,
			Execute: func(f FuncInvocation) RadValue {
				coll := f.GetArg("_coll")
				fn := f.GetFn("_fn")

				switch coerced := coll.Val.(type) {
				case *RadList:
					outputList := NewRadList()
					for _, val := range coerced.Values {
						invocation := NewFnInvocation(
							f.i,
							f.callNode,
							fn.Name(),
							NewPosArgs(NewPosArg(f.callNode, val)),
							NO_NAMED_ARGS_INPUT,
							fn.IsBuiltIn(),
						)
						out := fn.Execute(invocation)
						outputList.Append(out)
					}
					return f.Return(outputList)
				case *RadMap:
					outputList := NewRadList()
					coerced.Range(func(key, value RadValue) bool {
						invocation := NewFnInvocation(
							f.i,
							f.callNode,
							fn.Name(),
							NewPosArgs(NewPosArg(f.callNode, key), NewPosArg(f.callNode, value)),
							NO_NAMED_ARGS_INPUT,
							fn.IsBuiltIn(),
						)
						out := fn.Execute(invocation)
						outputList.Append(out)
						return true // signal to keep going
					})
					return f.Return(outputList)
				default:
					panic(fmt.Sprintf("Bug! Expected either list or map %s", coll.Type().AsString()))
				}
			},
		},
		{
			Name: FUNC_FILTER,
			Execute: func(f FuncInvocation) RadValue {
				coll := f.GetArg("_coll")
				fn := f.GetFn("_fn")

				switch coerced := coll.Val.(type) {
				case *RadList:
					outputList := NewRadList()
					for _, val := range coerced.Values {
						invocation := NewFnInvocation(
							f.i,
							f.callNode,
							fn.Name(),
							NewPosArgs(NewPosArg(f.callNode, val)),
							NO_NAMED_ARGS_INPUT,
							fn.IsBuiltIn(),
						)
						out := fn.Execute(invocation)
						if out.RequireBool(f.i, f.callNode) {
							outputList.Append(val)
						}
					}
					return f.Return(outputList)

				case *RadMap:
					outputMap := NewRadMap()
					coerced.Range(func(key, value RadValue) bool {
						invocation := NewFnInvocation(
							f.i,
							f.callNode,
							fn.Name(),
							NewPosArgs(NewPosArg(f.callNode, key), NewPosArg(f.callNode, value)),
							NO_NAMED_ARGS_INPUT,
							fn.IsBuiltIn(),
						)
						out := fn.Execute(invocation)
						if out.RequireBool(f.i, f.callNode) {
							outputMap.Set(key, value)
						}
						return true
					})
					return f.Return(outputMap)

				default:
					panic(fmt.Sprintf("Bug! Expected either list or map %s", coll.Type().AsString()))
				}
			},
		},
		{
			Name: FUNC_FLAT_MAP,
			Execute: func(f FuncInvocation) RadValue {
				coll := f.GetArg("_coll")
				fnArg := f.GetArg("_fn")

				outputList := NewRadList()

				switch coerced := coll.Val.(type) {
				case *RadList:
					if fnArg.IsNull() {
						for i, val := range coerced.Values {
							list, ok := val.TryGetList()
							if !ok {
								return f.ReturnErrf(rl.ErrGenericRuntime,
									"%s requires all elements to be lists, but element at index %d is %s",
									FUNC_FLAT_MAP, i, val.Type().AsString())
							}
							for _, elem := range list.Values {
								outputList.Append(elem)
							}
						}
					} else {
						fn := fnArg.RequireFn(f.i, f.callNode)
						for i, val := range coerced.Values {
							invocation := NewFnInvocation(
								f.i,
								f.callNode,
								fn.Name(),
								NewPosArgs(NewPosArg(f.callNode, val)),
								NO_NAMED_ARGS_INPUT,
								fn.IsBuiltIn(),
							)
							out := fn.Execute(invocation)
							list, ok := out.TryGetList()
							if !ok {
								return f.ReturnErrf(rl.ErrGenericRuntime,
									"%s function must return a list, but returned %s for element at index %d",
									FUNC_FLAT_MAP, out.Type().AsString(), i)
							}
							for _, elem := range list.Values {
								outputList.Append(elem)
							}
						}
					}
					return f.Return(outputList)

				case *RadMap:
					if fnArg.IsNull() {
						return f.ReturnErrf(rl.ErrGenericRuntime,
							"%s on maps requires a function argument", FUNC_FLAT_MAP)
					}
					fn := fnArg.RequireFn(f.i, f.callNode)
					var err RadValue
					var hasErr bool
					coerced.Range(func(key, value RadValue) bool {
						invocation := NewFnInvocation(
							f.i,
							f.callNode,
							fn.Name(),
							NewPosArgs(NewPosArg(f.callNode, key), NewPosArg(f.callNode, value)),
							NO_NAMED_ARGS_INPUT,
							fn.IsBuiltIn(),
						)
						out := fn.Execute(invocation)
						list, ok := out.TryGetList()
						if !ok {
							err = f.ReturnErrf(rl.ErrGenericRuntime,
								"%s function must return a list, but returned %s for key %v",
								FUNC_FLAT_MAP, out.Type().AsString(), key.Val)
							hasErr = true
							return false // stop iteration
						}
						for _, elem := range list.Values {
							outputList.Append(elem)
						}
						return true
					})
					if hasErr {
						return err
					}
					return f.Return(outputList)

				default:
					panic(fmt.Sprintf("Bug! Expected either list or map %s", coll.Type().AsString()))
				}
			},
		},
		{
			Name: FUNC_LOAD,
			Execute: func(f FuncInvocation) RadValue {
				coll := f.GetArg("_map")
				key := f.GetArg("_key")
				loaderFn := f.GetFn("_loader")

				// parse named args
				reload := f.GetBool("reload")
				overrideVal := f.GetArg(namedArgOverride)

				if !overrideVal.IsNull() && reload {
					return f.ReturnErrf(rl.ErrMutualExclArgs,
						"Cannot provide values for both %q and %q", namedArgReload, namedArgOverride)
				}

				switch m := coll.Val.(type) {
				case *RadMap:
					// override wins
					if !overrideVal.IsNull() {
						m.Set(key, overrideVal)
						return f.Return(overrideVal)
					}

					// helper to call loader
					runLoader := func() RadValue {
						inv := NewFnInvocation(
							f.i, f.callNode,
							loaderFn.Name(),
							NewPosArgs(),
							NO_NAMED_ARGS_INPUT,
							loaderFn.IsBuiltIn(),
						)
						return loaderFn.Execute(inv)
					}

					// forced reload
					if reload {
						v := runLoader()
						m.Set(key, v)
						return f.Return(v)
					}

					// existing?
					if existing, ok := m.Get(key); ok {
						return f.Return(existing)
					}

					// load new
					v := runLoader()
					m.Set(key, v)
					return f.Return(v)

				default:
					panic(fmt.Sprintf("Bug! Expected map but got %s", coll.Type().AsString()))
				}
			},
		},
		{
			Name: FUNC_COLOR_RGB,
			Execute: func(f FuncInvocation) RadValue {
				valArg := f.GetArg("_val")

				red := f.GetInt("red")
				green := f.GetInt("green")
				blue := f.GetInt("blue")

				for _, color := range []int64{red, green, blue} {
					if color < 0 || color > 255 {
						return f.ReturnErrf(rl.ErrNumInvalidRange, "RGB values must be [0, 255]; got %d", color)
					}
				}

				switch coerced := valArg.Val.(type) {
				case RadString:
					str := coerced.DeepCopy()
					str.SetRgb64(red, green, blue)
					return f.Return(str)
				default:
					str := NewRadString(ToPrintable(valArg))
					str.SetRgb64(red, green, blue)
					return f.Return(str)
				}
			},
		},
		{
			Name: FUNC_GET_ARGS,
			Execute: func(f FuncInvocation) RadValue {
				// When a rad script is invoked, os.Args will look like:
				// [ "rad", "./script.rl", "arg1", "arg2" ]
				// Users will not expect or want the initial "rad", so we cut that out.
				args := os.Args[1:]
				return f.Return(args)
			},
		},
	}

	functions = append(functions, createTextAttrFunctions()...)
	functions = append(functions, createHttpFunctions()...)

	FunctionsByName = make(map[string]BuiltInFunc)
	for _, f := range functions {
		sig := rts.GetSignature(f.Name)
		if sig == nil {
			panic("Bug! Function " + f.Name + " does not have a signature defined")
		}
		f.Signature = sig
		FunctionsByName[f.Name] = f
	}
}

func createTextAttrFunctions() []BuiltInFunc {
	attrStrs := lo.Values(attrEnumToStrings)
	funcs := make([]BuiltInFunc, len(attrStrs))
	for idx, attrStr := range attrStrs {
		funcs[idx] = BuiltInFunc{
			Name: attrStr,
			Execute: func(f FuncInvocation) RadValue {
				attr := AttrFromString(f.i, f.callNode, attrStr)
				switch coerced := f.GetArg("_item").Val.(type) {
				case RadString:
					return f.Return(coerced.CopyWithAttr(attr))
				default:
					s := NewRadString(ToPrintable(coerced))
					s.SetAttr(attr)
					return f.Return(s)
				}
			},
		}
	}
	return funcs
}

func createHttpFunctions() []BuiltInFunc {
	httpFuncs := []string{
		FUNC_HTTP_GET,
		FUNC_HTTP_POST,
		FUNC_HTTP_PUT,
		FUNC_HTTP_PATCH,
		FUNC_HTTP_DELETE,
		FUNC_HTTP_HEAD,
		FUNC_HTTP_OPTIONS,
		FUNC_HTTP_TRACE,
		FUNC_HTTP_CONNECT,
	}

	funcs := make([]BuiltInFunc, len(httpFuncs))
	for idx, httpFunc := range httpFuncs {
		// todo handle exceptions?
		//   - auth?
		//   - generic http for other/all methods?
		funcs[idx] = BuiltInFunc{
			Name: httpFunc,
			Execute: func(f FuncInvocation) RadValue {
				url := f.GetStr("url").Plain()
				method := httpMethodFromFuncName(httpFunc)

				headers := make(map[string][]string)

				headersArg := f.GetArg(namedArgHeaders)
				if !headersArg.IsNull() {
					headerMap := headersArg.RequireMap(f.i, f.callNode)
					keys := headerMap.Keys()
					for _, key := range keys {
						value, _ := headerMap.Get(key)
						keyStr := key.RequireStr(f.i, f.callNode).Plain()
						switch coercedV := value.Val.(type) {
						case RadString:
							headers[keyStr] = []string{coercedV.Plain()}
						case *RadList:
							headers[keyStr] = coercedV.AsActualStringList(f.i, f.callNode)
						}
					}
				}

				queryArg := f.GetArg(namedArgQuery)
				if !queryArg.IsNull() {
					params, err := httpQueryParams(f, queryArg.RequireMap(f.i, f.callNode))
					if err != nil {
						return f.Return(err)
					}
					url = appendQueryParams(url, params)
				}

				var body *string
				bodyArg := f.GetArg(namedArgBody)
				jsonArg := f.GetArg(namedArgJson)

				// Check for mutually exclusive parameters
				if !bodyArg.IsNull() && !jsonArg.IsNull() {
					return f.ReturnErrf(rl.ErrMutualExclArgs, "Cannot specify both 'body' and 'json' parameters")
				}

				if !bodyArg.IsNull() {
					// Use body as-is (raw string)
					bodyStr := ToPrintableQuoteStr(bodyArg.Val, false)
					body = &bodyStr
				} else if !jsonArg.IsNull() {
					bodyStr := JsonToString(RadToJsonType(f.i, f.callNode, jsonArg))
					body = &bodyStr

					if !hasHeader(headers, "Content-Type") {
						headers["Content-Type"] = []string{"application/json"}
					}
				}

				var timeout time.Duration
				timeoutArg := f.GetArg(namedArgTimeout)
				if !timeoutArg.IsNull() {
					var ok bool
					timeout, ok = durationFromRadValue(timeoutArg)
					if !ok {
						return f.ReturnErrf(rl.ErrParseDuration, "Invalid timeout %q", ToPrintableQuoteStr(timeoutArg.Val, false))
					}
					if timeout <= 0 {
						return f.ReturnErrf(rl.ErrNumInvalidRange, "Timeout must be positive, got %s", ToPrintableQuoteStr(timeoutArg.Val, true))
					}
				}

				insecure := f.GetBool(namedArgInsecure)

				reqDef := NewRequestDef(method, url, headers, body)
				reqDef.Insecure = insecure
				reqDef.Timeout = timeout
				response := RReq.Request(f.i.signals.Ctx(), reqDef)
				radMap := response.ToRadMap(f.i, f.callNode)
				return f.Return(radMap)
			},
		}
	}
	return funcs
}

func httpMethodFromFuncName(httpFunc string) string {
	switch httpFunc {
	case FUNC_HTTP_GET:
		return "GET"
	case FUNC_HTTP_POST:
		return "POST"
	case FUNC_HTTP_PUT:
		return "PUT"
	case FUNC_HTTP_PATCH:
		return "PATCH"
	case FUNC_HTTP_DELETE:
		return "DELETE"
	case FUNC_HTTP_HEAD:
		return "HEAD"
	case FUNC_HTTP_OPTIONS:
		return "OPTIONS"
	case FUNC_HTTP_TRACE:
		return "TRACE"
	case FUNC_HTTP_CONNECT:
		return "CONNECT"
	default:
		panic(fmt.Sprintf("Bug! Unknown HTTP function: %q", httpFunc))
	}
}

func runTrim(f FuncInvocation, trimFunc func(str RadString, chars string) RadString) RadValue {
	subject := f.GetStr("_subject")
	chars := f.GetStr("_chars").Plain()

	subject = trimFunc(subject, chars)
	return f.Return(subject)
}

// extractMinMaxNums extracts the numbers from min/max variadic arguments.
// Supports two calling patterns:
// - Single list argument: min([1, 2, 3]) - iterates over the list's elements
// - Multiple number arguments: min(1, 2, 3) - uses each argument as a number
// Returns the validated numbers (int or float), whether all of them are ints, and any error.
func extractMinMaxNums(f FuncInvocation, funcName string) ([]RadValue, bool, *RadValue) {
	args := f.GetList("_nums")

	if args.Len() == 0 {
		errVal := f.ReturnErrf(rl.ErrEmptyList, "Cannot find %s of empty list", funcName)
		return nil, false, &errVal
	}

	// Check for single-list-argument mode: min([1, 2, 3])
	if args.LenInt() == 1 {
		if innerList, ok := args.Values[0].Val.(*RadList); ok {
			if innerList.Len() == 0 {
				errVal := f.ReturnErrf(rl.ErrEmptyList, "Cannot find %s of empty list", funcName)
				return nil, false, &errVal
			}
			nums := make([]RadValue, 0, innerList.LenInt())
			allInts := true
			for idx, item := range innerList.Values {
				if _, isInt := item.Val.(int64); !isInt {
					allInts = false
				}
				_, ok := item.TryGetFloatAllowingInt()
				if !ok {
					errVal := f.ReturnErrf(
						rl.ErrBugTypeCheck,
						"%s() requires a list of numbers, got %q at index %d",
						funcName, TypeAsString(item), idx)
					return nil, false, &errVal
				}
				nums = append(nums, item)
			}
			return nums, allInts, nil
		}
	}

	// Multiple arguments mode: min(1, 2, 3)
	// Each argument must be a number (not a list)
	nums := make([]RadValue, 0, args.LenInt())
	allInts := true
	for idx, item := range args.Values {
		// Check if any argument is a list (error: should use single-list mode)
		if _, isList := item.Val.(*RadList); isList {
			errVal := f.ReturnErrf(
				rl.ErrBugTypeCheck,
				"%s() with multiple arguments requires numbers, not lists. Use %s([...]) for a single list",
				funcName, funcName)
			return nil, false, &errVal
		}
		if _, isInt := item.Val.(int64); !isInt {
			allInts = false
		}
		_, ok := item.TryGetFloatAllowingInt()
		if !ok {
			errVal := f.ReturnErrf(
				rl.ErrBugTypeCheck,
				"%s() requires numbers, got %q at argument %d",
				funcName, TypeAsString(item), idx+1)
			return nil, false, &errVal
		}
		nums = append(nums, item)
	}
	return nums, allInts, nil
}

func bugIncorrectTypes(funcName string) {
	panic(fmt.Sprintf("Bug! Switch cases should line up with %q definition", funcName))
}

// findStringOccurrence finds the n-th occurrence of target in s starting from start.
// All positions are rune-based (not byte-based) for consistency with Rad's string model.
// Non-overlapping matches. Returns nil if not found or target is empty.
func findStringOccurrence(s, target string, n, start int) any {
	if target == "" {
		return nil
	}

	sRunes := []rune(s)
	tRunes := []rune(target)

	if start < 0 {
		start = 0
	}
	if start > len(sRunes) {
		return nil
	}

	var positions []int
	for i := start; i <= len(sRunes)-len(tRunes); i++ {
		match := true
		for j := range tRunes {
			if sRunes[i+j] != tRunes[j] {
				match = false
				break
			}
		}
		if match {
			positions = append(positions, i)
			i += len(tRunes) - 1 // non-overlapping: skip past match
		}
	}

	return nthFromPositions(positions, n)
}

// findListOccurrence finds the n-th occurrence of target in list starting from start.
func findListOccurrence(list *RadList, target RadValue, n, start int) any {
	if start < 0 {
		start = 0
	}
	if start >= list.LenInt() {
		return nil
	}

	var positions []int
	for idx := start; idx < list.LenInt(); idx++ {
		if list.Values[idx].Equals(target) {
			positions = append(positions, idx)
		}
	}

	return nthFromPositions(positions, n)
}

// nthFromPositions returns the n-th element from a positions slice.
// n >= 0: forward (0=first), n < 0: backward (-1=last).
// Returns nil if out of range.
func nthFromPositions(positions []int, n int) any {
	if len(positions) == 0 {
		return nil
	}
	if n >= 0 {
		if n < len(positions) {
			return int64(positions[n])
		}
		return nil
	}
	idx := len(positions) + n
	if idx < 0 {
		return nil
	}
	return int64(positions[idx])
}

// hasHeader matches names case-insensitively, as HTTP does: the requester adds
// each map entry as its own header, so "content-type" next to "Content-Type"
// would send two.
func hasHeader(headers map[string][]string, name string) bool {
	for key := range headers {
		if strings.EqualFold(key, name) {
			return true
		}
	}
	return false
}

// httpQueryParams flattens a query map into ordered key/value pairs; a list
// value repeats its key, the usual convention for multi-valued parameters.
func httpQueryParams(f FuncInvocation, query *RadMap) ([][2]string, *RadError) {
	var params [][2]string
	for _, key := range query.Keys() {
		value, _ := query.Get(key)
		keyStr, ok := queryValueString(key)
		if !ok {
			return nil, NewErrorStrf(
				"Query key must be a str, int, float, or bool, got %s",
				TypeAsString(key.Val)).SetCode(rl.ErrInvalidArgType).SetSpan(nodeSpanPtr(f.callNode))
		}
		values := []RadValue{value}
		if list, ok := value.Val.(*RadList); ok {
			values = list.Values
		}
		for _, v := range values {
			str, ok := queryValueString(v)
			if !ok {
				return nil, NewErrorStrf(
					"Query value for key %q must be a str, int, float, bool, or a list of them, got %s",
					keyStr, TypeAsString(v.Val)).SetCode(rl.ErrInvalidArgType).SetSpan(nodeSpanPtr(f.callNode))
			}
			params = append(params, [2]string{keyStr, str})
		}
	}
	return params, nil
}

func queryValueString(v RadValue) (string, bool) {
	switch coerced := v.Val.(type) {
	case RadString:
		return coerced.Plain(), true
	case int64, float64, bool:
		return ToPrintableQuoteStr(coerced, false), true
	default:
		return "", false
	}
}

// validateEnvVarName rejects names no environment can hold. os.Setenv refuses
// them with a bare "invalid argument" while os.Unsetenv silently accepts them,
// so both functions check here and give the same message.
func validateEnvVarName(f FuncInvocation, name string) *RadError {
	if name == "" || strings.ContainsAny(name, "=\x00") {
		return NewErrorStrf("Invalid environment variable name %q", name).
			SetCode(rl.ErrGenericRuntime).SetSpan(nodeSpanPtr(f.callNode))
	}
	return nil
}
