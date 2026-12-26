// Package alias provides unprefixed names for the seq command and its flags.
//
//	import seq "github.com/gloo-foo/cmd-seq/alias"
//	seq.Seq(5, seq.From(2), seq.EqualWidth)
package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-seq"
)

// Option is one setting of [Seq].
type Option = command.Option

// Number is a number of a sequence.
type Number = command.SeqNumber

// Seq is a source of numbers; see the command package for the flag set.
func Seq(last Number, options ...Option) gloo.Source[[]byte] { return command.Seq(last, options...) }

// From is the first number.
type From = command.SeqFrom

// Step is the difference between two numbers.
type Step = command.SeqStep

// Separator is the text between two numbers (-s flag).
type Separator = command.SeqSeparator

// Format is the printf form of each number (-f flag).
type Format = command.SeqFormat

// EqualWidth gives the numbers one width (-w flag).
const EqualWidth = command.SeqEqualWidth

// NoEqualWidth does not add zeros (default).
const NoEqualWidth = command.SeqNoEqualWidth
