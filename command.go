// Package command provides seq, which outputs a sequence of numbers.
package command

import (
	"context"
	"math/big"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

const (
	// ErrNumber is the error of a run with a number that is not finite.
	ErrNumber gloo.Error = "seq: the number is not finite"
	// ErrStep is the error of a run whose SeqStep is zero.
	ErrStep gloo.Error = "seq: the step is zero"
	// ErrFormat is the error of a run whose SeqFormat is not valid.
	ErrFormat gloo.Error = "seq: invalid format"
)

// Seq is a source of the numbers from SeqFrom through last, as GNU seq is.
//
//   - Q1: Number i is SeqFrom + i*SeqStep, in decimal arithmetic without rounding.
//     The last number is not after last, in the direction of the step.
//   - Q2: Each number has as many digits after the point as the longer one of
//     SeqFrom and SeqStep. No number has an exponent.
//   - Q3: SeqSeparator is between two numbers. The output is cut into lines at its
//     newlines.
//   - Q4: SeqEqualWidth puts zeros between the sign and the digits, up to the width
//     of the longer one of SeqFrom and last.
//   - Q5: SeqFormat holds one directive with the verb e, E, f, F, g or G, and "%%"
//     for a percent sign. Its width and its precision have a maximum of 5 digits.
//     Without a precision, the precision is 6. SeqFormat replaces Q2 and Q4.
//   - Q6: A number that is not finite, a step of zero and a wrong format fail with
//     ErrNumber, ErrStep and ErrFormat.
//   - Q7: The numbers are not kept in memory.
func Seq(last SeqNumber, options ...Option) gloo.Source[[]byte] {
	return source{last: last, settings: gloo.Configure(Settings{separator: "\n", from: 1, step: 1}, options...)}
}

// source is the stream of one [Seq] call. It is a value, so it can run again.
type source struct {
	settings Settings
	last     SeqNumber
}

// Stream starts the numbers.
func (s source) Stream(ctx context.Context) gloo.Stream[[]byte] {
	text := gloo.Generate(ctx, func(_ context.Context, send func([]byte) bool, sendErr func(error)) {
		run, format, err := s.prepare()
		if err != nil {
			sendErr(err)
			return
		}
		separator := ""
		for number := run.from; run.contains(number); number = new(big.Rat).Add(number, run.step) {
			if !send([]byte(separator + format(number))) {
				return
			}
			separator = string(s.settings.separator)
		}
	})
	return patterns.Lines().Execute(ctx, text)
}

// prepare returns the walk and the form of its numbers.
func (s source) prepare() (walk, numberFormat, error) {
	numbers := []SeqNumber{SeqNumber(s.settings.from), SeqNumber(s.settings.step), s.last}
	parsed := make([]decimal, len(numbers))
	for i, number := range numbers {
		var err error
		if parsed[i], err = parse(number); err != nil {
			return walk{}, nil, err
		}
	}
	from, step, last := parsed[0], parsed[1], parsed[2]
	if step.value.Sign() == 0 {
		return walk{}, nil, ErrStep
	}
	format, err := s.settings.numberFormat(from, step, last)
	return walk{from: from.value, step: step.value, last: last.value}, format, err
}

// walk is the numbers from from through last.
type walk struct{ from, step, last *big.Rat }

// contains reports whether number is not after the last number.
func (w walk) contains(number *big.Rat) bool { return number.Cmp(w.last)*w.step.Sign() <= 0 }
