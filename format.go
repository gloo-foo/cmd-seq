package command

import (
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

// decimal is a number, with its value and its digits.
type decimal struct {
	value *big.Rat
	text  string
}

// parse returns the shortest decimal that stands for number, or ErrNumber.
func parse(number SeqNumber) (decimal, error) {
	text := strconv.FormatFloat(float64(number)+0, 'f', -1, 64)
	value, isFinite := new(big.Rat).SetString(text)
	if !isFinite {
		return decimal{}, ErrNumber.With(nil, "number", text)
	}
	return decimal{value: value, text: text}, nil
}

// whole returns the number of characters before the point.
func (d decimal) whole() int {
	before, _, _ := strings.Cut(d.text, ".")
	return len(before)
}

// precision returns the number of digits after the point.
func (d decimal) precision() int {
	_, after, _ := strings.Cut(d.text, ".")
	return len(after)
}

// numberFormat returns the text of a number.
type numberFormat func(*big.Rat) string

// numberFormat returns the form that the settings select, or ErrFormat.
func (s Settings) numberFormat(from, step, last decimal) (numberFormat, error) {
	if s.format != "" {
		return s.format.compile()
	}
	precision := max(from.precision(), step.precision())
	if !s.isEqualWidth {
		return func(number *big.Rat) string { return number.FloatString(precision) }, nil
	}
	size := max(from.whole(), last.whole())
	if precision > 0 {
		size += 1 + precision
	}
	return func(number *big.Rat) string { return pad(rendering(number.FloatString(precision)), width(size)) }, nil
}

// rendering is the text of a number.
type rendering string

// width is a number of characters.
type width int

// pad puts zeros between the sign and the digits, up to size characters. No
// text is longer than size.
func pad(text rendering, size width) string {
	digits, isNegative := strings.CutPrefix(string(text), "-")
	zeros := strings.Repeat("0", int(size)-len(text))
	if isNegative {
		return "-" + zeros + digits
	}
	return zeros + digits
}

// compile returns the form of the numbers, or ErrFormat.
func (v SeqFormat) compile() (numberFormat, error) {
	directive := regexp.MustCompile(`^((?:[^%]|%%)*%[-+ #0]*[0-9]{0,5})(\.[0-9]{0,5})?([efgEFG](?:[^%]|%%)*)$`)
	parts := directive.FindStringSubmatch(string(v))
	if parts == nil {
		return nil, ErrFormat.With(nil, "format", string(v))
	}
	precision := parts[2]
	if precision == "" {
		precision = ".6"
	}
	layout := parts[1] + precision + parts[3]
	return func(number *big.Rat) string {
		value, _ := number.Float64()
		return fmt.Sprintf(layout, value)
	}, nil
}
