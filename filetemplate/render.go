package filetemplate

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Context supplies the metadata values used to render a Template.
type Context struct {
	Title        string
	SortTitle    string
	Year         string
	VersionLabel string
	PartOrdinal  string
	OrigStem     string
	MediaClass   string
	Ext          string
	MediaFields  map[string]string
	Relations    map[string]RelationValue
	Tags         []string
}

// RelationValue holds the resolved fields, attributes, and bounded 2nd-hop
// relations for one 1st-hop relation key.
type RelationValue struct {
	Title     string
	Fields    map[string]string
	Attrs     map[string]string
	Relations map[string]RelationValue
}

// RenderResult is the output of rendering a Template against a Context.
type RenderResult struct {
	Path            string
	MissingRequired bool
	MissingTokens   []string
}

// Render evaluates the template against ctx and returns a cross-platform
// sanitized relative path.
func (t *Template) Render(ctx Context) RenderResult {
	if t == nil {
		return RenderResult{}
	}
	var out strings.Builder
	var missingRequired bool
	var missingTokens []string

	for _, n := range t.Nodes {
		switch v := n.(type) {
		case LiteralNode:
			out.WriteString(v.Text)
		case ExprNode:
			val, ok := evalExpr(v, ctx)
			if !ok {
				missingRequired = true
				missingTokens = append(missingTokens, v.Token.Raw)
				continue
			}
			if val != "" && SanitizeComponent(val) == "" {
				missingRequired = true
				missingTokens = append(missingTokens, v.Token.Raw)
			}
			out.WriteString(val)
		case OptionalNode:
			rendered, ok := evalOptional(v, ctx)
			if ok {
				out.WriteString(rendered)
			}
		}
	}

	sanitizedPath := SanitizePath(out.String())
	if sanitizedPath == "" {
		missingRequired = true
	}

	return RenderResult{
		Path:            sanitizedPath,
		MissingRequired: missingRequired,
		MissingTokens:   missingTokens,
	}
}

func evalOptional(opt OptionalNode, ctx Context) (string, bool) {
	var b strings.Builder
	for _, n := range opt.Nodes {
		switch v := n.(type) {
		case LiteralNode:
			b.WriteString(v.Text)
		case ExprNode:
			val, ok := evalExpr(v, ctx)
			if !ok {
				return "", false
			}
			b.WriteString(val)
		}
	}
	return b.String(), true
}

func evalExpr(expr ExprNode, ctx Context) (string, bool) {
	val, ok := resolveToken(expr.Token, ctx)
	if !ok || val == "" {
		if expr.HasFallback {
			return sanitizeTokenSeparators(expr.Fallback), true
		}
		return "", false
	}
	return sanitizeTokenSeparators(val), true
}

func sanitizeTokenSeparators(s string) string {
	s = strings.ReplaceAll(s, "/", "_")
	s = strings.ReplaceAll(s, "\\", "_")
	return s
}

func resolveToken(tok Token, ctx Context) (string, bool) {
	switch tok.Kind {
	case TokenTags:
		if len(ctx.Tags) == 0 {
			return "", false
		}
		tags := append([]string(nil), ctx.Tags...)
		joined := false
		var val string
		for _, p := range tok.Pipes {
			if joined {
				val = applyPipe(val, p)
				continue
			}
			switch p.Name {
			case "sort":
				sort.Strings(tags)
			case "trunc":
				val = strings.Join(tags, ", ")
				joined = true
				val = applyPipe(val, p)
			default:
				for i := range tags {
					tags[i] = applyPipe(tags[i], p)
				}
			}
		}
		if !joined {
			val = strings.Join(tags, ", ")
		}
		return val, val != ""
	case TokenTagFirst:
		if len(ctx.Tags) == 0 {
			return "", false
		}
		val := applyPipes(ctx.Tags[0], tok.Pipes)
		return val, val != ""
	case TokenBuiltin:
		val := resolveBuiltin(tok.Name, ctx)
		if val == "" {
			return "", false
		}
		val = applyPipes(val, tok.Pipes)
		return val, val != ""
	case TokenMediaField:
		val := ctx.MediaFields[tok.Name]
		if val == "" {
			return "", false
		}
		val = applyPipes(val, tok.Pipes)
		return val, val != ""
	case TokenRelation:
		val := resolveRelation(tok, ctx)
		if val == "" {
			return "", false
		}
		val = applyPipes(val, tok.Pipes)
		return val, val != ""
	default:
		return "", false
	}
}

func resolveBuiltin(name string, ctx Context) string {
	switch name {
	case "title":
		return ctx.Title
	case "sortTitle":
		return ctx.SortTitle
	case "year":
		return ctx.Year
	case "versionLabel":
		return ctx.VersionLabel
	case "partOrdinal":
		return ctx.PartOrdinal
	case "origStem":
		return ctx.OrigStem
	case "mediaClass":
		return ctx.MediaClass
	case "ext":
		return ctx.Ext
	default:
		return ""
	}
}

func resolveRelation(tok Token, ctx Context) string {
	r1, ok := ctx.Relations[tok.Rel]
	if !ok {
		return ""
	}
	if tok.Attr != "" {
		return r1.Attrs[tok.Attr]
	}
	if tok.Rel2 != "" {
		r2, ok := r1.Relations[tok.Rel2]
		if !ok {
			return ""
		}
		if r2.Title != "" {
			return r2.Title
		}
		return r2.Fields["title"]
	}
	if tok.Field == "title" {
		if r1.Title != "" {
			return r1.Title
		}
		return r1.Fields["title"]
	}
	return r1.Fields[tok.Field]
}

func applyPipes(val string, pipes []Pipe) string {
	for _, p := range pipes {
		val = applyPipe(val, p)
	}
	return val
}

func applyPipe(val string, p Pipe) string {
	switch p.Name {
	case "pad":
		return padNumber(val, p.IntArg)
	case "year":
		return extractDatePart(val, "year")
	case "month":
		return extractDatePart(val, "month")
	case "day":
		return extractDatePart(val, "day")
	case "iso":
		return extractDatePart(val, "iso")
	case "lower":
		return strings.ToLower(val)
	case "upper":
		return strings.ToUpper(val)
	case "ascii":
		return toASCII(val)
	case "trim":
		return strings.TrimSpace(val)
	case "trunc":
		return truncRunes(val, p.IntArg)
	case "sort":
		parts := strings.Split(val, ",")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		sort.Strings(parts)
		return strings.Join(parts, ", ")
	default:
		return val
	}
}

func padNumber(val string, width int) string {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return ""
	}
	if intVal, err := strconv.Atoi(trimmed); err == nil && intVal >= 0 {
		return fmt.Sprintf("%0*d", width, intVal)
	}
	if whole, frac, ok := strings.Cut(trimmed, "."); ok {
		if intVal, err := strconv.Atoi(whole); err == nil && intVal >= 0 {
			return fmt.Sprintf("%0*d.%s", width, intVal, frac)
		}
	}
	return val
}

func extractDatePart(val, part string) string {
	s := strings.TrimSpace(val)
	if s == "" {
		return ""
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			switch part {
			case "year":
				return fmt.Sprintf("%04d", t.Year())
			case "month":
				return fmt.Sprintf("%02d", int(t.Month()))
			case "day":
				return fmt.Sprintf("%02d", t.Day())
			case "iso":
				return t.Format("2006-01-02")
			}
		}
	}
	if t, err := time.Parse("2006-01", s); err == nil {
		switch part {
		case "year":
			return fmt.Sprintf("%04d", t.Year())
		case "month":
			return fmt.Sprintf("%02d", int(t.Month()))
		case "iso":
			return t.Format("2006-01")
		default:
			return ""
		}
	}
	if len(s) == 4 {
		if _, err := time.Parse("2006", s); err == nil {
			if part == "year" || part == "iso" {
				return s
			}
			return ""
		}
	}
	return ""
}

var asciiReplacements = strings.NewReplacer(
	"ø", "o", "Ø", "O",
	"ł", "l", "Ł", "L",
	"ß", "ss",
	"æ", "ae", "Æ", "AE",
	"œ", "oe", "Œ", "OE",
	"ð", "d", "Ð", "D",
	"þ", "th", "Þ", "TH",
)

func toASCII(s string) string {
	s = asciiReplacements.Replace(s)
	decomposed := norm.NFD.String(s)
	var b strings.Builder
	b.Grow(len(decomposed))
	for _, r := range decomposed {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if r <= unicode.MaxASCII {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func truncRunes(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	count := 0
	for i := range s {
		if count == maxRunes {
			return s[:i]
		}
		count++
	}
	return s
}
