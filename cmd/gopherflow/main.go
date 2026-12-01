package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	goruntime "runtime"

	"github.com/gabrielcampellounb/gopherflow/internal/evaluator"
	"github.com/gabrielcampellounb/gopherflow/internal/lexer"
	"github.com/gabrielcampellounb/gopherflow/internal/parser"
	"github.com/gabrielcampellounb/gopherflow/internal/runtime"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	traceWorkers := false
	if len(args) > 0 && args[0] == "--trace-workers" {
		traceWorkers = true
		args = args[1:]
	}
	if len(args) > 1 {
		fmt.Fprintln(stderr, "usage: gopherflow [--trace-workers] [file]")
		return 2
	}
	source := "null"
	if len(args) == 1 {
		data, err := os.ReadFile(args[0])
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		source = string(data)
	}
	program, err := parser.Parse(lexer.New(source))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	var value runtime.Value
	if traceWorkers {
		value, err = evaluator.EvaluateConcurrentWithTrace(program, goruntime.GOMAXPROCS(0), stderr)
	} else {
		value, err = evaluator.EvaluateConcurrent(program, goruntime.GOMAXPROCS(0))
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	output := bufio.NewWriter(stdout)
	err = runtime.WriteValue(output, value)
	if err == nil {
		err = output.WriteByte('\n')
	}
	if err == nil {
		err = output.Flush()
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
