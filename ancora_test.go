package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClassificar(t *testing.T) {
	casos := map[string]string{
		"app.js": CatJS, "x.mjs": CatJS, "estilo.css": CatCSS,
		"foto.JPG": CatImagem, "logo.svg": CatImagem, "f.woff2": CatFonte,
		"f.ttf": CatFonte, "v.mp4": CatVideo, "index.html": CatHTML,
		"dados.json": CatOutro, "sem-extensao": CatOutro,
	}
	for nome, esperado := range casos {
		if got := classificar(nome); got != esperado {
			t.Errorf("classificar(%q) = %q, esperado %q", nome, got, esperado)
		}
	}
}

func TestFormatarBytes(t *testing.T) {
	casos := map[int64]string{812: "812 B", 480_000: "480,0 kB", 1_450_000: "1,45 MB", 3_000_000: "3,00 MB"}
	for n, esperado := range casos {
		if got := FormatarBytes(n); got != esperado {
			t.Errorf("FormatarBytes(%d) = %q, esperado %q", n, got, esperado)
		}
	}
}

func TestGzipTextoEncolheBinarioNao(t *testing.T) {
	texto := []byte(strings.Repeat("function soma(a,b){return a+b} ", 2000))
	if g := gzipEstimado(texto, CatJS, "app.js"); g >= int64(len(texto))/2 {
		t.Errorf("gzip de JS repetitivo deveria encolher muito: %d de %d", g, len(texto))
	}
	binario := bytesDeterministicos(50_000, 7)
	if g := gzipEstimado(binario, CatImagem, "foto.jpg"); g != 50_000 {
		t.Errorf("imagem não ganha gzip prometido: %d", g)
	}
}

func TestDemoValoresAncora(t *testing.T) {
	r, err := relatorioDemo()
	if err != nil {
		t.Fatal(err)
	}
	if r.Arquivos != 10 {
		t.Errorf("arquivos = %d, esperado 10", r.Arquivos)
	}
	if r.TotalBytes != 7_394_425 {
		t.Errorf("total = %d, esperado 7394425", r.TotalBytes)
	}
	if r.OrcamentoTotal != 3_000_000 || r.EstouroTotal != 4_394_425 {
		t.Errorf("orçamento/estouro = %d/%d", r.OrcamentoTotal, r.EstouroTotal)
	}
	if r.Veredito != "TOMBANDO" {
		t.Errorf("veredito = %q", r.Veredito)
	}
	if len(r.Duplicados) != 1 || r.Duplicados[0].Desperdicio != 1_450_000 {
		t.Errorf("duplicados = %+v", r.Duplicados)
	}
	orfaos := strings.Join(r.Orfaos, ",")
	if orfaos != "img/hero-copia.jpg,js/esquecido.js" {
		t.Errorf("órfãos = %q", orfaos)
	}
	if r.Economia != 4_046_000 {
		t.Errorf("economia = %d, esperado 4046000 (%v)", r.Economia, r.DetalheEconomia)
	}
	porCat := map[string]ResumoCategoria{}
	for _, c := range r.Categorias {
		porCat[c.Categoria] = c
	}
	if porCat[CatJS].Bytes != 1_350_000 || porCat[CatJS].Estouro != 850_000 {
		t.Errorf("JS = %+v", porCat[CatJS])
	}
	if porCat[CatImagem].Bytes != 2_938_000 || porCat[CatVideo].Bytes != 2_800_000 {
		t.Errorf("imagem/vídeo = %+v %+v", porCat[CatImagem], porCat[CatVideo])
	}
	if porCat[CatCSS].Estouro != 0 || porCat[CatFonte].Estouro != 90_000 {
		t.Errorf("css/fonte = %+v %+v", porCat[CatCSS], porCat[CatFonte])
	}
	// Maior culpado primeiro.
	if r.Assets[0].Caminho != "video/intro.mp4" {
		t.Errorf("maior asset = %q", r.Assets[0].Caminho)
	}
	achados := map[string][]string{}
	for _, a := range r.Assets {
		achados[a.Caminho] = a.Achados
	}
	tem := func(caminho, trecho string) bool {
		for _, x := range achados[caminho] {
			if strings.Contains(x, trecho) {
				return true
			}
		}
		return false
	}
	if !tem("img/hero.jpg", "gigante") || !tem("img/hero.jpg", "duplicado") {
		t.Errorf("hero achados = %v", achados["img/hero.jpg"])
	}
	if !tem("fontes/fonte.ttf", "woff2") {
		t.Errorf("fonte achados = %v", achados["fontes/fonte.ttf"])
	}
	if !tem("css/estilo.css", "não minificado") {
		t.Errorf("css achados = %v", achados["css/estilo.css"])
	}
	if tem("js/app.js", "não minificado") {
		t.Errorf("app.js minificado não deveria ser acusado: %v", achados["js/app.js"])
	}
}

func escrever(t *testing.T, raiz, rel string, dados []byte) {
	t.Helper()
	p := filepath.Join(raiz, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, dados, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScanPastaLeveEquilibrada(t *testing.T) {
	dir := t.TempDir()
	escrever(t, dir, "index.html", []byte(`<link href="a.css"><script src="a.js"></script>`))
	escrever(t, dir, "a.css", []byte("body{color:#111}"))
	escrever(t, dir, "a.js", []byte("console.log(1)"))
	r, err := Analisar(dir, OrcamentosPadrao())
	if err != nil {
		t.Fatal(err)
	}
	if r.Veredito != "EQUILIBRADA" || r.EstouroTotal != 0 || len(r.Orfaos) != 0 {
		t.Errorf("relatório = %+v", r)
	}
}

func TestVarianteResponsivaEvitaAcusacao(t *testing.T) {
	dir := t.TempDir()
	escrever(t, dir, "index.html", []byte(`<img src="foto.jpg" srcset="foto-480.jpg">`))
	escrever(t, dir, "foto.jpg", bytesDeterministicos(600_000, 1))
	escrever(t, dir, "foto-480.jpg", bytesDeterministicos(60_000, 2))
	r, err := Analisar(dir, OrcamentosPadrao())
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range r.Assets {
		for _, x := range a.Achados {
			if strings.Contains(x, "gigante") {
				t.Errorf("%s acusado apesar da variante: %v", a.Caminho, a.Achados)
			}
		}
	}
}

func TestFonteComWoff2NaoAcusa(t *testing.T) {
	dir := t.TempDir()
	escrever(t, dir, "index.html", []byte(`<link href="a.css">`))
	escrever(t, dir, "a.css", []byte(`@font-face{src:url(f.ttf)} @font-face{src:url(f.woff2)}`))
	escrever(t, dir, "f.ttf", bytesDeterministicos(100_000, 3))
	escrever(t, dir, "f.woff2", bytesDeterministicos(40_000, 4))
	r, err := Analisar(dir, OrcamentosPadrao())
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range r.Assets {
		for _, x := range a.Achados {
			if strings.Contains(x, "woff2") {
				t.Errorf("acusação indevida: %s %v", a.Caminho, a.Achados)
			}
		}
	}
}

func TestAnalisarErros(t *testing.T) {
	if _, err := Analisar(filepath.Join(t.TempDir(), "nada"), OrcamentosPadrao()); err == nil {
		t.Error("pasta inexistente deveria dar erro")
	}
	dir := t.TempDir()
	escrever(t, dir, "arquivo.txt", []byte("oi"))
	if _, err := Analisar(filepath.Join(dir, "arquivo.txt"), OrcamentosPadrao()); err == nil {
		t.Error("arquivo no lugar de pasta deveria dar erro")
	}
}

func TestOrcamentoCustomizado(t *testing.T) {
	r, err := relatorioDemo()
	if err != nil {
		t.Fatal(err)
	}
	orc := OrcamentosPadrao()
	orc.Total = 10_000_000
	dir, err := montarSiteDemo()
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	r2, err := Analisar(dir, orc)
	if err != nil {
		t.Fatal(err)
	}
	if r2.EstouroTotal != 0 || r2.TotalBytes != r.TotalBytes {
		t.Errorf("com orçamento folgado: estouro %d total %d", r2.EstouroTotal, r2.TotalBytes)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, err := graficoSVG()
	if err != nil {
		t.Fatal(err)
	}
	b, err := graficoSVG()
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Error("gráfico não é determinístico")
	}
	if !strings.HasSuffix(a, "</svg>\n") || !strings.Contains(a, "7,39 MB") {
		t.Error("gráfico sem newline final ou sem total da demo")
	}
}

func TestAPI(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/demo")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("GET /api/demo = %v %v", resp.StatusCode, err)
	}
	var r Relatorio
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if r.TotalBytes != 7_394_425 || r.Veredito != "TOMBANDO" {
		t.Errorf("api demo = %d %q", r.TotalBytes, r.Veredito)
	}

	resp, _ = http.Get(srv.URL + "/")
	if resp.StatusCode != 200 {
		t.Errorf("GET / = %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp, _ = http.Get(srv.URL + "/nada")
	if resp.StatusCode != 404 {
		t.Errorf("GET /nada = %d, esperado 404", resp.StatusCode)
	}
	resp.Body.Close()

	resp, _ = http.Post(srv.URL+"/api/demo", "application/json", strings.NewReader("{}"))
	if resp.StatusCode != 405 {
		t.Errorf("POST /api/demo = %d, esperado 405", resp.StatusCode)
	}
	resp.Body.Close()

	resp, _ = http.Post(srv.URL+"/api/scan", "application/json", strings.NewReader(`{}`))
	if resp.StatusCode != 400 {
		t.Errorf("POST /api/scan sem pasta = %d, esperado 400", resp.StatusCode)
	}
	resp.Body.Close()

	resp, _ = http.Post(srv.URL+"/api/scan", "application/json", strings.NewReader(`não-json`))
	if resp.StatusCode != 400 {
		t.Errorf("POST /api/scan inválido = %d, esperado 400", resp.StatusCode)
	}
	resp.Body.Close()

	dir := t.TempDir()
	escrever(t, dir, "index.html", []byte("<h1>oi</h1>"))
	corpo, _ := json.Marshal(map[string]any{"pasta": dir, "orcamento_total": 10})
	resp, _ = http.Post(srv.URL+"/api/scan", "application/json", strings.NewReader(string(corpo)))
	if resp.StatusCode != 200 {
		t.Fatalf("POST /api/scan = %d", resp.StatusCode)
	}
	var r2 Relatorio
	json.NewDecoder(resp.Body).Decode(&r2)
	resp.Body.Close()
	if r2.Arquivos != 1 || r2.OrcamentoTotal != 10 {
		t.Errorf("scan api = %+v", r2)
	}
}

func TestPaginaSemCDN(t *testing.T) {
	pagina := paginaHTML("{}")
	for _, proibido := range []string{"http://", "https://", "@import", "fonts.googleapis"} {
		if strings.Contains(pagina, proibido) {
			t.Errorf("página contém referência externa: %s", proibido)
		}
	}
	for _, esperado := range []string{"travessao", "etiqueta", "peso", "quadro-giz"} {
		if !strings.Contains(pagina, esperado) {
			t.Errorf("página sem %q", esperado)
		}
	}
}
