package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const ajuda = `ARA 462 Âncora — auditor local de peso de assets web
Cada kilobyte, pesado na balança.

Uso:
  ara462 demo                      pesa o site fictício embutido
  ara462 scan <pasta> [--json] [--orcamento-total <bytes>]
                                   pesa uma pasta local (dist/build/site)
  ara462 serve [--porta 4620]      balança web em 127.0.0.1:4620
  ara462 grafico [caminho.svg]     gera o gráfico de categorias
  ara462 help                      esta ajuda

Tudo local: nenhuma rede, nenhum código auditado é executado.
`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "help", "--help", "-h":
		fmt.Print(ajuda)
		return nil
	case "demo":
		return rodarDemo()
	case "scan":
		return rodarScan(args[1:])
	case "serve":
		porta := 4620
		for i := 1; i < len(args); i++ {
			if args[i] == "--porta" && i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err != nil || p < 1 || p > 65535 {
					return fmt.Errorf("porta inválida: %s", args[i+1])
				}
				porta = p
				i++
			} else {
				return fmt.Errorf("argumento desconhecido: %s", args[i])
			}
		}
		return servir(porta)
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		return gerarGrafico(destino)
	default:
		fmt.Print(ajuda)
		return fmt.Errorf("comando desconhecido: %s", args[0])
	}
}

func rodarScan(args []string) error {
	var pasta string
	jsonSaida := false
	orc := OrcamentosPadrao()
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--json":
			jsonSaida = true
		case args[i] == "--orcamento-total" && i+1 < len(args):
			v, err := strconv.ParseInt(strings.ReplaceAll(args[i+1], "_", ""), 10, 64)
			if err != nil || v <= 0 {
				return fmt.Errorf("orçamento inválido: %s", args[i+1])
			}
			orc.Total = v
			i++
		case strings.HasPrefix(args[i], "--"):
			return fmt.Errorf("argumento desconhecido: %s", args[i])
		case pasta == "":
			pasta = args[i]
		default:
			return fmt.Errorf("argumento inesperado: %s", args[i])
		}
	}
	if pasta == "" {
		return fmt.Errorf("uso: ara462 scan <pasta> [--json] [--orcamento-total <bytes>]")
	}
	r, err := Analisar(pasta, orc)
	if err != nil {
		return err
	}
	if jsonSaida {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(r)
	}
	imprimirRelatorio(r)
	return nil
}
