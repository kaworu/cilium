// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of Hubble

package filters

import (
	"regexp"
	"regexp/syntax"
)

// regexpInstructionCost is the cost of matching one instruction of a regular
// expression's program against one character of the input. Go's regular
// expressions take time linear in their program and in their input, from
// about 0.15 to 1.27 units per instruction and character depending on the
// pattern: a single cost overcharges most patterns several times. One unit
// overcharges the common patterns about 7 times, and undercharges the
// slowest, chains of [a-z]* above 500 instructions, by about 20%, a margin
// of the same order as the flow sizes the other costs assume.
const regexpInstructionCost Cost = 1

// regexpCost returns the cost of matching re against an input of inputLength
// characters.
func regexpCost(re *regexp.Regexp, inputLength int) (Cost, error) {
	instructions, err := regexpInstructions(re)
	if err != nil {
		return 0, err
	}
	return regexpInstructionCost * Cost(instructions) * Cost(inputLength), nil
}

// regexpsCost returns the cost of matching each of res against an input of
// inputLength characters.
func regexpsCost(res []*regexp.Regexp, inputLength int) (Cost, error) {
	var cost Cost
	for _, re := range res {
		reCost, err := regexpCost(re, inputLength)
		if err != nil {
			return 0, err
		}
		cost += reCost
	}
	return cost, nil
}

// regexpInstructions returns the number of instructions of re's program,
// compiled as regexp.Compile compiles it. A repetition such as a{100} has as
// many instructions as it repeats, so the length of the expression doesn't
// bound its cost.
func regexpInstructions(re *regexp.Regexp) (int, error) {
	parsed, err := syntax.Parse(re.String(), syntax.Perl)
	if err != nil {
		return 0, err
	}
	prog, err := syntax.Compile(parsed.Simplify())
	if err != nil {
		return 0, err
	}
	return len(prog.Inst), nil
}
