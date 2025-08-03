package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"repostats/internal/analyzer"
)

func main() {
	demo := flag.Bool("sample", false, "run with sample log data")
	flag.Parse()

	var input string
	if *demo {
		input = "INFO server started\nWARN cache miss\nERROR request timeout\n"
	} else {
		bytes, err := os.ReadFile("app.log")
		if err != nil {
			fmt.Println("could not read app.log; use --sample for demo")
			os.Exit(1)
		}
		input = string(bytes)
	}

	stats, err := analyzer.ParseLog(strings.NewReader(input))
	if err != nil {
		fmt.Printf("parse error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("lines=%d errors=%d warnings=%d\n", stats.TotalLines, stats.Errors, stats.Warnings)
}
