package klarerrs

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/klarlanguage/klar/internal/lexer"
	"github.com/klarlanguage/klar/internal/util/textformat"
)

var quote = textformat.Quote

func QuoteToken(tok lexer.Token) string {
	switch tok.Kind {
	default:
		return textformat.Quote(tok.Source)
	case lexer.Comma:
		return "comma"
	case lexer.Colon:
		return "colon"
	case lexer.Newline:
		return "newline"
	case lexer.EOF:
		return "end of file"
	}
}

func NameToken(tok lexer.Token) string {
	if str, ok := TypeStringMap[tok.Kind]; ok {
		return str
	}
	return quote(tok.Source)
}

var TypeStringMap = map[lexer.TokenType]string{
	lexer.Identifier: "an identifier",
	lexer.Numeric:    "a number",
	lexer.Boolean:    "a boolean",
	lexer.String:     "a string",
	lexer.Regex:      "a regular expression",
	lexer.Nil:        "'nil'",
	lexer.And:        "'and'",
	lexer.Or:         "'or'",
	lexer.Newline:    "a newline",
	lexer.EOF:        "end of file",
	lexer.Comma:      "a comma",
	lexer.Colon:      "a colon",
	lexer.Dot:        "a period",
	0:                "<unknown>",
}

func init() {
	for str, kw := range lexer.KeywordMap {
		TypeStringMap[kw] = "'" + str + "'"
	}
	for str, op := range lexer.OperatorMap {
		TypeStringMap[op] = "'" + str + "'"
	}
}

func FormatTokenType(tok lexer.TokenType) string {
	if s, ok := TypeStringMap[tok]; ok {
		return s
	}
	panic(fmt.Sprintf("cannot represent token type %s as string", tok))
}

// Format returns code as a camelCase string.
func (c Code) Format() string {
	str := c.String()
	str, ok := strings.CutPrefix(str, "Err")
	if !ok {
		str = strings.TrimPrefix(str, "Warn")
	}
	first := unicode.ToLower(rune(str[0]))
	return string(first) + str[1:]
}
