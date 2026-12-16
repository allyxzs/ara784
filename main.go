package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const versao = "1.0.0"
const porta = 7840

func uso() {
	fmt.Print(`ARA 784 — Fila de Jobs (fila de banco com senhas e guichês)
Jobs assíncronos com prioridade, retry com backoff e dead letter. Nada sai da máquina.

Uso:
  ara784 demo                 expediente determinístico de exemplo
  ara784 fila [arquivo.json]  processa uma fila (sem arquivo: stdin)
  ara784 fila --json arq      relatório em JSON
  ara784 grafico [arquivo]    gera assets/grafico.svg (ou stdout)
  ara784 serve                interface web em http://127.0.0.1:7840
  ara784 --version | --help
`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "-v":
		fmt.Println("ara784", versao)
	case "--help", "-h", "ajuda":
		uso()
	case "demo":
		fmt.Print(RelatorioDemo().ResumoTexto())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(GraficoSVG())
		}
	case "fila":
		rest := args[1:]
		jsonOut := false
		if len(rest) > 0 && rest[0] == "--json" {
			jsonOut = true
			rest = rest[1:]
		}
		var dados []byte
		var err error
		if len(rest) > 0 && rest[0] != "-" {
			dados, err = os.ReadFile(rest[0])
		} else {
			dados, err = io.ReadAll(os.Stdin)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro ao ler fila:", err)
			os.Exit(1)
		}
		var cfg Config
		if err := json.Unmarshal(dados, &cfg); err != nil {
			fmt.Fprintln(os.Stderr, "JSON inválido:", err)
			os.Exit(1)
		}
		rel, err := Processar(cfg)
		if err != nil {
			fmt.Fprintln(os.Stderr, "fila inválida:", err)
			os.Exit(1)
		}
		if jsonOut {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(rel)
		} else {
			fmt.Print(rel.ResumoTexto())
		}
		if rel.DeadLetter > 0 {
			os.Exit(2)
		}
	case "serve":
		if err := Servir(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", args[0])
		uso()
		os.Exit(1)
	}
}
