package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1384 — Cultural Genealogy Atelier (demo, 2026-12-17)",
		"pt": "ARA 1384 — Ateliê de Genealogia Cultural (demo, 2026-12-17)",
		"es": "ARA 1384 — Taller de Genealogía Cultural (demo, 2026-12-17)"}
	fmt.Println(titles[lang])
	fmt.Printf("%s · %d people · %d generations · %d-year span · %d places · richness %d/100\n",
		s.Family, s.People, s.Generations, s.YearSpan, len(s.Places), s.Richness)
	for _, th := range s.Threads {
		risk := ""
		if th.AtRisk {
			risk = "  [at risk: single carrier]"
		}
		fmt.Printf("- thread %-18s %d carriers · %d generations%s\n", th.Tradition, th.Carriers, th.Generations, risk)
	}
	for _, idea := range s.Ideas {
		fmt.Printf("* [%s %d] %s — %s\n", idea.Kind, idea.Score, idea.Title, idea.Basis)
	}
	fmt.Printf("gaps: %d · artifacts %d · stories %d\n", len(s.Gaps), s.Artifacts, s.Stories)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1384 1.0.0")
	case "demo":
		s, err := Analyze(DemoInput())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "create", "projetar", "crear":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1384 create exemplo/familia.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(raw, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Analyze(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		s, err := Analyze(DemoInput())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := os.WriteFile(out, []byte(ChartSVG(s)), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | create <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
