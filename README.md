# ARA 462 · Âncora

![ARA 462 Âncora em ação: a balança tombando para o lado dos assets](assets/demo.gif)

![Logo do ARA 462](assets/logo.svg)

**Cada kilobyte, pesado na balança.**

O Âncora é o agente especialista da família ARA 4xx que audita o **peso dos assets web** de uma pasta local (`dist/`, `build/`, o site exportado) e compara com **orçamentos de performance** por categoria e no total. Ele roda 100% na sua máquina: **nenhuma rede, nenhum código auditado é executado** — só lê arquivos.

## O que ele pesa e aponta

- **Classificação** de cada asset: JavaScript, CSS, imagens, fontes, vídeo, HTML e outros.
- **Bytes crus e estimativa gzip local** (comprime de verdade, na máquina; imagem/fonte/vídeo não ganham ganho prometido).
- **Orçamentos** por categoria e total, com o estouro em bytes — padrões: total 3,00 MB; JS 500,0 kB; CSS 100,0 kB; imagens 800,0 kB; fontes 120,0 kB; vídeo 2,00 MB; HTML 100,0 kB.
- **Imagens duplicadas por hash** (SHA-256), com o desperdício somado.
- **Imagem gigante** (> 500,0 kB) **sem variante responsiva aparente** (`foto-480.jpg`, `foto@2x.jpg`…).
- **Fonte TTF/OTF sem woff2** ao lado (sem subset aparente).
- **JS/CSS não minificado aparente** (arquivo grande, linhas curtas de código-fonte).
- **Assets órfãos**: nenhum HTML/CSS/JS/JSON local menciona o nome do arquivo — heurística com evidência, não sentença.
- **Maiores culpados** primeiro e **economia estimada** detalhada por tipo de corte.
- **Veredito do balconista**: `EQUILIBRADA`, `PESADA` ou `TOMBANDO`.

## Demo (site fictício embutido)

```sh
./bin/ara462 demo
```

A demo gera localmente a “Mercearia Exemplo” — JS pesado, imagem gigante duplicada, fonte TTF, asset órfão — e pesa:

```text
ARA 462 Âncora — pesagem de site fictício da demo (Mercearia Exemplo)
Veredito: TOMBANDO · 10 arquivos · total 7,39 MB (gzip estimado 6,27 MB) · orçamento 3,00 MB · ESTOURO de 4,39 MB

Por categoria (prato da balança):
  JavaScript    3 arq.     1,35 MB  gzip   313,8 kB  orçamento   500,0 kB  ESTOURO 850,0 kB
  CSS           1 arq.     96,0 kB  gzip     4,8 kB  orçamento   100,0 kB
  Imagens       3 arq.     2,94 MB  gzip    2,94 MB  orçamento   800,0 kB  ESTOURO 2,14 MB
  Fontes        1 arq.    210,0 kB  gzip   210,0 kB  orçamento   120,0 kB  ESTOURO 90,0 kB
  Vídeo         1 arq.     2,80 MB  gzip    2,80 MB  orçamento    2,00 MB  ESTOURO 800,0 kB
  HTML          1 arq.       425 B  gzip      275 B  orçamento   100,0 kB

Maiores culpados (etiquetas mais pesadas):
     2,80 MB  video/intro.mp4              [video]
     1,45 MB  img/hero-copia.jpg           [imagem] — duplicado; imagem gigante sem variante responsiva aparente; órfão
     1,45 MB  img/hero.jpg                 [imagem] — duplicado; imagem gigante sem variante responsiva aparente
    720,0 kB  js/vendor.js                 [js]
    480,0 kB  js/app.js                    [js]
    210,0 kB  fontes/fonte.ttf             [fonte] — fonte sem woff2 (sem subset aparente)
    150,0 kB  js/esquecido.js              [js] — órfão
     96,0 kB  css/estilo.css               [css] — não minificado aparente

Duplicados por hash:
  img/hero-copia.jpg, img/hero.jpg × 2 cópias de 1,45 MB — desperdício 1,45 MB

Órfãos (sem referência local aparente): img/hero-copia.jpg, js/esquecido.js

Economia estimada: 4,05 MB (duplicados 1,45 MB · fonte woff2 (estimativa de 60%) 126,0 kB · imagem responsiva (estimativa de 60%) 870,0 kB · órfãos 1,60 MB)
```

![Print da balança com os valores da demo](assets/print.png)

![Gráfico de peso por categoria contra o orçamento](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+ (só a biblioteca padrão; `go.mod` sem dependências). O lançador compila o binário na primeira chamada.

```sh
./bin/ara462 demo                          # pesa o site fictício embutido
./bin/ara462 scan dist                     # pesa uma pasta local
./bin/ara462 scan dist --json              # relatório em JSON
./bin/ara462 scan dist --orcamento-total 1500000
./bin/ara462 serve                         # balança web em 127.0.0.1:4620
./bin/ara462 grafico assets/grafico.svg    # regenera o gráfico (byte a byte)
./bin/ara462 help
```

Exemplo mínimo incluído:

```sh
./bin/ara462 scan exemplos/site
# Veredito: PESADA · 4 arquivos · total 455 B · órfão: js/esquecido.js
```

Ou via Makefile: `make test`, `make demo`, `make serve`, `make grafico`, `make check`.

## Balança web e API

`./bin/ara462 serve` abre **somente em `127.0.0.1:4620`** a balança antiga da mercearia: travessão de latão com dois pratos em correntes que **inclina conforme o estouro do orçamento**, quadro de giz com a pesagem, **pesos de ferro por categoria** (clique num peso para filtrar) e **etiquetas de papelão amarradas com barbante** para cada asset, carimbadas com os achados. Sem CDN e sem fontes externas: funciona offline.

API JSON:

| Rota | Método | O que faz |
| --- | --- | --- |
| `/` | GET | a balança (HTML) |
| `/api/demo` | GET | relatório da demo em JSON |
| `/api/scan` | POST | `{"pasta": "/caminho/dist", "orcamento_total": 1500000}` → relatório |

Erros seguem o padrão da família: `400` para pedido inválido, `404` para rota desconhecida, `405` para método errado — sempre em JSON.

## Testes

```sh
make test   # go vet + go test ./... -count=1
```

12 testes cobrem classificação, formatação pt-BR, gzip, os **valores-âncora da demo** (total 7.394.425 bytes, estouro 4.394.425, economia 4.046.000, duplicado de 1,45 MB, órfãos `img/hero-copia.jpg` e `js/esquecido.js`), variante responsiva, fonte com woff2, orçamento customizado, gráfico determinístico, API (200/400/404/405) e página sem referências externas.

## Estrutura

```text
ancora.go        núcleo: classificação, gzip, orçamentos, duplicados, órfãos
demo.go          site fictício determinístico da demo
main.go          CLI demo/scan/serve/grafico/help
web.go           servidor 127.0.0.1:4620 e API JSON
pagina.go        a balança de mercearia (HTML/CSS/JS offline)
grafico.go       assets/grafico.svg gerado pelo próprio código
ancora_test.go   testes com valores-âncora
bin/ara462       lançador (compila na primeira chamada)
exemplos/site/   site mínimo para scan
tools/make_assets.py  gera demo.gif e print.png (820×460) com PIL
assets/          logo.svg, grafico.svg, demo.gif, print.png
```

## Limitações honestas

- **Gzip é estimativa local**: comprimimos o arquivo aqui, mas o servidor real pode usar brotli, outro nível, ou não comprimir — trate como ordem de grandeza.
- **Órfão é heurística**: procuramos o nome do arquivo no texto local; referência montada em runtime, via CDN ou por convenção de framework pode escapar — confira antes de apagar.
- **Não minificado** e **variante responsiva** também são aparências (linhas curtas; sufixos `-480`/`@2x`), não provas.
- A **economia estimada** soma cortes independentes com estimativas de 60% para imagem responsiva e fonte woff2; não é promessa de resultado.
- Pastas `.git` e `node_modules` são ignoradas na varredura.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
