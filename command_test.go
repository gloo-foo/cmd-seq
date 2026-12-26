package command_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"

	command "github.com/gloo-foo/cmd-seq"
)

// output returns the lines of a source, each with a newline, and its error.
func output(t *testing.T, source gloo.Source[[]byte]) (string, error) {
	t.Helper()
	var lines []string
	var err error
	for item := range source.Stream(t.Context()).Chan() {
		if item.Error != nil {
			err = item.Error
			continue
		}
		lines = append(lines, string(item.Value)+"\n")
	}
	return strings.Join(lines, ""), err
}

func TestSeq(t *testing.T) {
	for _, tt := range []struct {
		wantErr error
		name    string
		want    string
		options []command.Option
		last    command.SeqNumber
	}{
		{name: "Q1 to the last number", last: 3, want: "1\n2\n3\n"},
		{name: "Q1 one number", last: 1, want: "1\n"},
		{name: "Q1 no number", last: 0},
		{name: "Q1 a start", last: 5, options: []command.Option{command.SeqFrom(3)}, want: "3\n4\n5\n"},
		{name: "Q1 a step", last: 10, options: []command.Option{command.SeqFrom(1), command.SeqStep(4)}, want: "1\n5\n9\n"},
		{name: "Q1 down", last: 1, options: []command.Option{command.SeqFrom(3), command.SeqStep(-1)}, want: "3\n2\n1\n"},
		{name: "Q1 the wrong direction", last: 3, options: []command.Option{command.SeqStep(-1)}},
		{name: "Q1 decimals without rounding", last: 1, options: []command.Option{command.SeqFrom(0), command.SeqStep(0.1)}, want: "0.0\n0.1\n0.2\n0.3\n0.4\n0.5\n0.6\n0.7\n0.8\n0.9\n1.0\n"},
		{name: "Q1 many steps", last: 1000, options: []command.Option{command.SeqFrom(999.7), command.SeqStep(0.1)}, want: "999.7\n999.8\n999.9\n1000.0\n"},
		{name: "Q2 the digits of the start", last: 3, options: []command.Option{command.SeqFrom(0.25)}, want: "0.25\n1.25\n2.25\n"},
		{name: "Q2 the digits of the step", last: 2, options: []command.Option{command.SeqStep(0.25)}, want: "1.00\n1.25\n1.50\n1.75\n2.00\n"},
		{name: "Q2 the last number has no effect", last: 2.75, want: "1\n2\n"},
		{name: "Q2 no exponent", last: 1000001, options: []command.Option{command.SeqFrom(1000000)}, want: "1000000\n1000001\n"},
		{name: "Q2 a small number", last: 0.00002, options: []command.Option{command.SeqFrom(0.00001), command.SeqStep(0.00001)}, want: "0.00001\n0.00002\n"},
		{name: "Q2 negative zero", last: 1, options: []command.Option{command.SeqFrom(math.Copysign(0, -1))}, want: "0\n1\n"},
		{name: "Q4 the width of negative zero", last: 1, options: []command.Option{command.SeqFrom(math.Copysign(0, -1)), command.SeqEqualWidth}, want: "0\n1\n"},
		{name: "Q3 a separator", last: 3, options: []command.Option{command.SeqSeparator(", ")}, want: "1, 2, 3\n"},
		{name: "Q3 an empty separator", last: 3, options: []command.Option{command.SeqSeparator("")}, want: "123\n"},
		{name: "Q3 a separator with a newline", last: 3, options: []command.Option{command.SeqSeparator(";\n")}, want: "1;\n2;\n3\n"},
		{name: "Q3 a separator for one number", last: 1, options: []command.Option{command.SeqSeparator(",")}, want: "1\n"},
		{name: "Q3 a separator for no number", last: 0, options: []command.Option{command.SeqSeparator(",")}},
		{name: "Q4 the width of the last number", last: 10, options: []command.Option{command.SeqFrom(9), command.SeqEqualWidth}, want: "09\n10\n"},
		{name: "Q4 a last number that is not reached", last: 10, options: []command.Option{command.SeqStep(5), command.SeqEqualWidth}, want: "01\n06\n"},
		{name: "Q4 a sign", last: 5, options: []command.Option{command.SeqFrom(-5), command.SeqStep(5), command.SeqEqualWidth}, want: "-5\n00\n05\n"},
		{name: "Q4 negative numbers with zeros", last: 2, options: []command.Option{command.SeqFrom(-10), command.SeqStep(4), command.SeqEqualWidth}, want: "-10\n-06\n-02\n002\n"},
		{name: "Q4 decimals", last: 10, options: []command.Option{command.SeqFrom(0.5), command.SeqStep(2.25), command.SeqEqualWidth}, want: "00.50\n02.75\n05.00\n07.25\n09.50\n"},
		{name: "Q4 a long last number", last: 2.125, options: []command.Option{command.SeqStep(0.5), command.SeqEqualWidth}, want: "1.0\n1.5\n2.0\n"},
		{name: "Q4 the default", last: 10, options: []command.Option{command.SeqFrom(9), command.SeqEqualWidth, command.SeqNoEqualWidth}, want: "9\n10\n"},
		{name: "Q5 a precision", last: 2, options: []command.Option{command.SeqFormat("%.2f")}, want: "1.00\n2.00\n"},
		{name: "Q5 text and percent signs", last: 2, options: []command.Option{command.SeqFormat("%% a%5.1fb%%")}, want: "% a  1.0b%\n% a  2.0b%\n"},
		{name: "Q5 the precision of g", last: 1234567, options: []command.Option{command.SeqFrom(1234567), command.SeqFormat("%g")}, want: "1.23457e+06\n"},
		{name: "Q5 the precision of e", last: 1, options: []command.Option{command.SeqFormat("%e")}, want: "1.000000e+00\n"},
		{name: "Q5 capital verbs", last: 1000000, options: []command.Option{command.SeqFrom(1000000), command.SeqFormat("%G")}, want: "1E+06\n"},
		{name: "Q5 a precision without digits", last: 1.5, options: []command.Option{command.SeqFrom(1.5), command.SeqFormat("%.f")}, want: "2\n"},
		{name: "Q5 flags", last: 1, options: []command.Option{command.SeqFormat("%+08.2f")}, want: "+0001.00\n"},
		{name: "Q5 at the left", last: 1, options: []command.Option{command.SeqFormat("%-6gx")}, want: "1     x\n"},
		{name: "Q5 all zeros", last: 1, options: []command.Option{command.SeqFormat("%#g")}, want: "1.00000\n"},
		{name: "Q6 the format x", last: 1, options: []command.Option{command.SeqFormat("x")}, wantErr: command.ErrFormat},
		{name: "Q6 the format %", last: 1, options: []command.Option{command.SeqFormat("%")}, wantErr: command.ErrFormat},
		{name: "Q6 the format %d", last: 1, options: []command.Option{command.SeqFormat("%d")}, wantErr: command.ErrFormat},
		{name: "Q6 the format %g%g", last: 1, options: []command.Option{command.SeqFormat("%g%g")}, wantErr: command.ErrFormat},
		{name: "Q6 the format %s", last: 1, options: []command.Option{command.SeqFormat("%s")}, wantErr: command.ErrFormat},
		{name: "Q6 the format %5", last: 1, options: []command.Option{command.SeqFormat("%5")}, wantErr: command.ErrFormat},
		{name: "Q6 the format %123456f", last: 1, options: []command.Option{command.SeqFormat("%123456f")}, wantErr: command.ErrFormat},
		{name: "Q6 the format %.123456f", last: 1, options: []command.Option{command.SeqFormat("%.123456f")}, wantErr: command.ErrFormat},
		{name: "Q6 the format %%", last: 1, options: []command.Option{command.SeqFormat("%%")}, wantErr: command.ErrFormat},
		{name: "Q6 the format %g%", last: 1, options: []command.Option{command.SeqFormat("%g%")}, wantErr: command.ErrFormat},
		{name: "Q6 a step of zero", last: 3, options: []command.Option{command.SeqStep(0)}, wantErr: command.ErrStep},
		{name: "Q6 no finite last", last: command.SeqNumber(math.NaN()), wantErr: command.ErrNumber},
		{name: "Q6 no finite last", last: command.SeqNumber(math.Inf(1)), wantErr: command.ErrNumber},
		{name: "Q6 no finite start", last: 1, options: []command.Option{command.SeqFrom(math.Inf(-1))}, wantErr: command.ErrNumber},
		{name: "Q6 no finite step", last: 1, options: []command.Option{command.SeqStep(math.Inf(1))}, wantErr: command.ErrNumber},
	} {
		t.Run(tt.name, func(t *testing.T) {
			source := command.Seq(tt.last, tt.options...)
			for range 2 {
				got, err := output(t, source)
				if !errors.Is(err, tt.wantErr) || got != tt.want {
					t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
				}
			}
		})
	}
}

func TestSeqEndsWhenTheConsumerStops(t *testing.T) {
	first, err := gloo.Collect(
		t.Context(),
		patterns.Take[[]byte](2).Execute(t.Context(), command.Seq(1e300).Stream(t.Context())),
	)
	if err != nil || len(first) != 2 || string(first[1]) != "2" {
		t.Errorf("Q7: got %q, %v", first, err)
	}
}
