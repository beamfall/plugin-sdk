package filetemplate

// TokenKind identifies the source category of a template token.
type TokenKind string

const (
	TokenBuiltin    TokenKind = "builtin"
	TokenMediaField TokenKind = "media"
	TokenRelation   TokenKind = "rel"
	TokenTags       TokenKind = "tags"
	TokenTagFirst   TokenKind = "tag-first"
)

// Template is a parsed file-naming template AST.
type Template struct {
	Raw   string
	Nodes []Node
}

// Node is one element of a parsed Template.
type Node interface {
	isNode()
}

// LiteralNode holds literal path/filename text.
type LiteralNode struct {
	Text string
}

func (LiteralNode) isNode() {}

// OptionalNode holds a [...] optional block that collapses to "" if any inner
// token resolves empty without a fallback.
type OptionalNode struct {
	Nodes []Node
}

func (OptionalNode) isNode() {}

// ExprNode holds a {...} token expression with optional pipes and fallback.
type ExprNode struct {
	Token       Token
	Fallback    string
	HasFallback bool
}

func (ExprNode) isNode() {}

// Token describes a single resolved placeholder inside an ExprNode.
type Token struct {
	Raw   string
	Kind  TokenKind
	Name  string
	Rel   string
	Rel2  string
	Field string
	Attr  string
	Pipes []Pipe
}

// Pipe describes a single formatter stage applied to a token's value.
type Pipe struct {
	Name   string
	Arg    string
	IntArg int
}

// Tokens returns every Token referenced in the template in source order.
func (t *Template) Tokens() []Token {
	if t == nil {
		return nil
	}
	var out []Token
	collectTokens(t.Nodes, &out)
	return out
}

func collectTokens(nodes []Node, out *[]Token) {
	for _, n := range nodes {
		switch v := n.(type) {
		case ExprNode:
			*out = append(*out, v.Token)
		case OptionalNode:
			collectTokens(v.Nodes, out)
		}
	}
}
