package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func main() {
	args := os.Args[1:]
	lang := "en"
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			args = append(args[:i], args[i+2:]...)
			break
		}
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1892 1.0.0")
	case "demo":
		r, err := planRoute(demoInput())
		if err != nil {
			fatal(err)
		}
		fmt.Print(show(r, lang))
	case "route":
		if len(args) < 2 {
			fatal(fmt.Errorf("usage: ara1892 route exemplo/stages.json"))
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fatal(err)
		}
		var in Input
		if err := json.Unmarshal(raw, &in); err != nil {
			fatal(err)
		}
		r, err := planRoute(in)
		if err != nil {
			fatal(err)
		}
		fmt.Print(show(r, lang))
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		r, _ := planRoute(demoInput())
		if err := os.WriteFile(out, []byte(chartSVG(r)), 0o644); err != nil {
			fatal(err)
		}
		fmt.Println("wrote " + out)
	case "serve":
		fmt.Println("ARA 1892 at http://127.0.0.1:18920")
		if err := http.ListenAndServe("127.0.0.1:18920", handler()); err != nil {
			fatal(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | route <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
