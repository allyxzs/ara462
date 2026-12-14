package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// graficoSVG desenha, a partir da demo, o peso por categoria contra
// o orçamento — determinístico, regenerável byte a byte.
func graficoSVG() (string, error) {
	r, err := relatorioDemo()
	if err != nil {
		return "", err
	}
	const largura, altura = 820, 460
	var maior int64 = 1
	for _, c := range r.Categorias {
		if c.Bytes > maior {
			maior = c.Bytes
		}
		if c.Orcamento > maior {
			maior = c.Orcamento
		}
	}
	cores := map[string]string{
		CatJS: "#b8860b", CatCSS: "#5b7a4a", CatImagem: "#a33b2e",
		CatFonte: "#6b4a8a", CatVideo: "#33566e", CatHTML: "#8a6d3b", CatOutro: "#777777",
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n",
		largura, altura, largura, altura)
	sb.WriteString(`<rect width="820" height="460" fill="#f4ead2"/>` + "\n")
	sb.WriteString(`<text x="40" y="48" font-family="Georgia, serif" font-size="26" fill="#3a2c1c">ARA 462 Âncora — peso por categoria (demo)</text>` + "\n")
	fmt.Fprintf(&sb, `<text x="40" y="76" font-family="Georgia, serif" font-size="15" fill="#6b573a">total %s · orçamento %s · veredito %s · a marca tracejada é o orçamento</text>`+"\n",
		FormatarBytes(r.TotalBytes), FormatarBytes(r.OrcamentoTotal), r.Veredito)
	y := 110
	for _, c := range r.Categorias {
		if c.Arquivos == 0 {
			continue
		}
		largBarra := int(float64(c.Bytes) / float64(maior) * 470)
		xOrc := 210 + int(float64(c.Orcamento)/float64(maior)*470)
		fmt.Fprintf(&sb, `<text x="40" y="%d" font-family="Georgia, serif" font-size="15" fill="#3a2c1c">%s</text>`+"\n", y+16, c.Rotulo)
		fmt.Fprintf(&sb, `<rect x="210" y="%d" width="%d" height="22" fill="%s"/>`+"\n", y, largBarra, cores[c.Categoria])
		fmt.Fprintf(&sb, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#3a2c1c" stroke-width="2" stroke-dasharray="4 3"/>`+"\n",
			xOrc, y-3, xOrc, y+25)
		fmt.Fprintf(&sb, `<text x="%d" y="%d" font-family="Georgia, serif" font-size="14" fill="#3a2c1c">%s</text>`+"\n",
			218+largBarra, y+16, FormatarBytes(c.Bytes))
		y += 44
	}
	fmt.Fprintf(&sb, `<text x="40" y="%d" font-family="Georgia, serif" font-size="14" fill="#6b573a">economia estimada %s · duplicados %d grupo(s) · órfãos %d</text>`+"\n",
		y+16, FormatarBytes(r.Economia), len(r.Duplicados), len(r.Orfaos))
	sb.WriteString("</svg>\n")
	return sb.String(), nil
}

func gerarGrafico(destino string) error {
	svg, err := graficoSVG()
	if err != nil {
		return err
	}
	if dir := filepath.Dir(destino); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	if err := os.WriteFile(destino, []byte(svg), 0o644); err != nil {
		return err
	}
	fmt.Println("gráfico escrito em", destino)
	return nil
}
