package command

import gloo "github.com/gloo-foo/framework"

// Option is one setting of [Seq]. The options are [SeqFrom], [SeqStep],
// [SeqSeparator], [SeqFormat] and [SeqEqualWidth].
type Option = gloo.Option[Settings]

// SeqNumber is a number of a sequence.
type SeqNumber float64

// SeqFrom is the first number. Default: 1.
type SeqFrom SeqNumber

// SeqStep is the difference between two numbers. Default: 1.
type SeqStep SeqNumber

// SeqSeparator is the text between two numbers (-s). Default: a newline.
type SeqSeparator string

// SeqFormat is the printf form of each number (-f), such as "%.2f".
type SeqFormat string

type seqEqualWidthFlag bool

const (
	// SeqEqualWidth puts zeros before the numbers to give them one width (-w).
	SeqEqualWidth seqEqualWidthFlag = true
	// SeqNoEqualWidth is the default: do not add zeros.
	SeqNoEqualWidth seqEqualWidthFlag = false
)

// Settings is what the options of one [Seq] call select.
type Settings struct {
	separator    SeqSeparator
	format       SeqFormat
	from         SeqFrom
	step         SeqStep
	isEqualWidth seqEqualWidthFlag
}

// Configure sets the first number.
func (v SeqFrom) Configure(s Settings) Settings { s.from = v; return s }

// Configure sets the difference between two numbers.
func (v SeqStep) Configure(s Settings) Settings { s.step = v; return s }

// Configure sets the text between two numbers.
func (v SeqSeparator) Configure(s Settings) Settings { s.separator = v; return s }

// Configure sets the form of each number.
func (v SeqFormat) Configure(s Settings) Settings { s.format = v; return s }

// Configure selects whether the numbers get one width.
func (v seqEqualWidthFlag) Configure(s Settings) Settings { s.isEqualWidth = v; return s }
