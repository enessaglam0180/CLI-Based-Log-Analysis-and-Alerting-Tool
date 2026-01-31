package parser

import (
	"cli-log-tool/internal/rules"
)

type Parser struct {
	RS *rules.RuleSet
}

func New(rs *rules.RuleSet) *Parser {
	return &Parser{RS: rs}
}

func (p *Parser) ParseLine(line, source string, lineNo int) []rules.Match {
	if p == nil || p.RS == nil {
		return nil
	}
	return p.RS.MatchLine(line, source, lineNo)
}
