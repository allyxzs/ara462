package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Gerador pseudoaleatório determinístico (LCG) para o site fictício
// da demo: mesmos bytes em qualquer máquina, sem rede e sem relógio.
type lcg struct{ estado uint32 }

func (l *lcg) proximo() byte {
	l.estado = l.estado*1664525 + 1013904223
	return byte(l.estado >> 24)
}

func bytesDeterministicos(n int, semente uint32) []byte {
	l := &lcg{estado: semente}
	b := make([]byte, n)
	for i := range b {
		b[i] = l.proximo()
	}
	return b
}

// jsMinificado: linhas longas, como bundle de produção.
func jsMinificado(n int, semente uint32) []byte {
	l := &lcg{estado: semente}
	var sb strings.Builder
	for sb.Len() < n {
		fmt.Fprintf(&sb, "function f%d(a,b){return a*%d+b^%d}var v%d=f%d(%d,%d);",
			l.proximo(), l.proximo(), l.proximo(), l.proximo(), l.proximo(),
			l.proximo(), l.proximo())
	}
	return []byte(sb.String()[:n])
}

// cssFonte: linhas curtas e indentadas, como CSS não minificado.
func cssFonte(n int) []byte {
	var sb strings.Builder
	i := 0
	for sb.Len() < n {
		fmt.Fprintf(&sb, ".cartao-%d {\n  margin: %dpx;\n  padding: 12px;\n  color: #3a2c1c;\n}\n",
			i, i%24)
		i++
	}
	return []byte(sb.String()[:n])
}

const indexHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<title>Mercearia Exemplo</title>
<link rel="stylesheet" href="css/estilo.css">
</head>
<body>
<h1>Mercearia Exemplo</h1>
<img src="img/hero.jpg" alt="Fachada da mercearia">
<img src="img/thumb.png" alt="Produto em destaque">
<video src="video/intro.mp4" controls></video>
<script src="js/vendor.js"></script>
<script src="js/app.js"></script>
</body>
</html>
`

const estiloExtra = `@font-face {
  font-family: "Letra da Casa";
  src: url("../fontes/fonte.ttf");
}
body { font-family: "Letra da Casa", serif; }
`

// montarSiteDemo escreve o site fictício numa pasta temporária:
// JS pesado, imagem gigante duplicada, fonte TTF sem woff2,
// asset órfão e estouro de orçamento — tudo determinístico.
func montarSiteDemo() (string, error) {
	dir, err := os.MkdirTemp("", "ara462-demo-*")
	if err != nil {
		return "", err
	}
	hero := bytesDeterministicos(1_450_000, 462)
	arquivos := map[string][]byte{
		"index.html":         []byte(indexHTML),
		"js/app.js":          jsMinificado(480_000, 11),
		"js/vendor.js":       jsMinificado(720_000, 22),
		"js/esquecido.js":    jsMinificado(150_000, 33),
		"css/estilo.css":     append([]byte(estiloExtra), cssFonte(96_000-len(estiloExtra))...),
		"img/hero.jpg":       hero,
		"img/hero-copia.jpg": hero,
		"img/thumb.png":      bytesDeterministicos(38_000, 44),
		"fontes/fonte.ttf":   bytesDeterministicos(210_000, 55),
		"video/intro.mp4":    bytesDeterministicos(2_800_000, 66),
	}
	for rel, dados := range arquivos {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(p, dados, 0o644); err != nil {
			return "", err
		}
	}
	return dir, nil
}

func relatorioDemo() (*Relatorio, error) {
	dir, err := montarSiteDemo()
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	r, err := Analisar(dir, OrcamentosPadrao())
	if err != nil {
		return nil, err
	}
	r.Raiz = "site fictício da demo (Mercearia Exemplo)"
	return r, nil
}

func rodarDemo() error {
	r, err := relatorioDemo()
	if err != nil {
		return err
	}
	imprimirRelatorio(r)
	fmt.Println("\nSite fictício gerado localmente só para a pesagem; nada saiu da máquina.")
	return nil
}
