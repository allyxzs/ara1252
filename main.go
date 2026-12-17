package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

// CLI: demo | panel FILE | grafico [PATH] | serve | --version
func main() {
	args := os.Args[1:]
	for i, x := range args {
		if x == "--lang" {
			if i+1 >= len(args) || (args[i+1] != "en" && args[i+1] != "pt" && args[i+1] != "es") {
				fmt.Fprintln(os.Stderr, "invalid --lang (en|pt|es)")
				os.Exit(2)
			}
			args = append(args[:i], args[i+2:]...)
			break
		}
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	var err error
	switch cmd {
	case "--version":
		fmt.Println("ara1252 1.0.0")
	case "demo":
		var res Result
		res, err = Panel(Demo)
		printJSON(res)
	case "panel":
		var raw []byte
		raw, err = os.ReadFile(args[1])
		if err == nil {
			var in Input
			if err = json.Unmarshal(raw, &in); err == nil {
				var res Result
				res, err = Panel(in)
				if err == nil {
					printJSON(res)
				}
			}
		}
	case "grafico":
		path := "assets/grafico.svg"
		if len(args) > 1 {
			path = args[1]
		}
		err = os.WriteFile(path, []byte(GraficoSVG()), 0o644)
		if err == nil {
			fmt.Println(path)
		}
	case "serve":
		fmt.Printf("ARA 1252 Pricing Dashboard at http://127.0.0.1:%d\n", Port)
		err = http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Port), handler())
	default:
		fmt.Fprintln(os.Stderr, "usage: demo | panel FILE | grafico [PATH] | serve | --version")
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func printJSON(v any) {
	raw, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(raw))
}
