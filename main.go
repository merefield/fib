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
	if len(args) > 0 && (args[0] == "-l" || args[0] == "--lucas") {
		first = 2
		args = args[1:]
	}

	if len(args) != 1 {
		fmt.Fprintln(stderr, "usage: fib [-l|--lucas] <count>")
		return 1
	}

	count, err := strconv.Atoi(args[0])
	if err != nil || count < 0 {
		fmt.Fprintln(stderr, "count must be a non-negative integer")
		return 1
	}

	if err := writeSequence(stdout, count, first, 1); err != nil {
		fmt.Fprintf(stderr, "failed to write output: %v\n", err)
		return 1
	}

	return 0
}

func writeSequence(w io.Writer, count int, first, second int64) error {
	buffered := bufio.NewWriter(w)

	a := big.NewInt(first)
	b := big.NewInt(second)
	next := new(big.Int)

	for i := 0; i < count; i++ {
		if i > 0 {
			if _, err := buffered.WriteString(" "); err != nil {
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
