package main

import (
	"bufio"
	"fmt"
	"io"
	"math/big"
	"os"
	"strconv"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	var first int64
	var newline, comma bool
options:
	for len(args) > 0 {
		switch args[0] {
		case "-l", "--lucas":
			first = 2
		case "--newline":
			newline = true
		case "--comma":
			comma = true
		default:
			break options
		}
		args = args[1:]
	}

	if len(args) != 1 {
		fmt.Fprintln(stderr, "usage: fib [-l|--lucas] [--newline|--comma] <count>")
		return 1
	}

	if newline && comma {
		fmt.Fprintln(stderr, "--newline and --comma cannot be used together")
		return 1
	}

	separator := byte(' ')
	if newline {
		separator = '\n'
	} else if comma {
		separator = ','
	}

	count, err := strconv.Atoi(args[0])
	if err != nil || count < 0 {
		fmt.Fprintln(stderr, "count must be a non-negative integer")
		return 1
	}

	if err := writeSequence(stdout, count, first, 1, separator); err != nil {
		fmt.Fprintf(stderr, "failed to write output: %v\n", err)
		return 1
	}

	return 0
}

func writeSequence(w io.Writer, count int, first, second int64, separator byte) error {
	buffered := bufio.NewWriter(w)

	a := big.NewInt(first)
	b := big.NewInt(second)
	next := new(big.Int)

	for i := 0; i < count; i++ {
		if i > 0 {
			if err := buffered.WriteByte(separator); err != nil {
				return err
			}
		}

		if _, err := buffered.WriteString(a.String()); err != nil {
			return err
		}

		next.Add(a, b)
		a, b, next = b, next, a
	}

	if _, err := buffered.WriteString("\n"); err != nil {
		return err
	}

	return buffered.Flush()
}
