// main.go — CLI of ARA 1764 Archery Score Lab:
//   bin/ara1764 demo [--json]
//   bin/ara1764 score exemplo/ends.json [--json]
//   bin/ara1764 grafico [file.svg]
//   bin/ara1764 serve
//   bin/ara1764 --version
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const ajuda = `ARA 1764 · Archery Score Lab ` + Versao + `
Score the ends, read the group and move the sight with evidence.
Local and private: 127.0.0.1:17640, zero dependencies, EN/PT/ES interface.

Usage:
  ./bin/ara1764 demo                          offline demo (fixed data, 2026-12-18)
  ./bin/ara1764 demo --json                   the same demo as JSON
  ./bin/ara1764 score exemplo/ends.json     main calculation from a JSON file
  ./bin/ara1764 score file.json --json  full result as JSON
  ./bin/ara1764 grafico [out.svg]             deterministic SVG chart
  ./bin/ara1764 serve                         web UI at http://127.0.0.1:17640/
  ./bin/ara1764 --version                     version
`

func hasFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}

func main() {
	args := os.Args[1:]
	cmd := "help"
	if len(args) > 0 {
		cmd = args[0]
	}
	rest := []string{}
	if len(args) > 1 {
		rest = args[1:]
	}
	fail := func(err error) {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	switch cmd {
	case "--version", "-v", "version":
		fmt.Println("ara1764 " + Versao)
	case "help", "--help", "-h":
		fmt.Print(ajuda)
	case "demo":
		if hasFlag(rest, "--json") {
			r, _ := Analyze(DemoInput())
			data, _ := json.MarshalIndent(r, "", "  ")
			fmt.Println(string(data))
		} else {
			fmt.Print(DemoReport())
		}
	case "score":
		var file string
		for _, a := range rest {
			if len(a) == 0 || a[0] != '-' {
				file = a
			}
		}
		if file == "" {
			fail(fmt.Errorf("usage: ara1764 score <file.json> [--json]"))
		}
		data, err := os.ReadFile(file)
		if err != nil {
			fail(err)
		}
		in, err := ParseInput(data)
		if err != nil {
			fail(err)
		}
		r, err := Analyze(in)
		if err != nil {
			fail(err)
		}
		if hasFlag(rest, "--json") {
			out, _ := json.MarshalIndent(r, "", "  ")
			fmt.Println(string(out))
		} else {
			for _, m := range r.Metrics {
				fmt.Printf("%s: %s\n", m.K, m.V)
			}
			for _, row := range r.Rows {
				fmt.Printf("%s: %s\n", row.K, row.V)
			}
		}
	case "grafico":
		svg := GraficoSVG()
		var file string
		for _, a := range rest {
			if len(a) == 0 || a[0] != '-' {
				file = a
			}
		}
		if file != "" {
			if err := os.WriteFile(file, []byte(svg), 0o644); err != nil {
				fail(err)
			}
			fmt.Println("wrote", file)
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", cmd)
		fmt.Fprint(os.Stderr, ajuda)
		os.Exit(1)
	}
}
