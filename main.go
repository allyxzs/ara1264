package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

const port = 12640

func report(r Result) string {
	s := fmt.Sprintf("ARA 1264 Commercial Contract Simulator — demo (fictional contract) (2026-12-17)\nMonthly %.2f · %d months · escalation %.1f%%/yr · discount %.1f%% · late fee %.1f%%\n\n",
		r.Input.Monthly, r.Input.Months, r.Input.EscalationPct, r.Input.DiscountPct, r.Input.LateFeePct)
	for _, i := range r.Items {
		s += fmt.Sprintf("  %-13s total %10.2f  %s\n", i.Name, i.Total, i.Detail)
	}
	s += fmt.Sprintf("\nSpread conservative-optimistic: %.2f\n", r.Summary["spread"])
	return s
}
func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "demo":
		fmt.Print(report(Demo()))
	case "--version":
		fmt.Println("ara1264 1.0.0")
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(GraficoSVG())
		}
	case "simulate":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1264 simulate <scenario.json> [--json]")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		r, err := ParseInput(data)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		if len(args) > 2 && args[2] == "--json" {
			b, _ := json.MarshalIndent(r, "", "  ")
			fmt.Println(string(b))
		} else {
			fmt.Print(report(r))
		}
	case "serve":
		mux := http.NewServeMux()
		mux.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {
			if req.URL.Path != "/" {
				http.NotFound(w, req)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, pageHTML)
		})
		mux.HandleFunc("/api/health", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"ok":true,"agente":"ara1264","porta":12640}`)
		})
		mux.HandleFunc("/api/demo", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(Demo())
		})
		mux.HandleFunc("/api/analyze", func(w http.ResponseWriter, req *http.Request) {
			if req.Method != http.MethodPost {
				http.Error(w, `{"error":"POST only"}`, 405)
				return
			}
			body, _ := io.ReadAll(io.LimitReader(req.Body, 1<<20))
			r, err := ParseInput(body)
			w.Header().Set("Content-Type", "application/json")
			if err != nil {
				w.WriteHeader(400)
				json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
				return
			}
			json.NewEncoder(w).Encode(r)
		})
		fmt.Printf("ARA 1264 at http://127.0.0.1:%d/\n", port)
		if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), mux); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", cmd)
		os.Exit(2)
	}
}
