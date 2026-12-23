package filetemplate

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	mediaSlugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	relIdentPattern  = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)
)

var builtinTokens = map[string]bool{
	"title":        true,
	"sortTitle":    true,
	"year":         true,
	"versionLabel": true,
	"partOrdinal":  true,
	"origStem":     true,
	"mediaClass":   true,
	"ext":          true,
}

var noArgPipes = map[string]bool{
	"year":  true,
	"month": true,
	"day":   true,
	"iso":   true,
	"lower": true,
	"upper": true,
	"ascii": true,
	"trim":  true,
	"sort":  true,
}

// Parse parses raw into a validated Template AST.
func Parse(raw string) (*Template, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, fmt.Errorf("filetemplate: template must not be blank")
	}
	nodes, rest, err := parseNodes(raw, false)
	if err != nil {
		return nil, err
	}
	if rest != "" {
		return nil, fmt.Errorf("filetemplate: unexpected trailing content %q", rest)
	}
	if len(nodes) == 0 {
		return nil, fmt.Errorf("filetemplate: template must not be empty")
	}
	if err := checkASTTraversal(nodes); err != nil {
		return nil, err
	}
	return &Template{Raw: raw, Nodes: nodes}, nil
}

// checkASTTraversal rejects literal "." or ".." path segments at top level
// and inside optional blocks.
func checkASTTraversal(nodes []Node) error {
	var segLit strings.Builder
	hasExpr := false
	flushSeg := func() error {
		if !hasExpr {
			seg := segLit.String()
			if seg == "." || seg == ".." {
				return fmt.Errorf("filetemplate: literal traversal segment %q is forbidden", seg)
			}
		}
		segLit.Reset()
		hasExpr = false
		return nil
	}

	for _, n := range nodes {
		switch v := n.(type) {
		case LiteralNode:
			parts := strings.Split(v.Text, "/")
			for i, part := range parts {
				segLit.WriteString(part)
				if i < len(parts)-1 {
					if err := flushSeg(); err != nil {
						return err
					}
				}
			}
		case ExprNode:
			hasExpr = true
		case OptionalNode:
			hasExpr = true
			if err := checkASTTraversal(v.Nodes); err != nil {
				return err
			}
		}
	}
	return flushSeg()
}

func parseNodes(s string, inOptional bool) ([]Node, string, error) {
	var nodes []Node
	var lit strings.Builder

	flushLit := func() {
		if lit.Len() > 0 {
			nodes = append(nodes, LiteralNode{Text: lit.String()})
			lit.Reset()
		}
	}

	i := 0
	for i < len(s) {
		ch := s[i]
		switch ch {
		case '[':
			if inOptional {
				return nil, "", fmt.Errorf("filetemplate: nested optional block '[' is not allowed")
			}
			flushLit()
			inner, rest, err := parseNodes(s[i+1:], true)
			if err != nil {
				return nil, "", err
			}
			if !hasExprNode(inner) {
				return nil, "", fmt.Errorf("filetemplate: optional block must contain at least one token")
			}
			nodes = append(nodes, OptionalNode{Nodes: inner})
			s = rest
			i = 0
		case ']':
			if !inOptional {
				return nil, "", fmt.Errorf("filetemplate: unexpected ']' without matching '['")
			}
			flushLit()
			return nodes, s[i+1:], nil
		case '{':
			flushLit()
			end := findClosingBrace(s[i+1:])
			if end < 0 {
				return nil, "", fmt.Errorf("filetemplate: unclosed '{'")
			}
			exprRaw := s[i+1 : i+1+end]
			expr, err := parseExpr(exprRaw)
			if err != nil {
				return nil, "", err
			}
			nodes = append(nodes, expr)
			i = i + 1 + end + 1
		case '}':
			return nil, "", fmt.Errorf("filetemplate: unexpected '}' without matching '{'")
		case '\\':
			return nil, "", fmt.Errorf("filetemplate: template must use '/' separators, not '\\'")
		default:
			lit.WriteByte(ch)
			i++
		}
	}

	if inOptional {
		return nil, "", fmt.Errorf("filetemplate: unclosed '['")
	}
	flushLit()
	return nodes, "", nil
}

func hasExprNode(nodes []Node) bool {
	for _, n := range nodes {
		if _, ok := n.(ExprNode); ok {
			return true
		}
	}
	return false
}

// findClosingBrace finds the matching '}' while respecting quoted fallback literals.
func findClosingBrace(s string) int {
	inQuote := false
	escaped := false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if escaped {
			escaped = false
			continue
		}
		if inQuote {
			switch ch {
			case '\\':
				escaped = true
			case '"':
				inQuote = false
			}
			continue
		}
		switch ch {
		case '"':
			inQuote = true
		case '{':
			return -1
		case '}':
			return i
		}
	}
	return -1
}

func parseExpr(raw string) (ExprNode, error) {
	if strings.TrimSpace(raw) == "" {
		return ExprNode{}, fmt.Errorf("filetemplate: empty '{}' expression")
	}

	left := raw
	var fallback string
	hasFallback := false

	if idx := findFallbackOp(raw); idx >= 0 {
		left = raw[:idx]
		right := strings.TrimSpace(raw[idx+2:])
		lit, err := parseQuotedFallback(right)
		if err != nil {
			return ExprNode{}, err
		}
		fallback = lit
		hasFallback = true
	}

	parts := strings.Split(strings.TrimSpace(left), "|")
	tokStr := strings.TrimSpace(parts[0])
	if tokStr == "" {
		return ExprNode{}, fmt.Errorf("filetemplate: missing token in %q", raw)
	}

	tok, err := parseToken(tokStr)
	if err != nil {
		return ExprNode{}, err
	}

	for _, pipeStr := range parts[1:] {
		pipe, err := parsePipe(strings.TrimSpace(pipeStr))
		if err != nil {
			return ExprNode{}, err
		}
		tok.Pipes = append(tok.Pipes, pipe)
	}

	return ExprNode{
		Token:       tok,
		Fallback:    fallback,
		HasFallback: hasFallback,
	}, nil
}

func findFallbackOp(s string) int {
	inQuote := false
	escaped := false
	for i := 0; i+1 < len(s); i++ {
		ch := s[i]
		if escaped {
			escaped = false
			continue
		}
		if inQuote {
			switch ch {
			case '\\':
				escaped = true
			case '"':
				inQuote = false
			}
			continue
		}
		if ch == '"' {
			inQuote = true
			continue
		}
		if ch == '?' && s[i+1] == '?' {
			return i
		}
	}
	return -1
}

func parseQuotedFallback(s string) (string, error) {
	if len(s) < 2 || s[0] != '"' {
		return "", fmt.Errorf("filetemplate: fallback %q must be a double-quoted string literal", s)
	}
	var out strings.Builder
	escaped := false
	for i := 1; i < len(s); i++ {
		ch := s[i]
		if escaped {
			switch ch {
			case '"', '\\':
				out.WriteByte(ch)
			default:
				return "", fmt.Errorf("filetemplate: unsupported escape \\%c in fallback %q", ch, s)
			}
			escaped = false
			continue
		}
		if ch == '\\' {
			escaped = true
			continue
		}
		if ch == '"' {
			if strings.TrimSpace(s[i+1:]) != "" {
				return "", fmt.Errorf("filetemplate: unexpected trailing content in fallback %q", s)
			}
			return out.String(), nil
		}
		out.WriteByte(ch)
	}
	return "", fmt.Errorf("filetemplate: unclosed fallback string literal %q", s)
}

func parseToken(s string) (Token, error) {
	if builtinTokens[s] {
		return Token{Raw: s, Kind: TokenBuiltin, Name: s}, nil
	}
	if s == "tags" {
		return Token{Raw: s, Kind: TokenTags}, nil
	}
	if s == "tag.first" {
		return Token{Raw: s, Kind: TokenTagFirst}, nil
	}
	if slug, ok := strings.CutPrefix(s, "media."); ok {
		if !mediaSlugPattern.MatchString(slug) {
			return Token{}, fmt.Errorf("filetemplate: invalid media field token %q", s)
		}
		return Token{Raw: s, Kind: TokenMediaField, Name: slug}, nil
	}
	if relExpr, ok := strings.CutPrefix(s, "rel."); ok {
		return parseRelToken(s, relExpr)
	}
	return Token{}, fmt.Errorf("filetemplate: unknown token %q", s)
}

func parseRelToken(raw, relExpr string) (Token, error) {
	if relPart, attrKey, hasAttr := strings.Cut(relExpr, "@attr."); hasAttr {
		if !relIdentPattern.MatchString(relPart) || !relIdentPattern.MatchString(attrKey) {
			return Token{}, fmt.Errorf("filetemplate: invalid relation attribute token %q", raw)
		}
		return Token{
			Raw:  raw,
			Kind: TokenRelation,
			Rel:  relPart,
			Attr: attrKey,
		}, nil
	}

	segs := strings.Split(relExpr, ".")
	switch len(segs) {
	case 2:
		if !relIdentPattern.MatchString(segs[0]) || !relIdentPattern.MatchString(segs[1]) {
			return Token{}, fmt.Errorf("filetemplate: invalid relation token %q", raw)
		}
		return Token{
			Raw:   raw,
			Kind:  TokenRelation,
			Rel:   segs[0],
			Field: segs[1],
		}, nil
	case 3:
		if !relIdentPattern.MatchString(segs[0]) || !relIdentPattern.MatchString(segs[1]) || segs[2] != "title" {
			return Token{}, fmt.Errorf("filetemplate: invalid 2-hop relation token %q (must end in .title)", raw)
		}
		return Token{
			Raw:   raw,
			Kind:  TokenRelation,
			Rel:   segs[0],
			Rel2:  segs[1],
			Field: "title",
		}, nil
	default:
		return Token{}, fmt.Errorf("filetemplate: invalid relation token %q", raw)
	}
}

func parsePipe(s string) (Pipe, error) {
	if s == "" {
		return Pipe{}, fmt.Errorf("filetemplate: empty pipe formatter")
	}
	name, arg, hasArg := strings.Cut(s, ":")
	if noArgPipes[name] {
		if hasArg {
			return Pipe{}, fmt.Errorf("filetemplate: pipe %q does not take an argument", name)
		}
		return Pipe{Name: name}, nil
	}
	switch name {
	case "pad":
		if !hasArg {
			return Pipe{}, fmt.Errorf("filetemplate: pipe %q requires width 2..4", name)
		}
		n, err := strconv.Atoi(arg)
		if err != nil || n < 2 || n > 4 {
			return Pipe{}, fmt.Errorf("filetemplate: pipe pad:%s width must be 2..4", arg)
		}
		return Pipe{Name: name, Arg: arg, IntArg: n}, nil
	case "trunc":
		if !hasArg {
			return Pipe{}, fmt.Errorf("filetemplate: pipe %q requires a positive length", name)
		}
		n, err := strconv.Atoi(arg)
		if err != nil || n < 1 {
			return Pipe{}, fmt.Errorf("filetemplate: pipe trunc:%s length must be >= 1", arg)
		}
		return Pipe{Name: name, Arg: arg, IntArg: n}, nil
	default:
		return Pipe{}, fmt.Errorf("filetemplate: unknown pipe formatter %q", name)
	}
}
