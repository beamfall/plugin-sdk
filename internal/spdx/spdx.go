// Package spdx validates the canonical bounded SPDX expression grammar shared
// by public SDK contracts. It deliberately checks syntax and canonical form,
// not whether a license is acceptable under a particular policy.
package spdx

import (
	"errors"
	"fmt"
	"strings"
)

// MaxExpressionBytes bounds parsing work on hostile input.
const MaxExpressionBytes = 512

// Check accepts a syntactically valid SPDX license expression (SPDX 2.3 Annex
// D) in canonical form: upper-case AND / OR / WITH, single spaces between
// terms, and no spaces inside parentheses. NONE and NOASSERTION are rejected.
func Check(expr string) error {
	if expr == "" {
		return errors.New("empty SPDX expression")
	}
	if len(expr) > MaxExpressionBytes {
		return errors.New("SPDX expression too long")
	}
	tokens, err := tokenize(expr)
	if err != nil {
		return err
	}
	if canonical := render(tokens); canonical != expr {
		return fmt.Errorf("SPDX expression is not canonical; want %q", canonical)
	}
	p := parser{tokens: tokens}
	if err := p.parseOr(); err != nil {
		return err
	}
	if p.pos != len(p.tokens) {
		return fmt.Errorf("unexpected %q", p.tokens[p.pos])
	}
	return nil
}

func tokenize(expr string) ([]string, error) {
	var tokens []string
	var word strings.Builder
	flush := func() {
		if word.Len() > 0 {
			tokens = append(tokens, word.String())
			word.Reset()
		}
	}
	for _, r := range expr {
		switch {
		case r == '(' || r == ')':
			flush()
			tokens = append(tokens, string(r))
		case r == ' ':
			flush()
		case r < 0x21 || r > 0x7e:
			return nil, fmt.Errorf("invalid character %q in SPDX expression", r)
		default:
			word.WriteRune(r)
		}
	}
	flush()
	return tokens, nil
}

func render(tokens []string) string {
	var b strings.Builder
	for i, tok := range tokens {
		if i > 0 && tokens[i-1] != "(" && tok != ")" {
			b.WriteByte(' ')
		}
		b.WriteString(tok)
	}
	return b.String()
}

type parser struct {
	tokens []string
	pos    int
}

func (p *parser) peek() string {
	if p.pos < len(p.tokens) {
		return p.tokens[p.pos]
	}
	return ""
}

func (p *parser) parseOr() error {
	if err := p.parseAnd(); err != nil {
		return err
	}
	for p.peek() == "OR" {
		p.pos++
		if err := p.parseAnd(); err != nil {
			return err
		}
	}
	return nil
}

func (p *parser) parseAnd() error {
	if err := p.parseWith(); err != nil {
		return err
	}
	for p.peek() == "AND" {
		p.pos++
		if err := p.parseWith(); err != nil {
			return err
		}
	}
	return nil
}

func (p *parser) parseWith() error {
	if p.peek() == "(" {
		p.pos++
		if err := p.parseOr(); err != nil {
			return err
		}
		if p.peek() != ")" {
			return errors.New("unbalanced parenthesis")
		}
		p.pos++
		return nil
	}
	if err := p.licenseRef(); err != nil {
		return err
	}
	if p.peek() == "WITH" {
		p.pos++
		exception := p.peek()
		if !isIDString(strings.TrimPrefix(exception, "AdditionRef-")) || isReserved(exception) {
			return fmt.Errorf("invalid licence exception %q", exception)
		}
		p.pos++
	}
	return nil
}

func (p *parser) licenseRef() error {
	tok := p.peek()
	if tok == "" {
		return errors.New("missing licence identifier")
	}
	p.pos++
	if isReserved(tok) {
		return fmt.Errorf("%q is not a licence identifier", tok)
	}
	switch strings.ToUpper(tok) {
	case "NONE", "NOASSERTION":
		return fmt.Errorf("%s is not an acceptable licence assertion", tok)
	}
	if doc, ref, ok := strings.Cut(tok, ":"); ok {
		if !strings.HasPrefix(doc, "DocumentRef-") || !isIDString(strings.TrimPrefix(doc, "DocumentRef-")) {
			return fmt.Errorf("invalid document reference %q", tok)
		}
		tok = ref
		if !strings.HasPrefix(tok, "LicenseRef-") {
			return fmt.Errorf("invalid licence reference %q", tok)
		}
	}
	if rest, ok := strings.CutPrefix(tok, "LicenseRef-"); ok {
		if !isIDString(rest) {
			return fmt.Errorf("invalid licence reference %q", tok)
		}
		return nil
	}
	if !isIDString(strings.TrimSuffix(tok, "+")) {
		return fmt.Errorf("invalid licence identifier %q", tok)
	}
	return nil
}

func isReserved(tok string) bool {
	switch strings.ToUpper(tok) {
	case "AND", "OR", "WITH", "(", ")":
		return true
	}
	return false
}

func isIDString(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-') {
			return false
		}
	}
	return true
}
