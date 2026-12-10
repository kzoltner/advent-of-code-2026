package main

import (
	"math"
	"strconv"
	"strings"
)

type ButtonAction func(operandA int64, operandB int64, value int64) int64
type ParameterizedButtonAction func(value int64) int64

var _ []ButtonAction = []ButtonAction{
	ActionAppend,
	ActionMultiply,
	ActionDivide,
	ActionBackspace,
	ActionOctal,
	ActionReplace,
}

func ParseToAction(input string) ParameterizedButtonAction {
	input, found := strings.CutPrefix(input, "[")
	if !found {
		return nil
	}

	input, found = strings.CutSuffix(input, "]")
	if !found {
		return nil
	}

	if input == "bksp" {
		// log.Println("Action: Backspace")
		return func(value int64) int64 {
			return ActionBackspace(0, 0, value)
		}
	}

	if input == "oct" {
		// log.Println("Action: Octal")
		return func(value int64) int64 {
			return ActionOctal(0, 0, value)
		}
	}

	operandString, multiplyFound := strings.CutPrefix(input, "*")
	if multiplyFound {
		operand, err := strconv.ParseInt(operandString, 10, 64)
		if err != nil {
			panic(err)
		}

		// log.Println("Action: Multiply")
		return func(value int64) int64 {
			return ActionMultiply(operand, 0, value)
		}
	}

	operandString, divideFound := strings.CutPrefix(input, "/")
	if divideFound {
		operand, err := strconv.ParseInt(operandString, 10, 64)
		if err != nil {
			panic(err)
		}

		// log.Println("Action: Divide")
		return func(value int64) int64 {
			return ActionDivide(operand, 0, value)
		}
	}

	if strings.Contains(input, "->") {
		operandStrings := strings.SplitN(input, "->", 2)

		operandA, err := strconv.ParseInt(operandStrings[0], 10, 64)
		if err != nil {
			panic(err)
		}

		operandB, err := strconv.ParseInt(operandStrings[1], 10, 64)
		if err != nil {
			panic(err)
		}

		// log.Println("Action: Replace")
		return func(value int64) int64 {
			return ActionReplace(operandA, operandB, value)
		}
	}

	// check append
	num, err := strconv.ParseInt(input, 10, 64)
	if err == nil {
		// log.Println("Action: Append")
		return func(value int64) int64 {
			return ActionAppend(num, 0, value)
		}
	}

	return nil
}

func ActionAppend(operandA int64, _ int64, value int64) int64 {
	if value == 0 {
		return operandA
	}

	formattedVal := strconv.FormatInt(value, 10)
	formattedSuffix := strconv.FormatInt(operandA, 10)

	sumString := formattedVal + formattedSuffix

	sum, err := strconv.ParseInt(sumString, 10, 64)
	if err != nil {
		panic(err)
	}

	return sum
}

func ActionMultiply(operandA int64, _ int64, value int64) int64 {
	return value * operandA
}

func ActionDivide(operandA int64, _ int64, value int64) int64 {
	if operandA == 0 {
		panic("no divide by zero mate")
	}

	result := float64(value) / float64(operandA)
	rounded := math.Floor(result)

	return int64(rounded)
}

func ActionReplace(operandA int64, operandB int64, value int64) int64 {
	val := []rune(strconv.FormatInt(value, 10))

	if operandA < 0 || operandA > 9 || operandB < 0 || operandB > 9 {
		panic("operands out of range for replace")
	}

	first := []rune(strconv.FormatInt(operandA, 10))[0]
	second := []rune(strconv.FormatInt(operandB, 10))[0]

	runes := make([]rune, 0, len(val))

	for _, letter := range val {
		if letter == first {
			runes = append(runes, second)
		} else {
			runes = append(runes, letter)
		}
	}

	result, err := strconv.ParseInt(string(runes), 10, 64)
	if err != nil {
		panic(err)
	}

	return result
}

func ActionOctal(_ int64, _ int64, value int64) int64 {
	val := strconv.FormatInt(value, 8)

	result, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		panic(err)
	}

	return result
}

func ActionBackspace(_ int64, _ int64, value int64) int64 {
	if value >= 0 && value < 10 {
		return 0
	}

	val := strconv.FormatInt(value, 10)

	result, err := strconv.ParseInt(val[:len(val)-1], 10, 64)
	if err != nil {
		panic(err)
	}

	return result
}
