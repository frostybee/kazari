package meta

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/frostybee/kazari/internal/config"
)

// ParseResult contains the full parsed meta string output.
type ParseResult struct {
	BlockOptions  config.BlockOptions
	LineMarkers   []config.LineMarker
	InlineMarkers []config.InlineMarker
	FocusLines    []config.LineRange
	Collapse      *config.CollapseSpec
	DiffLang      string
}

// Parse parses a fence info meta string into structured data.
// The first word is the language unless it is an option or a marker.
func Parse(meta string) *ParseResult {
	result := &ParseResult{}
	tokens := tokenize(meta)

	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]

		switch {
		case i == 0 && isBareLang(tok):
			result.BlockOptions.Lang = tok

		case setBoolean(tok, &result.BlockOptions):

		case strings.HasPrefix(tok, "hangingIndent="):
			val := unquote(strings.TrimPrefix(tok, "hangingIndent="))
			if n, err := strconv.Atoi(val); err == nil {
				result.BlockOptions.HangingIndent = &n
			}

		case strings.HasPrefix(tok, "outputLabel="):
			result.BlockOptions.OutputLabel = unquote(strings.TrimPrefix(tok, "outputLabel="))

		case tok == "collapse":
			if result.Collapse == nil {
				result.Collapse = &config.CollapseSpec{}
			}
			result.Collapse.Enabled = true

		case tok == "nocollapse":
			if result.Collapse == nil {
				result.Collapse = &config.CollapseSpec{}
			}
			result.Collapse.Disabled = true

		case strings.HasPrefix(tok, "title="):
			result.BlockOptions.Title = unquote(strings.TrimPrefix(tok, "title="))

		case strings.HasPrefix(tok, "theme="):
			result.BlockOptions.Theme = unquote(strings.TrimPrefix(tok, "theme="))

		case strings.HasPrefix(tok, "lang="):
			result.DiffLang = unquote(strings.TrimPrefix(tok, "lang="))

		case strings.HasPrefix(tok, "frame="):
			frame := unquote(strings.TrimPrefix(tok, "frame="))
			var f int
			switch frame {
			case "code":
				f = config.FrameCode
			case "terminal":
				f = config.FrameTerminal
			case "none":
				f = config.FrameNone
			default:
				f = config.FrameAuto
			}
			result.BlockOptions.Frame = &f

		case strings.HasPrefix(tok, "titleBar="):
			// An unrecognized value keeps the engine setting.
			var tb int
			switch unquote(strings.TrimPrefix(tok, "titleBar=")) {
			case "always":
				tb = config.TitleBarAlways
			case "auto":
				tb = config.TitleBarAuto
			case "never":
				tb = config.TitleBarNever
			default:
				continue
			}
			result.BlockOptions.TitleBar = &tb

		case strings.HasPrefix(tok, "startLineNumber="):
			val := unquote(strings.TrimPrefix(tok, "startLineNumber="))
			if n, err := strconv.Atoi(val); err == nil {
				result.BlockOptions.StartLineNumber = &n
			}

		case strings.HasPrefix(tok, "focus="):
			rangeStr := extractBraces(strings.TrimPrefix(tok, "focus="))
			result.FocusLines = parseRanges(rangeStr)

		case strings.HasPrefix(tok, "ins="):
			remainder := strings.TrimPrefix(tok, "ins=")
			parseMarkerToken(remainder, config.MarkerIns, result)

		case strings.HasPrefix(tok, "del="):
			remainder := strings.TrimPrefix(tok, "del=")
			parseMarkerToken(remainder, config.MarkerDel, result)

		case strings.HasPrefix(tok, "add="):
			remainder := strings.TrimPrefix(tok, "add=")
			parseMarkerToken(remainder, config.MarkerIns, result)

		case strings.HasPrefix(tok, "rem="):
			remainder := strings.TrimPrefix(tok, "rem=")
			parseMarkerToken(remainder, config.MarkerDel, result)

		case strings.HasPrefix(tok, "collapseStyle="):
			val := unquote(strings.TrimPrefix(tok, "collapseStyle="))
			if result.Collapse == nil {
				result.Collapse = &config.CollapseSpec{}
			}
			var s config.CollapseStyle
			switch val {
			case "collapsible-start":
				s = config.CollapseCollapsibleStart
			case "collapsible-end":
				s = config.CollapseCollapsibleEnd
			case "collapsible-auto":
				s = config.CollapseCollapsibleAuto
			default:
				s = config.CollapseGithub
			}
			result.Collapse.Style = &s

		case strings.HasPrefix(tok, "collapseThreshold="):
			val := unquote(strings.TrimPrefix(tok, "collapseThreshold="))
			if n, err := strconv.Atoi(val); err == nil && n > 0 {
				if result.Collapse == nil {
					result.Collapse = &config.CollapseSpec{}
				}
				result.Collapse.Threshold = &n
			}

		case strings.HasPrefix(tok, "collapse="):
			rangeStr := extractBraces(strings.TrimPrefix(tok, "collapse="))
			if result.Collapse == nil {
				result.Collapse = &config.CollapseSpec{}
			}
			result.Collapse.Ranges = append(result.Collapse.Ranges, parseRanges(rangeStr)...)

		case strings.HasPrefix(tok, "{") && strings.HasSuffix(tok, "}"):
			inner := tok[1 : len(tok)-1]
			if label, ranges, ok := parseLabeledRange(inner); ok {
				result.LineMarkers = append(result.LineMarkers, config.LineMarker{
					Type:  config.MarkerMark,
					Lines: ranges,
					Label: label,
				})
			} else {
				result.LineMarkers = append(result.LineMarkers, config.LineMarker{
					Type:  config.MarkerMark,
					Lines: parseRanges(inner),
				})
			}

		case isQuotedString(tok):
			// Inline text marker: "text"
			result.InlineMarkers = append(result.InlineMarkers, config.InlineMarker{
				Type: config.MarkerMark,
				Text: unquote(tok),
			})

		case isRegexPattern(tok):
			result.InlineMarkers = append(result.InlineMarkers, config.InlineMarker{
				Type:    config.MarkerMark,
				Text:    extractRegex(tok),
				IsRegex: true,
			})
		}
	}

	return result
}

// setBoolean handles the options that are on when they stand alone or have the
// value true. The value false turns off the options that support it. Any other
// value keeps the engine setting.
func setBoolean(tok string, opts *config.BlockOptions) bool {
	name, value, hasValue := strings.Cut(tok, "=")
	var target **bool
	canTurnOff := true
	switch name {
	case "showLineNumbers":
		target = &opts.LineNumbers
	case "copyOnly":
		target = &opts.CopyOnly
		canTurnOff = false
	case "wrap":
		target = &opts.Wrap
		canTurnOff = false
	case "preserveIndent":
		target = &opts.PreserveIndent
	case "withOutput":
		target = &opts.WithOutput
		canTurnOff = false
	case "outputCollapsed":
		target = &opts.OutputCollapsed
	default:
		return false
	}
	on := !hasValue || unquote(value) == "true"
	if on || (canTurnOff && unquote(value) == "false") {
		*target = &on
	}
	return true
}

// parseMarkerToken handles ins="text", ins={lines}, ins={"label":lines}
func parseMarkerToken(remainder string, mtype config.MarkerType, result *ParseResult) {
	if isRegexPattern(remainder) {
		result.InlineMarkers = append(result.InlineMarkers, config.InlineMarker{
			Type:    mtype,
			Text:    extractRegex(remainder),
			IsRegex: true,
		})
	} else if isQuotedString(remainder) {
		// Inline text marker: ins="text"
		result.InlineMarkers = append(result.InlineMarkers, config.InlineMarker{
			Type: mtype,
			Text: unquote(remainder),
		})
	} else if strings.HasPrefix(remainder, "{") {
		inner := extractBraces(remainder)
		// Check for labeled range: {"A":6-10}
		if label, ranges, ok := parseLabeledRange(inner); ok {
			result.LineMarkers = append(result.LineMarkers, config.LineMarker{
				Type:  mtype,
				Lines: ranges,
				Label: label,
			})
		} else {
			result.LineMarkers = append(result.LineMarkers, config.LineMarker{
				Type:  mtype,
				Lines: parseRanges(inner),
			})
		}
	}
}

// parseLabeledRange handles "A":6-10 or 'A':6-10 inside braces.
func parseLabeledRange(s string) (string, []config.LineRange, bool) {
	if len(s) == 0 {
		return "", nil, false
	}
	var quoteChar byte
	switch s[0] {
	case '"':
		quoteChar = '"'
	case '\'':
		quoteChar = '\''
	default:
		return "", nil, false
	}
	end := strings.IndexByte(s[1:], quoteChar)
	if end < 0 {
		return "", nil, false
	}
	label := s[1 : end+1]
	rest := s[end+2:]
	if !strings.HasPrefix(rest, ":") {
		return "", nil, false
	}
	ranges := parseRanges(rest[1:])
	return label, ranges, true
}

// parseRanges parses "3-5,8,10-12" into LineRange slices.
func parseRanges(s string) []config.LineRange {
	var ranges []config.LineRange
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if dash := strings.Index(part, "-"); dash > 0 {
			start, err1 := strconv.Atoi(strings.TrimSpace(part[:dash]))
			end, err2 := strconv.Atoi(strings.TrimSpace(part[dash+1:]))
			if err1 == nil && err2 == nil {
				ranges = append(ranges, config.LineRange{Start: start, End: end})
			}
		} else {
			if n, err := strconv.Atoi(part); err == nil {
				ranges = append(ranges, config.LineRange{Start: n, End: n})
			}
		}
	}
	return ranges
}

// tokenize splits the meta string into logical tokens, preserving quoted strings
// and brace groups as single tokens.
func tokenize(meta string) []string {
	var tokens []string
	runes := []rune(meta)
	i := 0

	for i < len(runes) {
		// Skip whitespace
		if unicode.IsSpace(runes[i]) {
			i++
			continue
		}

		start := i

		// Quoted string at top level (inline text marker)
		if isQuoteChar(runes[i]) {
			quoteChar := runes[i]
			i++
			for i < len(runes) && runes[i] != quoteChar {
				if runes[i] == '\\' {
					i++
				}
				i++
			}
			if i < len(runes) {
				i++ // closing quote
			}
			tokens = append(tokens, string(runes[start:i]))
			continue
		}

		// Regex pattern at top level: /pattern/
		if runes[i] == '/' {
			i++
			for i < len(runes) && runes[i] != '/' {
				if runes[i] == '\\' {
					i++
				}
				i++
			}
			if i < len(runes) {
				i++ // closing /
			}
			tokens = append(tokens, string(runes[start:i]))
			continue
		}

		// Collect until whitespace, but handle quoted values and brace groups inline
		for i < len(runes) && !unicode.IsSpace(runes[i]) {
			if isQuoteChar(runes[i]) {
				qc := runes[i]
				i++
				for i < len(runes) && runes[i] != qc {
					if runes[i] == '\\' {
						i++
					}
					i++
				}
				if i < len(runes) {
					i++ // closing quote
				}
			} else if runes[i] == '/' && isMarkerKey(string(runes[start:i])) {
				i++
				for i < len(runes) && runes[i] != '/' {
					if runes[i] == '\\' {
						i++
					}
					i++
				}
				if i < len(runes) {
					i++
				}
			} else if runes[i] == '{' {
				depth := 0
				for i < len(runes) {
					if runes[i] == '{' {
						depth++
					} else if runes[i] == '}' {
						depth--
						if depth == 0 {
							i++
							break
						}
					}
					i++
				}
			} else {
				i++
			}
		}

		tokens = append(tokens, string(runes[start:i]))
	}

	return tokens
}

// isMarkerKey reports whether a slash right after s starts a regex. In other
// values, such as title=src/main.go, a slash is just a character.
func isMarkerKey(s string) bool {
	switch s {
	case "ins=", "del=", "add=", "rem=":
		return true
	}
	return false
}

func isBareLang(tok string) bool {
	if tok == "" {
		return false
	}
	if strings.Contains(tok, "=") || strings.ContainsRune("{\"'/", rune(tok[0])) {
		return false
	}
	return true
}

func isQuoteChar(r rune) bool {
	return r == '"' || r == '\''
}

func isQuotedString(tok string) bool {
	if len(tok) < 2 {
		return false
	}
	return (tok[0] == '"' && tok[len(tok)-1] == '"') ||
		(tok[0] == '\'' && tok[len(tok)-1] == '\'')
}

func unquote(s string) string {
	if len(s) >= 2 {
		if s[0] == '"' && s[len(s)-1] == '"' {
			s = s[1 : len(s)-1]
			return strings.ReplaceAll(s, `\"`, `"`)
		}
		if s[0] == '\'' && s[len(s)-1] == '\'' {
			s = s[1 : len(s)-1]
			return strings.ReplaceAll(s, `\'`, `'`)
		}
	}
	return s
}

func extractBraces(s string) string {
	if strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") {
		return s[1 : len(s)-1]
	}
	return s
}

func isRegexPattern(tok string) bool {
	return len(tok) >= 2 && tok[0] == '/' && tok[len(tok)-1] == '/'
}

func extractRegex(tok string) string {
	inner := tok[1 : len(tok)-1]
	return strings.ReplaceAll(inner, `\/`, `/`)
}
