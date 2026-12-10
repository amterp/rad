package testing

// Tolerance describes the diagnostics we allow (or require) for a single
// doc snippet. The default for any snippet not in docSnippetTolerances is
// "must produce zero diagnostics of any severity".
//
// Snippets are identified by "<relative-path-from-repo-root>#<8-hex-content-hash>"
// e.g. "docs-web/docs/guide/error-handling.md#a1b2c3d4". The hash changes
// whenever the snippet body changes, which orphans any matching tolerance
// entry and forces re-review on the next run.
type Tolerance struct {
	// Skip bypasses the check entirely. Use for fragments / pseudo-code
	// that can't stand alone.
	Skip bool

	// MaxSeverity allows diagnostics with severity at or below this level
	// (case-insensitive: "hint" | "warning" | "info" | "error"). Empty means
	// no severity-based tolerance.
	//
	// Severity ordering (from rts/check/structs.go): Hint < Warning < Info < Error.
	MaxSeverity string

	// ExpectedCodes is a strict set of RAD codes (e.g. "RAD30001") that
	// MUST appear in the snippet's diagnostics. Any diagnostic with a code
	// outside this set fails (subject to MaxSeverity). Missing expected
	// codes also fail.
	ExpectedCodes []string

	// Reason is mandatory: a human-readable note explaining why this
	// entry exists. Test fails if an entry has Reason == "".
	Reason string
}

// globallyToleratedCodes are advisory diagnostics accepted in ANY doc
// snippet, without a per-snippet entry. RAD30011 (unhandled fallible
// call) is a pervasive teaching-style hint: docs and examples call
// parse_int / read_file / etc. terse by design, to keep the focus on
// the feature being shown rather than on error scaffolding. Pinning it
// per-snippet would add dozens of no-signal entries. It's a Hint and
// never gates execution, so tolerating it globally hides no real error
// - the snippets still run.
var globallyToleratedCodes = map[string]bool{
	"RAD30011": true,
}

// docSnippetTolerances maps snippet IDs to their accepted diagnostic profile.
// Add entries via copy-paste from the test failure output - each failure
// prints a ready-to-paste stub.
//
// Most entries fall into a few categories:
//
//   - error_docs/Nxxxx.md "demo" snippets: the doc teaches a specific code by
//     showing a snippet that fires it. ExpectedCodes pins the code so a
//     language change that shifts what fires turns into a test failure
//     instead of silent drift.
//
//   - docs-web/docs/reference/syntax.md fragments: small illustrative bits
//     that reference placeholder helpers / variables. Pinned to current
//     diagnostic shape; language drift surfaces here too.
//
//   - Mid-rework files: Skip with a tracking note (rare).
var docSnippetTolerances = map[string]Tolerance{
	// ---- core/error_docs/* -----------------------------------------
	// Each error_docs/Nxxxx.md teaches a specific code by demonstrating
	// a snippet that fires it. The tolerance pins the code(s) that
	// legitimately fire in the demo.

	"core/error_docs/10001.md#8bc4fce1": {
		ExpectedCodes: []string{"RAD10009"},
		Reason:        "demo: `x + 1 = 6` - assigning to an expression. Parser fires generic RAD10009 (rather than the more-specific RAD10001) for this shape.",
	},
	"core/error_docs/10002.md#3b209c28": {
		ExpectedCodes: []string{"RAD10002"},
		Reason:        "demo: missing-colon after if; the wrong half has to fire RAD10002.",
	},
	"core/error_docs/10008.md#075bba28": {
		ExpectedCodes: []string{"RAD10008"},
		Reason:        "demo: `args = 5` shadowing the args keyword.",
	},
	"core/error_docs/10018.md#9b45f920": {
		ExpectedCodes: []string{"RAD10018"},
		Reason:        "demo: missing indent after if-block header.",
	},
	"core/error_docs/10020.md#7ba6caed": {
		ExpectedCodes: []string{"RAD10020", "RAD20028"},
		Reason:        "demo: unterminated string literal. RAD10020 is the specific diagnostic; RAD20028 cascades on the words after the bad quote (Hello, world) which the parser re-interprets as identifiers.",
	},
	"core/error_docs/10021.md#09688585": {
		ExpectedCodes: []string{"RAD10009"},
		Reason:        "demo: `result = 5 3` - the parser fires generic RAD10009 ('unexpected 5') rather than a specific code for adjacent literals.",
	},
	"core/error_docs/10022.md#7ff5b919": {
		ExpectedCodes: []string{"RAD10009"},
		Reason:        "demo: orphan `else:` clause. Parser fires generic RAD10009.",
	},
	"core/error_docs/10023.md#5ded8d5f": {
		ExpectedCodes: []string{"RAD10023"},
		Reason:        "demo: `#` used as a comment starter; the doc teaches RAD10023 by firing it.",
	},
	"core/error_docs/20028.md#6ae30c2a": {
		ExpectedCodes: []string{"RAD20028"},
		Reason:        "demo: scope leak - `config` defined inside setup() isn't visible after.",
	},
	"core/error_docs/20030.md#63c4f300": {
		ExpectedCodes: []string{"RAD20030"},
		Reason:        "demo: break outside a loop. (The old incidental RAD30002 on `i > 5` is gone now that comparisons decompose a numeric `float|int` union.)",
	},
	"core/error_docs/20031.md#34cd8497": {
		ExpectedCodes: []string{"RAD20031"},
		Reason:        "demo: continue outside a loop. (Old incidental RAD30002 gone now that numeric-union comparisons type-check.)",
	},
	"core/error_docs/30002.md#f81555f7": {
		ExpectedCodes: []string{"RAD30002"},
		Reason:        "demo: `str + int` invalid operand types.",
	},
	"core/error_docs/30005.md#a96e6aa0": {
		ExpectedCodes: []string{"RAD10009"},
		Reason:        "demo: `5 = x` / `get_value() = 5`. Parser fires RAD10009 (generic) rather than a specific RAD30005 - the diagnostic name predates the parser-recovery path that would emit a more specific code.",
	},
	"core/error_docs/30006.md#4247599d": {
		ExpectedCodes: []string{"RAD30001"},
		Reason:        "demo: `len(42)` - the static checker reports the type mismatch via RAD30001 (the closest existing code for argument-type wrongness).",
	},
	"core/error_docs/30007.md#50e40b39": {
		ExpectedCodes: []string{"RAD30007"},
		Reason:        "demo: too few + too many arguments to a fn.",
	},
	"core/error_docs/40002.md#18c240a6": {
		ExpectedCodes: []string{"RAD40002"},
		Reason:        "demo: fn definition shadowing an args-block name.",
	},
	"core/error_docs/40004.md#79074c79": {
		ExpectedCodes: []string{"RAD40004"},
		Reason:        "demo: `return` at top level.",
	},
	"core/error_docs/40005.md#1ffddd58": {
		ExpectedCodes: []string{"RAD40005"},
		Reason:        "demo: `yield` at top level (outside a switch-case block).",
	},
	"core/error_docs/40006.md#da5f334e": {
		ExpectedCodes: []string{"RAD10009"},
		Reason:        "demo: `5 = x` and `a + b = 10`. Parser fires generic RAD10009 (same shape as 30005.md).",
	},
	"core/error_docs/40008.md#d08f0b15": {
		ExpectedCodes: []string{"RAD40008"},
		Reason:        "demo: deprecated `request`/`display` block keywords (removed in v0.9).",
	},
	"core/error_docs/40024.md#5ef68089": {
		ExpectedCodes: []string{"RAD40024"},
		Reason:        "demo: an enum constraint on an int list - the mismatch the doc teaches.",
	},
	"docs-web/docs/migrations/v0.12.md#8f8368df": {
		ExpectedCodes: []string{"RAD40016"},
		Reason:        "demo: the v0.11 escaping the migration guide tells you to drop.",
	},
	"docs-web/docs/migrations/v0.12.md#5e4fca5a": {
		ExpectedCodes: []string{"RAD40023"},
		Reason:        "demo: the before/after pair for hand-written quotes around an interpolation; the 'before' half is the point.",
	},
	"docs-web/docs/migrations/v0.12.md#8a043626": {
		ExpectedCodes: []string{"RAD40023"},
		Reason:        "demo: the before/after pair for a quoted literal-plus-value argument; the 'before' half is the point.",
	},
	"docs-web/docs/migrations/v0.12.md#4c4627d7": {
		ExpectedCodes: []string{"RAD40018"},
		Reason:        "migration demo: the before-half of the mixed-naming fix has to warn.",
	},
	"docs-web/docs/migrations/v0.12.md#d0f815b3": {
		ExpectedCodes: []string{"RAD40018"},
		Reason:        "migration demo: the before-half of the discard-then-capture fix has to warn.",
	},
	"docs-web/docs/migrations/v0.12.md#fe0b0657": {
		ExpectedCodes: []string{"RAD40018"},
		Reason:        "migration demo: the before-half of the three-target fix has to warn.",
	},
	"core/error_docs/40018.md#3b498203": {
		ExpectedCodes: []string{"RAD40018"},
		Reason:        "demo: the warning's own wrong-then-right pair; the wrong half has to warn.",
	},
	"core/error_docs/40018.md#70ec2b38": {
		ExpectedCodes: []string{"RAD40018"},
		Reason:        "demo: the wrong-then-right pair for the named-assignment fix.",
	},
	"core/error_docs/40018.md#dbdd1d29": {
		ExpectedCodes: []string{"RAD40018"},
		Reason:        "demo: the wrong-then-right pair for the all-positional fix.",
	},
	"core/error_docs/40018.md#dca64230": {
		ExpectedCodes: []string{"RAD40018"},
		Reason:        "demo: the silent variable swap a v0.11 script gets after the capture reorder.",
	},
	"docs-web/docs/guide/shell-commands.md#f5fd38c8": {
		ExpectedCodes: []string{"RAD40018"},
		Reason:        "demo: the guide's mixed-naming trap, shown precisely because it warns.",
	},
	"docs-web/docs/reference/syntax.md#f70ea90b": {
		ExpectedCodes: []string{"RAD40018"},
		Reason:        "demo: the syntax reference's mixed-naming trap, shown because it warns.",
	},
	"core/error_docs/40016.md#fc33b11a": {
		ExpectedCodes: []string{"RAD40016"},
		Reason:        "demo: the warning's own wrong-then-right pair; the wrong half has to warn.",
	},
	"core/error_docs/40016.md#e038d85b": {
		ExpectedCodes: []string{"RAD40016"},
		Reason:        "demo: the silent-wrong-answer a v0.11 script gets after the literal-default flip.",
	},
	"core/error_docs/40016.md#6d67b289": {
		ExpectedCodes: []string{"RAD40016"},
		Reason:        "demo: the doubled-backslash '\\\\n' a v0.11 script split on; the wrong half has to warn.",
	},
	"core/error_docs/40027.md#c1eb96a0": {
		ExpectedCodes: []string{"RAD40027"},
		Reason:        "demo: the default fails its own regex, the error being documented.",
	},
	"core/error_docs/40028.md#4297f4e6": {
		ExpectedCodes: []string{"RAD40028"},
		Reason:        "demo: a string command run as one interpolation, the warning being documented.",
	},
	"core/error_docs/40029.md#5fd3b918": {
		ExpectedCodes: []string{"RAD40029"},
		Reason:        "demo: the prefix search missing partial=true, the hint being documented.",
	},
	"core/error_docs/40030.md#686661d4": {
		ExpectedCodes: []string{"RAD40030"},
		Reason:        "demo: the pre-v0.7 index-first loop, the error being documented.",
	},
	"core/error_docs/40031.md#a97008e8": {
		ExpectedCodes: []string{"RAD40031"},
		Reason:        "demo: three loop variables over two-value zip rows, the error being documented.",
	},
	"core/error_docs/40009.md#ad4b7b09": {
		ExpectedCodes: []string{"RAD40009"},
		Reason:        "demo: duplicate parameter name in a fn signature.",
	},

	// ---- core/error_docs (command block coherence) ------------------
	// Each of these docs demonstrates the mistake it is about, so it must
	// produce its own code. The RAD20028s are the callbacks the fragments
	// name but do not define - spelling them out would bury the point.
	"core/error_docs/40019.md#a51b206a": {
		ExpectedCodes: []string{"RAD40019", "RAD20028"},
		Reason:        "demonstrates two defaults at one level; callbacks are placeholders.",
	},
	"core/error_docs/40019.md#0a71be65": {
		ExpectedCodes: []string{"RAD20028"},
		Reason:        "the fixed form; callbacks are placeholders.",
	},
	"core/error_docs/40019.md#6c61636d": {
		ExpectedCodes: []string{"RAD20028"},
		Reason:        "shows defaults scoped per namespace; callbacks are placeholders.",
	},
	"core/error_docs/40020.md#99ed1b61": {
		ExpectedCodes: []string{"RAD40020"},
		Reason:        "demonstrates a command with nothing to run.",
	},
	"core/error_docs/40020.md#08643eb7": {
		ExpectedCodes: []string{"RAD20028"},
		Reason:        "the namespace fix; callbacks are placeholders.",
	},
	"core/error_docs/40021.md#33f439f8": {
		ExpectedCodes: []string{"RAD40021", "RAD20028"},
		Reason:        "demonstrates a namespace carrying a callback; callbacks are placeholders.",
	},
	"core/error_docs/40021.md#2891e5b4": {
		ExpectedCodes: []string{"RAD20028"},
		Reason:        "the fixed form; callbacks are placeholders.",
	},
	"core/error_docs/40021.md#c7e01411": {
		ExpectedCodes: []string{"RAD20028"},
		Reason:        "the default-marker alternative; callbacks are placeholders.",
	},
	"core/error_docs/40022.md#0e9c1483": {
		ExpectedCodes: []string{"RAD40022", "RAD20028"},
		Reason:        "demonstrates 'default' on a namespace; callbacks are placeholders.",
	},
	"core/error_docs/40022.md#de2ce1c6": {
		ExpectedCodes: []string{"RAD20028"},
		Reason:        "the fixed form; callbacks are placeholders.",
	},
	"core/error_docs/40010.md#78dda972": {
		ExpectedCodes: []string{"RAD40010"},
		Reason:        "demo: non-exhaustive switch over a closed StrEnum type.",
	},
	"core/error_docs/40011.md#1aacd23b": {
		ExpectedCodes: []string{"RAD40011"},
		Reason:        "demo: re-declaring a name with a type annotation (same type).",
	},
	"core/error_docs/40012.md#6c159694": {
		ExpectedCodes: []string{"RAD40012"},
		Reason:        "demo: duplicate case key (unreachable case).",
	},
	"core/error_docs/40013.md#89ca9213": {
		ExpectedCodes: []string{"RAD40013"},
		Reason:        "demo: case key 'wat' not in the closed enum discriminant ['a', 'b', 'c'].",
	},

	"core/error_docs/40014.md#35566bd3": {
		ExpectedCodes: []string{"RAD40014"},
		Reason:        "demo: typo'd map key 'fjull_path' not in get_path's typed-map return shape.",
	},

	"core/error_docs/40015.md#94f07ed8": {
		ExpectedCodes: []string{"RAD40015"},
		Reason:        "demo: int literal one past the int64 max.",
	},

	"core/error_docs/40017.md#ac15e0b4": {
		ExpectedCodes: []string{"RAD40017"},
		Reason:        "demo: `\"\\d{4}\"`, the regex quantifier that silently interpolates.",
	},

	"core/error_docs/40023.md#1b17eb05": {
		ExpectedCodes: []string{"RAD40023"},
		Reason:        "demo: hand-written quotes around an interpolated value in a shell command.",
	},
	"core/error_docs/40023.md#af0ac874": {
		ExpectedCodes: []string{"RAD40023"},
		Reason:        "demo: the wrong/right pair for a quoted literal-plus-value argument; the wrong half is the point.",
	},

	"docs-web/docs/reference/syntax.md#bbfe1bbd": {
		ExpectedCodes: []string{"RAD10020"},
		Reason:        "demo: an interpolation opening with a same-delimiter string is indistinguishable from a literal brace at end-of-string, so it is not legal; the doc shows the failing form beside the two idiomatic ones.",
	},

	"core/error_docs/20028.md#a34c5fb8": {
		ExpectedCodes: []string{"RAD20028"},
		Reason:        "demo: typo'd identifier ('usernme' vs 'username').",
	},
	"core/error_docs/30001.md#eef6bed7": {
		ExpectedCodes: []string{"RAD30001"},
		Reason:        "demo: `double(x)` where x is `str` but the parameter is `int`. The checker reports as Hint via the general arg-assignability path; ExpectedCodes accepts at any severity.",
	},
	"core/error_docs/30010.md#4da5a819": {
		ExpectedCodes: []string{"RAD30010"},
		Reason:        "demo: assigning a 'str' to a 'int[]' element / 'int' map value. Hint severity by design at the indexed-assign site.",
	},
	"core/error_docs/40007.md#4d5acfcc": {
		ExpectedCodes: []string{"RAD40007"},
		Reason:        "demo: rad-block options ('insecure', 'quiet', 'noprint') used without a source - the warnings are exactly what the doc is teaching.",
	},
	"core/error_docs/40011.md#c8b94541": {
		ExpectedCodes: []string{"RAD40011", "RAD30001"},
		Reason:        "demo: typed re-declaration with a type change. RAD40011 is the headline diagnostic; RAD30001 cascades because 'str = \"hi\"' is also being assigned to the originally-declared 'int' slot.",
	},
	"core/error_docs/40012.md#ebde2ff5": {
		ExpectedCodes: []string{"RAD40012"},
		Reason:        "demo: exact-duplicate `case \"a\":` arms.",
	},

	"docs-web/docs/migrations/v0.12.md#9675c377":     {ExpectedCodes: []string{"RAD40025", "RAD40026"}, Reason: "migration guide: the three pre-v0.12 spellings, shown so a reader can recognize their own code"},
	"docs-web/docs/guide/shell-commands.md#1fbfc51a": {ExpectedCodes: []string{"RAD40025"}, Reason: "guide demo: shows the command-with-no-accessor error the section is explaining"},
	"core/error_docs/40025.md#f3f3b5db":              {ExpectedCodes: []string{"RAD40025"}, Reason: "error_docs demo: shows a command used as a value with no accessor"},
	"core/error_docs/40026.md#72836e4f":              {ExpectedCodes: []string{"RAD40026"}, Reason: "error_docs demo: shows a method on the command instead of its result"},
	"core/error_docs/40026.md#f3a70890":              {ExpectedCodes: []string{"RAD40026"}, Reason: "error_docs demo: shows an accessor name that isn't one of the four"},
	"core/error_docs/40026.md#f515e1ea":              {ExpectedCodes: []string{"RAD40026"}, Reason: "error_docs demo: shows the pre-v0.12 computed-command spelling"},
	"core/error_docs/40026.md#86daec83":              {ExpectedCodes: []string{"RAD20028"}, Reason: "error_docs fix example: `parts` stands in for the reader's own variable"},
	"core/error_docs/40026.md#ca1b628a":              {ExpectedCodes: []string{"RAD20028"}, Reason: "error_docs fix example: `cmds` stands in for the reader's own variable"},
	"core/error_docs/40032.md#5d123f92":              {ExpectedCodes: []string{"RAD40032"}, Reason: "error_docs demo: a typo naming an undeclared arg in an excludes constraint"},
	// ---- docs-web/docs/examples/* ----------------------------------
	// Tutorial pages build up scripts incrementally. Intermediate
	// snippets call into functions defined later, show fragments
	// without surrounding context, or hit known checker false
	// positives in the final form.

	// epoch.md
	"docs-web/docs/examples/epoch.md#12150dae": {
		Skip:   true,
		Reason: "fragment: list-comprehension shown standalone in a !!! tip box, references `tz_to_flag` from the surrounding tutorial.",
	},
	"docs-web/docs/examples/epoch.md#35aa8cbd": {
		Skip:   true,
		Reason: "fragment: for-loop shown standalone to illustrate the verbose form; not meant to be runnable.",
	},
	"docs-web/docs/examples/epoch.md#220b2f53": {
		ExpectedCodes: []string{"RAD20028"},
		Reason:        "intermediate tutorial step: the script calls `parse_time` which the next step then defines. Demonstrates the build-up flow.",
	},
	// #bfc40cea (the helper-fn step) and #5706ef9d (the final-form
	// script + its preview duplicate) no longer need entries. Both
	// carried a RAD30001 false positive from `for tz, _ in
	// tz_to_flag:`, which the checker mistyped by assuming a two-var
	// loop meant a map - so `tz` came out as the inner list rather
	// than its first element, and failed parse_time's `tz: str`
	// provably enough to gate. Multi-var loops now unpack the element
	// across their targets, as the runtime always did.

	// hm.md
	// #4eb5a0f8 (the final-form script + its preview duplicate) no longer
	// needs an entry: load_state() now strips its error arm at the call
	// (Gap 2), so `state` is `map` and the old `error|map` UFCS false
	// positive is gone. The unhandled-fallible hint it now carries is
	// globally tolerated.
	// Intermediate tutorial steps: each shows command blocks whose
	// callback functions are defined in a later step. A named callback
	// is a plain function reference, so a target not yet defined in the
	// snippet is an undefined-identifier error (RAD20028). Which targets
	// are still missing varies by step, so the reasons stay general.
	"docs-web/docs/examples/hm.md#19e0e50a": {
		ExpectedCodes: []string{"RAD20028"},
		Reason:        "intermediate tutorial step: command callbacks defined in later steps are undefined here.",
	},
	"docs-web/docs/examples/hm.md#03e13698": {
		ExpectedCodes: []string{"RAD20028"},
		Reason:        "intermediate tutorial step: command callbacks defined in later steps are undefined here.",
	},
	"docs-web/docs/examples/hm.md#0b53f387": {
		ExpectedCodes: []string{"RAD20028"},
		Reason:        "intermediate tutorial step: command callbacks defined in later steps are undefined here.",
	},
	"docs-web/docs/examples/hm.md#abb66476": {
		ExpectedCodes: []string{"RAD20028"},
		Reason:        "intermediate tutorial step: command callbacks defined in later steps are undefined here.",
	},

	// ---- docs-web/docs/reference/syntax.md -------------------------
	// Syntax reference. Snippets are small illustrative fragments
	// that reference placeholder helpers/values (e.g.
	// some_function_returning_tuple, log_admin_action) or show
	// parameter/call-syntax shapes out of function context.
	// Pinned to the current diagnostic shape so a language change
	// that shifts what these fragments produce shows up as a test
	// failure instead of silent drift.
	//
	// Most entries are RAD20028 alone (placeholder identifier
	// references). The mixed-code entries are parser-fragments where
	// the parser bails with RAD10001/10009/10021 etc.
	"docs-web/docs/reference/syntax.md#02019285": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: placeholder identifier"},
	"docs-web/docs/reference/syntax.md#06decb32": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: switch examples reference placeholder helpers"},
	"docs-web/docs/reference/syntax.md#0e09fee1": {ExpectedCodes: []string{"RAD10021"}, Reason: "syntax-reference fragment: named-parameter declaration shown out of function context"},
	"docs-web/docs/reference/syntax.md#1b5cdde1": {ExpectedCodes: []string{"RAD10001", "RAD10009", "RAD10021", "RAD20028"}, Reason: "syntax-reference fragment: function-parameter syntax, not a runnable call"},
	"docs-web/docs/reference/syntax.md#27f0df7a": {ExpectedCodes: []string{"RAD10009", "RAD10020"}, Reason: "syntax-reference fragment: function-signature shape, not runnable Rad. Lost RAD10021 when $ stopped binding a whole expression - error recovery over these lines got cleaner"},
	"docs-web/docs/reference/syntax.md#2d0ec832": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: references placeholder helper functions"},
	"docs-web/docs/reference/syntax.md#2e1f5722": {ExpectedCodes: []string{"RAD10001", "RAD10002", "RAD10009"}, Reason: "syntax-reference fragment: parser bails on incomplete header"},
	"docs-web/docs/reference/syntax.md#31052d6a": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: references placeholder helper functions"},
	"docs-web/docs/reference/syntax.md#48c8517e": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: references placeholder helper functions"},
	"docs-web/docs/reference/syntax.md#597de36b": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: placeholder identifier"},
	"docs-web/docs/reference/syntax.md#5ee62c26": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: placeholder identifier"},
	"docs-web/docs/reference/syntax.md#62312191": {ExpectedCodes: []string{"RAD10001"}, Reason: "syntax-reference fragment: literal-syntax shape, not a complete statement"},
	"docs-web/docs/reference/syntax.md#6aadf132": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: references placeholder helper functions"},
	"docs-web/docs/reference/syntax.md#6ae643c4": {ExpectedCodes: []string{"RAD10002", "RAD20028"}, Reason: "syntax-reference fragment: incomplete block header + placeholder"},
	"docs-web/docs/reference/syntax.md#6cdc80ea": {ExpectedCodes: []string{"RAD10001"}, Reason: "syntax-reference fragment: literal-syntax shape, not a complete statement"},
	"docs-web/docs/reference/syntax.md#6ff9cb8a": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: placeholder identifier"},
	"docs-web/docs/reference/syntax.md#71772390": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: references placeholder helper functions"},
	"docs-web/docs/reference/syntax.md#740a28b0": {ExpectedCodes: []string{"RAD10001"}, Reason: "syntax-reference fragment: parser bails on incomplete shape"},
	"docs-web/docs/reference/syntax.md#749ba2bc": {ExpectedCodes: []string{"RAD10009", "RAD10021"}, Reason: "syntax-reference fragment: type-annotation shape, not a complete statement"},
	"docs-web/docs/reference/syntax.md#80300185": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: placeholder identifier"},
	"docs-web/docs/reference/syntax.md#85cb197a": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: references placeholder helper functions"},
	"docs-web/docs/reference/syntax.md#8ab053dc": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: references placeholder helper functions"},
	"docs-web/docs/reference/syntax.md#99de3c91": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: references placeholder helper functions"},
	"docs-web/docs/reference/syntax.md#baae5c0f": {ExpectedCodes: []string{"RAD10009", "RAD20028"}, Reason: "syntax-reference fragment: parser bails + placeholder"},
	"docs-web/docs/reference/syntax.md#bc518d1c": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: placeholder identifier"},
	"docs-web/docs/reference/syntax.md#be6fc738": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: references placeholder helper functions"},
	"docs-web/docs/reference/syntax.md#c023cdc8": {ExpectedCodes: []string{"RAD10001"}, Reason: "syntax-reference fragment: literal-syntax shape, not a complete statement"},
	"docs-web/docs/reference/syntax.md#c8b1a340": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: references placeholder helper functions"},
	"docs-web/docs/reference/syntax.md#ce0bdd06": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: command callback to a placeholder helper that isn't defined in the fragment - undefined-identifier error"},
	"docs-web/docs/reference/syntax.md#d0901453": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: placeholder identifier"},
	"docs-web/docs/reference/syntax.md#db1c71cb": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: references placeholder helper functions"},
	"docs-web/docs/reference/syntax.md#dfc6c872": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: placeholder identifier"},
	"docs-web/docs/reference/syntax.md#e2959ba4": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: placeholder identifier"},
	"docs-web/docs/reference/syntax.md#e53e347e": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: references placeholder helper functions"},
	"docs-web/docs/reference/syntax.md#f1256dfc": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: references placeholder helper functions"},
	"docs-web/docs/reference/syntax.md#f1b88483": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: references placeholder helper functions"},
	"docs-web/docs/reference/syntax.md#fcb5249a": {ExpectedCodes: []string{"RAD20028"}, Reason: "syntax-reference fragment: placeholder identifier"},
	"docs-web/docs/reference/syntax.md#fe670c01": {ExpectedCodes: []string{"RAD10001", "RAD10021"}, Reason: "syntax-reference fragment: parameter-declaration shape, not a complete statement"},

	// ---- docs-web/docs/migrations/* --------------------------------
	// Migration guides document syntax changes between versions. The
	// "Before" snippets intentionally show old syntax that no longer
	// parses; the "After" snippets reference placeholder data
	// (`names`, `items`, etc.) for illustration. The point is the
	// shape of the change, not runnable scripts. Skip is appropriate
	// here - drift in these historical guides is unlikely and the
	// guides should remain readable in their original form.

	"docs-web/docs/migrations/v0.7.md#2d7ecdf7": {Skip: true, Reason: "migration guide: before/after example with placeholder data"},
	"docs-web/docs/migrations/v0.7.md#6db1bdca": {Skip: true, Reason: "migration guide: before/after example with placeholder data"},
	"docs-web/docs/migrations/v0.7.md#70359282": {Skip: true, Reason: "migration guide: post-migration example with placeholder data"},
	"docs-web/docs/migrations/v0.7.md#972a32f8": {Skip: true, Reason: "migration guide: field-modifier fragment shown outside its enclosing rad block"},
	"docs-web/docs/migrations/v0.7.md#caeaf4c2": {Skip: true, Reason: "migration guide: pre-migration syntax demonstration"},
	"docs-web/docs/migrations/v0.7.md#e5b4dfb5": {Skip: true, Reason: "migration guide: before/after example with placeholder data"},

	"docs-web/docs/migrations/v0.8.md#03ef8490": {Skip: true, Reason: "migration guide: before/after example"},
	"docs-web/docs/migrations/v0.8.md#1b69685b": {Skip: true, Reason: "migration guide: before/after example"},
	"docs-web/docs/migrations/v0.8.md#605fdb7f": {Skip: true, Reason: "migration guide: before/after example"},
	"docs-web/docs/migrations/v0.8.md#9cb85811": {Skip: true, Reason: "migration guide: before/after example"},
	"docs-web/docs/migrations/v0.8.md#c1e69a91": {Skip: true, Reason: "migration guide: before/after example"},

	"docs-web/docs/migrations/v0.9.md#0a2e075f": {Skip: true, Reason: "migration guide: before/after example"},
	"docs-web/docs/migrations/v0.9.md#103e45ed": {Skip: true, Reason: "migration guide: before/after example"},
	"docs-web/docs/migrations/v0.9.md#1a1b40a1": {Skip: true, Reason: "migration guide: before/after example"},
	"docs-web/docs/migrations/v0.9.md#46d67a51": {Skip: true, Reason: "migration guide: before/after example"},
	"docs-web/docs/migrations/v0.9.md#65133c82": {Skip: true, Reason: "migration guide: before/after example"},
	"docs-web/docs/migrations/v0.9.md#99b3964d": {Skip: true, Reason: "migration guide: before/after example"},
	"docs-web/docs/migrations/v0.9.md#b0cf666d": {Skip: true, Reason: "migration guide: before/after example"},

	// ---- docs-web/docs/guide/basics.md ------------------------------
	"docs-web/docs/guide/basics.md#210039b1": {
		Skip:   true,
		Reason: "guide fragment: illustrating destructuring syntax with placeholder fn calls (get_coordinates/get_dimensions).",
	},
	"docs-web/docs/guide/basics.md#3cc65dff": {
		Skip:   true,
		Reason: "guide fragment: map access shown with placeholder maps from earlier in the doc.",
	},
	"docs-web/docs/guide/basics.md#42184492": {
		Skip:   true,
		Reason: "guide fragment: truthy-check example with placeholder 'my_list'.",
	},
	"docs-web/docs/guide/basics.md#630b78cc": {
		ExpectedCodes: []string{"RAD10001", "RAD10009"},
		Reason:        "intentional demo: 'a++ > 0' / 'b = a++' shown as invalid - the doc is teaching that ++ doesn't return a value.",
	},
	"docs-web/docs/guide/basics.md#79bfcb2e": {
		Skip:   true,
		Reason: "guide fragment: len-check shown with placeholder 'my_list'.",
	},
	"docs-web/docs/guide/basics.md#a4a5a25f": {
		Skip:   true,
		Reason: "guide fragment: list indexing demo with placeholder lists from earlier in the doc.",
	},
	"docs-web/docs/guide/basics.md#c8768f04": {
		Skip:   true,
		Reason: "guide fragment: map dot-access with placeholder maps.",
	},
	"docs-web/docs/guide/basics.md#d307cd5f": {
		Skip:   true,
		Reason: "guide fragment: zip iteration with placeholder lists from earlier in the doc.",
	},

	// ---- docs-web/docs/guide/error-handling.md ----------------------
	// Error-handling guide examples reference placeholder data /
	// functions (age_str, parse_int chains, response objects) to
	// keep the focus on the error-handling pattern, not on building
	// runnable scaffolding around each one.

	"docs-web/docs/guide/error-handling.md#10f68837": {
		Skip:   true,
		Reason: "guide fragment: ?? fallback patterns with placeholder inputs.",
	},
	"docs-web/docs/guide/error-handling.md#61ad72f0": {
		Skip:   true,
		Reason: "guide fragment: catch block with placeholder 'temp_file' / 'delete_path'.",
	},
	"docs-web/docs/guide/error-handling.md#69d3eb50": {
		Skip:   true,
		Reason: "guide fragment: ?? chaining with placeholder 'user' / 'config_path'.",
	},
	"docs-web/docs/guide/error-handling.md#81807434": {
		Skip: true,
		Reason: "guide fragment: guarding a re-raise, continuing the 'relay' / 'stored' " +
			"example the preceding snippet sets up in full.",
	},
	// #82491324 no longer needs an entry: `parse_float(...)` now strips
	// its error arm at the call (Gap 2), so `price` is `float` and the
	// old `float|error * float` RAD30002 hint is gone - the very false
	// positive that hint represented. It now carries the globally-
	// tolerated unhandled-fallible hint instead.
	"docs-web/docs/guide/error-handling.md#8ce3fff7": {
		Skip:   true,
		Reason: "guide fragment: catch-chaining with placeholder 'risky_call' / 'fallback_call'.",
	},
	// #b558bc7f no longer needs an entry: `parse_int(port_str) ?? 8080`
	// now yields `int` because the call strips its error arm before `??`
	// (Gap 2), so the residual-`int|error|int` RAD30001 hint into
	// validate_port is gone. This is exactly the narrowing the old
	// comment wished for.
	"docs-web/docs/guide/error-handling.md#e380902c": {
		Skip:   true,
		Reason: "guide fragment: nested-access with placeholder 'response'.",
	},
	"docs-web/docs/guide/error-handling.md#e534702b": {
		Skip:   true,
		Reason: "guide fragment: catch variants with placeholder inputs.",
	},
	"docs-web/docs/guide/error-handling.md#e905ce4a": {
		Skip:   true,
		Reason: "guide fragment: ?? vs catch comparison with placeholder inputs.",
	},

	// ---- docs-web/docs/guide/functions.md ---------------------------
	"docs-web/docs/guide/functions.md#426da0a8": {
		ExpectedCodes: []string{"RAD20028"},
		Reason:        "intentional demo: calling 'helper()' before its definition - the doc teaches that nested-fn definitions are NOT hoisted.",
	},
	"docs-web/docs/guide/functions.md#8bf15e1a": {
		Skip:   true,
		Reason: "guide fragment: http_post UFCS chain with placeholder 'url'.",
	},
	"docs-web/docs/guide/functions.md#d14f4dfc": {
		Skip:   true,
		Reason: "guide fragment: UFCS chaining demo with placeholder 'text'.",
	},

	// ---- docs-web/docs/guide/rad-blocks.md --------------------------
	// rad-block snippets generally need a URL source and JSON-path
	// declarations to be self-contained. The guide focuses on the
	// rad-block syntax / option shape, so most snippets use a
	// placeholder 'url' (string variable) and reference Name/Age/etc
	// from JSON paths defined in earlier snippets.

	"docs-web/docs/guide/rad-blocks.md#022c66af": {
		ExpectedCodes: []string{"RAD10009", "RAD10020"},
		Reason:        "field-modifier fragment: multi-column modifier shown without enclosing rad block, parser fails.",
	},
	"docs-web/docs/guide/rad-blocks.md#0560b3e1": {
		Skip:   true,
		Reason: "guide fragment: http_get with placeholder 'url' and 'my_headers'.",
	},
	"docs-web/docs/guide/rad-blocks.md#0ad1a299": {
		Skip:   true,
		Reason: "rad-block fragment: placeholder 'url' source.",
	},
	"docs-web/docs/guide/rad-blocks.md#61689672": {
		Skip:   true,
		Reason: "rad-block fragment: args + body shown without complete script context.",
	},
	"docs-web/docs/guide/rad-blocks.md#68d6ee62": {
		Skip:   true,
		Reason: "rad-block fragment: placeholder 'url' source.",
	},
	"docs-web/docs/guide/rad-blocks.md#71667048": {
		Skip:   true,
		Reason: "rad-block fragment: placeholder 'url' source.",
	},
	"docs-web/docs/guide/rad-blocks.md#7c5675fc": {
		Skip:   true,
		Reason: "rad-block fragment: placeholder 'url' source.",
	},
	"docs-web/docs/guide/rad-blocks.md#90e9bfe7": {
		Skip:   true,
		Reason: "rad-block fragment: placeholder 'url' source + field-modifier.",
	},
	"docs-web/docs/guide/rad-blocks.md#a34f9846": {
		Skip:   true,
		Reason: "rad-block fragment: placeholder 'url' source + sort option.",
	},
	"docs-web/docs/guide/rad-blocks.md#a40787d6": {
		ExpectedCodes: []string{"RAD10021"},
		Reason:        "field-modifier fragment: 'Population: / map fn(p) ...' shown outside its enclosing rad block.",
	},
	"docs-web/docs/guide/rad-blocks.md#ad6e335e": {
		ExpectedCodes: []string{"RAD10009", "RAD10021"},
		Reason:        "field-modifier fragment: filter modifier shown outside its enclosing rad block.",
	},
	"docs-web/docs/guide/rad-blocks.md#c16433f2": {
		ExpectedCodes: []string{"RAD10021"},
		Reason:        "field-modifier fragment: map with format spec shown outside its enclosing rad block.",
	},
	"docs-web/docs/guide/rad-blocks.md#ceb89e4a": {
		Skip:   true,
		Reason: "rad-block fragment: placeholder 'url' source + sort option.",
	},
	"docs-web/docs/guide/rad-blocks.md#d868d02e": {
		Skip:   true,
		Reason: "rad-block fragment: placeholder 'url' source + sort desc.",
	},
	"docs-web/docs/guide/rad-blocks.md#e01da3b0": {
		Skip:   true,
		Reason: "rad-block fragment: placeholder 'url' source.",
	},
	"docs-web/docs/guide/rad-blocks.md#e1abf714": {
		ExpectedCodes: []string{"RAD10021"},
		Reason:        "field-modifier fragment: map with ctx shown outside its enclosing rad block.",
	},
	"docs-web/docs/guide/rad-blocks.md#e2cf2fba": {
		Skip:   true,
		Reason: "rad-block fragment: placeholder 'url' source + conditional logic on fields.",
	},
	"docs-web/docs/guide/rad-blocks.md#e86fab3c": {
		Skip:   true,
		Reason: "rad-block fragment: placeholder 'url' source + field-modifier.",
	},
	"docs-web/docs/guide/rad-blocks.md#ed646d32": {
		Skip:   true,
		Reason: "rad-block fragment: placeholder 'url' source + field-modifier.",
	},
	"docs-web/docs/guide/rad-blocks.md#f0668f92": {
		Skip:   true,
		Reason: "rad-block fragment: placeholder 'url' source + multi-field modifier.",
	},

	// ---- docs-web/docs/guide/script-commands.md ---------------------
	// The multi-line-description fragment shows description syntax only, so
	// it has no `calls` and trips the command-coherence check. It used to
	// need a RAD10001 tolerance instead, back when the grammar rejected the
	// shape outright and the parser was the one complaining.
	"docs-web/docs/guide/script-commands.md#3e824696": {
		ExpectedCodes: []string{"RAD40020"},
		Reason:        "guide fragment: shows multi-line descriptions, so it omits 'calls' deliberately.",
	},

	// ---- docs-web/docs/guide/stashes.md -----------------------------
	// load_state() snippets no longer need entries: load_state() strips
	// its error arm at the call (Gap 2) so `state` is `map`, and
	// dynamic-armed unions from untyped map indexing (`dynamic|int + 1`)
	// now get bare-dynamic leniency in operator checks; they carry only
	// the globally-tolerated unhandled-fallible hint.

	// ---- docs-web/docs/guide/type-annotations.md --------------------
	// Type-annotation examples demonstrate function signatures against
	// typed returns. The loop-built-collection cases (`counts = {};
	// counts[k] = 1; return counts`) no longer fire: a bare `list`/`map`
	// now flows into a typed `T[]`/`{K: V}` as the gradual escape hatch.
	// The remaining pins are intentional teaching demos (bad arg type,
	// missing `T?`) or a still-imprecise vararg-into-typed-param case.

	"docs-web/docs/guide/type-annotations.md#8bcb60a4": {
		ExpectedCodes: []string{"RAD30001"},
		Reason:        "checker hint: vararg `*data_points: int|float` doesn't refine into `sum()`'s `float[]` parameter. (The old RAD30002 on the division is gone now that numeric-union operands decompose.)",
	},
	"docs-web/docs/guide/type-annotations.md#b264b53b": {
		ExpectedCodes: []string{"RAD30001"},
		Reason:        "intentional demo: returning null from fn typed as str (without ?). Doc teaches that T? is required for nullable returns.",
	},
	"docs-web/docs/guide/type-annotations.md#b9ca5c02": {
		ExpectedCodes: []string{"RAD30001"},
		Reason:        "intentional demo: calling greet(42) where greet expects str - the doc teaches arg-type checking.",
	},

	// ---- docs-web/docs/releases.md ----------------------------------
	"docs-web/docs/releases.md#10ab0aee": {
		ExpectedCodes: []string{"RAD10009"},
		Reason:        "release notes: shows pre-migration syntax samples ('$!' critical, 'unsafe', 'recover:', 'fail:') that no longer parse - intentional historical reference.",
	},
}
