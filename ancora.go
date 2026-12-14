package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Categorias de asset reconhecidas pela balança.
const (
	CatJS     = "js"
	CatCSS    = "css"
	CatImagem = "imagem"
	CatFonte  = "fonte"
	CatVideo  = "video"
	CatHTML   = "html"
	CatOutro  = "outro"
)

var ordemCategorias = []string{CatJS, CatCSS, CatImagem, CatFonte, CatVideo, CatHTML, CatOutro}

var rotuloCategoria = map[string]string{
	CatJS: "JavaScript", CatCSS: "CSS", CatImagem: "Imagens", CatFonte: "Fontes",
	CatVideo: "Vídeo", CatHTML: "HTML", CatOutro: "Outros",
}

// Orcamentos em bytes crus, por categoria e total.
type Orcamentos struct {
	Total     int64            `json:"total"`
	Categoria map[string]int64 `json:"categoria"`
}

func OrcamentosPadrao() Orcamentos {
	return Orcamentos{
		Total: 3_000_000,
		Categoria: map[string]int64{
			CatJS: 500_000, CatCSS: 100_000, CatImagem: 800_000,
			CatFonte: 120_000, CatVideo: 2_000_000, CatHTML: 100_000, CatOutro: 200_000,
		},
	}
}

type Asset struct {
	Caminho      string   `json:"caminho"`
	Categoria    string   `json:"categoria"`
	Bytes        int64    `json:"bytes"`
	Gzip         int64    `json:"gzip_estimado"`
	Hash         string   `json:"hash"`
	Referenciado bool     `json:"referenciado"`
	Achados      []string `json:"achados"`
}

type ResumoCategoria struct {
	Categoria string `json:"categoria"`
	Rotulo    string `json:"rotulo"`
	Arquivos  int    `json:"arquivos"`
	Bytes     int64  `json:"bytes"`
	Gzip      int64  `json:"gzip_estimado"`
	Orcamento int64  `json:"orcamento"`
	Estouro   int64  `json:"estouro"`
}

type GrupoDuplicado struct {
	Hash        string   `json:"hash"`
	Bytes       int64    `json:"bytes_cada"`
	Arquivos    []string `json:"arquivos"`
	Desperdicio int64    `json:"desperdicio"`
}

type Relatorio struct {
	Raiz            string            `json:"raiz"`
	Arquivos        int               `json:"arquivos"`
	TotalBytes      int64             `json:"total_bytes"`
	TotalGzip       int64             `json:"total_gzip_estimado"`
	OrcamentoTotal  int64             `json:"orcamento_total"`
	EstouroTotal    int64             `json:"estouro_total"`
	Categorias      []ResumoCategoria `json:"categorias"`
	Assets          []Asset           `json:"assets"`
	Duplicados      []GrupoDuplicado  `json:"duplicados"`
	Orfaos          []string          `json:"orfaos"`
	Economia        int64             `json:"economia_estimada"`
	DetalheEconomia map[string]int64  `json:"detalhe_economia"`
	Veredito        string            `json:"veredito"`
}

func classificar(nome string) string {
	ext := strings.ToLower(filepath.Ext(nome))
	switch ext {
	case ".js", ".mjs", ".cjs":
		return CatJS
	case ".css":
		return CatCSS
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".avif", ".svg", ".ico", ".bmp":
		return CatImagem
	case ".woff", ".woff2", ".ttf", ".otf", ".eot":
		return CatFonte
	case ".mp4", ".webm", ".mov", ".m4v":
		return CatVideo
	case ".html", ".htm":
		return CatHTML
	default:
		return CatOutro
	}
}

func ehTexto(cat string, nome string) bool {
	if cat == CatJS || cat == CatCSS || cat == CatHTML {
		return true
	}
	ext := strings.ToLower(filepath.Ext(nome))
	return ext == ".svg" || ext == ".json" || ext == ".txt" || ext == ".xml" || ext == ".map"
}

// gzipEstimado comprime de verdade, localmente; binário já comprimido
// (imagem, fonte, vídeo) fica com o tamanho cru, sem ganho prometido.
func gzipEstimado(dados []byte, cat, nome string) int64 {
	if !ehTexto(cat, nome) {
		return int64(len(dados))
	}
	var buf bytes.Buffer
	w, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	w.Write(dados)
	w.Close()
	if int64(buf.Len()) > int64(len(dados)) {
		return int64(len(dados)) // arquivo miúdo não se serve gzipado
	}
	return int64(buf.Len())
}

func hashDe(dados []byte) string {
	h := sha256.Sum256(dados)
	return hex.EncodeToString(h[:])[:12]
}

// naoMinificado: heurística — arquivo grande com linhas curtas e
// indentação típica de código-fonte, não de bundle minificado.
func naoMinificado(dados []byte) bool {
	if len(dados) < 10_000 {
		return false
	}
	linhas := bytes.Count(dados, []byte("\n")) + 1
	media := len(dados) / linhas
	return media < 80
}

type arquivoLido struct {
	rel   string
	dados []byte
	asset Asset
}

// Analisar varre a pasta (só leitura) e pesa cada asset.
func Analisar(raiz string, orc Orcamentos) (*Relatorio, error) {
	info, err := os.Stat(raiz)
	if err != nil {
		return nil, fmt.Errorf("pasta não encontrada: %s", raiz)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("não é uma pasta: %s", raiz)
	}
	var lidos []*arquivoLido
	err = filepath.WalkDir(raiz, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		dados, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(raiz, p)
		rel = filepath.ToSlash(rel)
		cat := classificar(rel)
		lidos = append(lidos, &arquivoLido{rel: rel, dados: dados, asset: Asset{
			Caminho: rel, Categoria: cat, Bytes: int64(len(dados)),
			Gzip: gzipEstimado(dados, cat, rel), Hash: hashDe(dados),
			Achados: []string{},
		}})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(lidos, func(i, j int) bool { return lidos[i].rel < lidos[j].rel })

	// Referências: procura o nome-base de cada asset no texto dos
	// arquivos de texto (HTML/CSS/JS/JSON), fora dele mesmo.
	textos := map[string]string{}
	for _, l := range lidos {
		if ehTexto(l.asset.Categoria, l.rel) {
			textos[l.rel] = string(l.dados)
		}
	}
	existe := map[string]bool{}
	for _, l := range lidos {
		existe[l.rel] = true
	}
	for _, l := range lidos {
		if l.asset.Categoria == CatHTML {
			l.asset.Referenciado = true // página de entrada
			continue
		}
		base := filepath.Base(l.rel)
		for outro, txt := range textos {
			if outro != l.rel && strings.Contains(txt, base) {
				l.asset.Referenciado = true
				break
			}
		}
	}

	rel := &Relatorio{Raiz: raiz, OrcamentoTotal: orc.Total,
		Duplicados: []GrupoDuplicado{}, Orfaos: []string{},
		DetalheEconomia: map[string]int64{}}

	// Duplicados por hash.
	porHash := map[string][]*arquivoLido{}
	for _, l := range lidos {
		if l.asset.Bytes > 0 {
			porHash[l.asset.Hash] = append(porHash[l.asset.Hash], l)
		}
	}
	var hashes []string
	for h, g := range porHash {
		if len(g) > 1 {
			hashes = append(hashes, h)
		}
	}
	sort.Strings(hashes)
	for _, h := range hashes {
		g := porHash[h]
		grupo := GrupoDuplicado{Hash: h, Bytes: g[0].asset.Bytes,
			Desperdicio: g[0].asset.Bytes * int64(len(g)-1)}
		for _, l := range g {
			grupo.Arquivos = append(grupo.Arquivos, l.rel)
			l.asset.Achados = append(l.asset.Achados, "duplicado")
		}
		rel.Duplicados = append(rel.Duplicados, grupo)
		rel.DetalheEconomia["duplicados"] += grupo.Desperdicio
	}

	responsivaContada := map[string]bool{}
	for _, l := range lidos {
		a := &l.asset
		rel.TotalBytes += a.Bytes
		rel.TotalGzip += a.Gzip
		if !a.Referenciado {
			a.Achados = append(a.Achados, "órfão")
			rel.Orfaos = append(rel.Orfaos, a.Caminho)
			rel.DetalheEconomia["órfãos"] += a.Bytes
		}
		if a.Categoria == CatImagem && a.Bytes > 500_000 && !temVarianteResponsiva(a.Caminho, existe) {
			a.Achados = append(a.Achados, "imagem gigante sem variante responsiva aparente")
			if !responsivaContada[a.Hash] { // cópia duplicada não conta duas vezes
				responsivaContada[a.Hash] = true
				rel.DetalheEconomia["imagem responsiva (estimativa de 60%)"] += a.Bytes * 60 / 100
			}
		}
		ext := strings.ToLower(filepath.Ext(a.Caminho))
		if a.Categoria == CatFonte && (ext == ".ttf" || ext == ".otf") {
			semExt := strings.TrimSuffix(a.Caminho, filepath.Ext(a.Caminho))
			if !existe[semExt+".woff2"] {
				a.Achados = append(a.Achados, "fonte sem woff2 (sem subset aparente)")
				rel.DetalheEconomia["fonte woff2 (estimativa de 60%)"] += a.Bytes * 60 / 100
			}
		}
		if (a.Categoria == CatJS || a.Categoria == CatCSS) && naoMinificado(l.dados) {
			a.Achados = append(a.Achados, "não minificado aparente")
		}
		sort.Strings(a.Achados)
	}
	sort.Strings(rel.Orfaos)

	for _, cat := range ordemCategorias {
		resumo := ResumoCategoria{Categoria: cat, Rotulo: rotuloCategoria[cat],
			Orcamento: orc.Categoria[cat]}
		for _, l := range lidos {
			if l.asset.Categoria == cat {
				resumo.Arquivos++
				resumo.Bytes += l.asset.Bytes
				resumo.Gzip += l.asset.Gzip
			}
		}
		if resumo.Bytes > resumo.Orcamento {
			resumo.Estouro = resumo.Bytes - resumo.Orcamento
		}
		rel.Categorias = append(rel.Categorias, resumo)
	}

	rel.Arquivos = len(lidos)
	for _, l := range lidos {
		rel.Assets = append(rel.Assets, l.asset)
	}
	sort.Slice(rel.Assets, func(i, j int) bool {
		if rel.Assets[i].Bytes != rel.Assets[j].Bytes {
			return rel.Assets[i].Bytes > rel.Assets[j].Bytes
		}
		return rel.Assets[i].Caminho < rel.Assets[j].Caminho
	})
	if rel.TotalBytes > orc.Total {
		rel.EstouroTotal = rel.TotalBytes - orc.Total
	}
	for _, v := range rel.DetalheEconomia {
		rel.Economia += v
	}
	switch {
	case rel.EstouroTotal == 0 && len(rel.Duplicados) == 0 && len(rel.Orfaos) == 0:
		rel.Veredito = "EQUILIBRADA"
	case rel.EstouroTotal > orc.Total:
		rel.Veredito = "TOMBANDO"
	default:
		rel.Veredito = "PESADA"
	}
	return rel, nil
}

// temVarianteResponsiva procura irmãs como foto-480.jpg, foto@2x.jpg
// ou foto-768w.jpg ao lado da imagem.
func temVarianteResponsiva(caminho string, existe map[string]bool) bool {
	ext := filepath.Ext(caminho)
	base := strings.TrimSuffix(caminho, ext)
	for outro := range existe {
		if outro == caminho || !strings.HasPrefix(outro, base) {
			continue
		}
		// Sufixo precisa parecer tamanho: -480, -768w, @2x (não -copia).
		resto := strings.TrimSuffix(strings.TrimPrefix(outro, base), filepath.Ext(outro))
		if len(resto) >= 2 && (resto[0] == '-' || resto[0] == '@') &&
			resto[1] >= '0' && resto[1] <= '9' {
			return true
		}
	}
	return false
}

// FormatarBytes em pt-BR: 1,45 MB, 480,0 kB, 812 B.
func FormatarBytes(n int64) string {
	switch {
	case n >= 1_000_000:
		return strings.Replace(fmt.Sprintf("%.2f MB", float64(n)/1e6), ".", ",", 1)
	case n >= 1_000:
		return strings.Replace(fmt.Sprintf("%.1f kB", float64(n)/1e3), ".", ",", 1)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func imprimirRelatorio(r *Relatorio) {
	fmt.Printf("ARA 462 Âncora — pesagem de %s\n", r.Raiz)
	fmt.Printf("Veredito: %s · %d arquivos · total %s (gzip estimado %s) · orçamento %s",
		r.Veredito, r.Arquivos, FormatarBytes(r.TotalBytes), FormatarBytes(r.TotalGzip),
		FormatarBytes(r.OrcamentoTotal))
	if r.EstouroTotal > 0 {
		fmt.Printf(" · ESTOURO de %s", FormatarBytes(r.EstouroTotal))
	}
	fmt.Println()
	fmt.Println("\nPor categoria (prato da balança):")
	for _, c := range r.Categorias {
		if c.Arquivos == 0 {
			continue
		}
		linha := fmt.Sprintf("  %-12s %2d arq.  %10s  gzip %10s  orçamento %10s",
			c.Rotulo, c.Arquivos, FormatarBytes(c.Bytes), FormatarBytes(c.Gzip),
			FormatarBytes(c.Orcamento))
		if c.Estouro > 0 {
			linha += fmt.Sprintf("  ESTOURO %s", FormatarBytes(c.Estouro))
		}
		fmt.Println(linha)
	}
	fmt.Println("\nMaiores culpados (etiquetas mais pesadas):")
	limite := 8
	if len(r.Assets) < limite {
		limite = len(r.Assets)
	}
	for _, a := range r.Assets[:limite] {
		fmt.Printf("  %10s  %-28s [%s]", FormatarBytes(a.Bytes), a.Caminho, a.Categoria)
		if len(a.Achados) > 0 {
			fmt.Printf(" — %s", strings.Join(a.Achados, "; "))
		}
		fmt.Println()
	}
	if len(r.Duplicados) > 0 {
		fmt.Println("\nDuplicados por hash:")
		for _, g := range r.Duplicados {
			fmt.Printf("  %s × %d cópias de %s — desperdício %s\n",
				strings.Join(g.Arquivos, ", "), len(g.Arquivos),
				FormatarBytes(g.Bytes), FormatarBytes(g.Desperdicio))
		}
	}
	if len(r.Orfaos) > 0 {
		fmt.Printf("\nÓrfãos (sem referência local aparente): %s\n", strings.Join(r.Orfaos, ", "))
	}
	if r.Economia > 0 {
		fmt.Printf("\nEconomia estimada: %s", FormatarBytes(r.Economia))
		var chaves []string
		for k := range r.DetalheEconomia {
			chaves = append(chaves, k)
		}
		sort.Strings(chaves)
		var partes []string
		for _, k := range chaves {
			partes = append(partes, fmt.Sprintf("%s %s", k, FormatarBytes(r.DetalheEconomia[k])))
		}
		fmt.Printf(" (%s)\n", strings.Join(partes, " · "))
	}
}
