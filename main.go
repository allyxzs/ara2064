package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func printJSON(v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(b))
}
func main() {
	args := os.Args[1:]
	cmd := "--help"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version":
		fmt.Println("ara2064 1.0.0")
	case "demo":
		fmt.Println("ARA 2064 - Education Futures Planner (demo, 2026-12-18)")
		r, _ := plan(demoInput())
		printJSON(r)
	case "plan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara2064 plan <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		r, err := plan(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		printJSON(r)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(chartSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		fmt.Println(out)
	case "serve":
		fmt.Println("ARA 2064 Education Futures Planner at http://127.0.0.1:20640")
		if err := http.ListenAndServe("127.0.0.1:20640", handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Println("usage: ara2064 demo|plan <file.json>|grafico [out.svg]|serve|--version")
		if cmd != "--help" && cmd != "-h" {
			os.Exit(2)
		}
	}
}
