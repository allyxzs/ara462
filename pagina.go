package main

// paginaHTML: a balança antiga da mercearia. Travessão de latão com
// dois pratos em correntes (SVG desenhado à mão), pesos de ferro por
// categoria, etiquetas de papelão amarradas com barbante, balcão de
// madeira e quadro de giz. Sem CDN, sem fonte externa: 100% offline.
func paginaHTML(dadosJSON string) string {
	return `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 462 Âncora — balança de assets</title>
<style>
  * { box-sizing: border-box; }
  body {
    margin: 0; color: #3a2c1c;
    font-family: Georgia, "Times New Roman", serif;
    background:
      repeating-linear-gradient(90deg, #7a5a38 0 118px, #6e5132 118px 122px),
      #7a5a38;
  }
  .balcao {
    max-width: 1060px; margin: 0 auto; padding: 26px 22px 60px;
    background: linear-gradient(#8a683f, #7a5a38 240px);
    box-shadow: inset 0 0 90px rgba(40,24,8,.55);
    min-height: 100vh;
  }
  header { text-align: center; color: #f4ead2; }
  header h1 { margin: 0; font-size: 40px; letter-spacing: 2px; text-shadow: 0 2px 0 rgba(0,0,0,.35); }
  header .slogan { font-style: italic; margin: 4px 0 0; color: #e8d9b8; }
  .quadro-giz {
    margin: 20px auto 6px; max-width: 760px; padding: 14px 22px;
    background: #2e3a33; color: #f2f0e4; border: 10px solid #5d4326;
    border-radius: 3px; box-shadow: 0 6px 14px rgba(0,0,0,.4);
    font-family: "Segoe Print", "Bradley Hand", cursive;
  }
  .quadro-giz .linha { display: flex; justify-content: space-between; gap: 18px; padding: 2px 0; }
  .quadro-giz .estouro { color: #ffb59d; }
  .balanca { display: block; margin: 8px auto 0; width: min(680px, 96%); }
  #travessao { transform-origin: 340px 92px; transition: transform 1.1s cubic-bezier(.34,1.4,.5,1); }
  .veredito {
    text-align: center; font-size: 21px; margin: 2px 0 18px; color: #f4ead2;
    font-family: "Segoe Print", "Bradley Hand", cursive;
  }
  .veredito b { color: #ffd98a; }
  h2 { color: #f4ead2; font-size: 20px; margin: 26px 0 10px; letter-spacing: 1px; }
  .pesos { display: flex; flex-wrap: wrap; gap: 14px; align-items: flex-end; }
  .peso {
    cursor: pointer; border: none; color: #d8d8d8; text-align: center;
    font-family: Georgia, serif; padding: 0; background: none;
  }
  .peso .ferro {
    display: block; margin: 0 auto; border-radius: 46% 46% 8px 8px / 70% 70% 8px 8px;
    background: radial-gradient(ellipse at 35% 22%, #5a5a5a, #262626 68%);
    box-shadow: inset 0 -6px 10px rgba(0,0,0,.7), 0 4px 6px rgba(0,0,0,.45);
    color: #e8e8e8; font-weight: bold;
    display: flex; align-items: center; justify-content: center;
  }
  .peso .nome { display: block; margin-top: 5px; font-size: 13px; color: #f4ead2; }
  .peso.ativo .ferro { outline: 3px dashed #ffd98a; outline-offset: 3px; }
  .etiquetas { display: flex; flex-wrap: wrap; gap: 20px 16px; margin-top: 8px; }
  .etiqueta {
    position: relative; width: 232px; padding: 20px 14px 12px;
    background: linear-gradient(160deg, #e3c493, #d3ae72);
    border-radius: 2px 14px 2px 2px;
    box-shadow: 0 5px 9px rgba(0,0,0,.4);
    transform: rotate(-1.2deg);
  }
  .etiqueta:nth-child(3n) { transform: rotate(1.4deg); }
  .etiqueta:nth-child(4n) { transform: rotate(-.5deg); }
  .etiqueta::before {
    content: ""; position: absolute; top: 7px; left: 12px; width: 13px; height: 13px;
    border-radius: 50%; background: #7a5a38;
    box-shadow: inset 0 0 0 3px #b98f56;
  }
  .etiqueta::after {
    content: ""; position: absolute; top: -16px; left: 17px; width: 2px; height: 24px;
    background: repeating-linear-gradient(45deg, #d9c9a3 0 3px, #a98f5f 3px 6px);
    transform: rotate(14deg); transform-origin: bottom;
  }
  .etiqueta .caminho { font-family: "Courier New", monospace; font-size: 13px; word-break: break-all; }
  .etiqueta .peso-valor { font-size: 24px; font-weight: bold; margin: 4px 0 2px; }
  .etiqueta .meta { font-size: 12.5px; color: #5d4326; }
  .etiqueta .achado {
    display: inline-block; margin: 6px 4px 0 0; padding: 1px 7px; font-size: 11.5px;
    border: 1.5px solid #a33b2e; color: #a33b2e; border-radius: 3px;
    transform: rotate(-2deg); font-weight: bold; text-transform: uppercase;
  }
  .etiqueta.oculta { display: none; }
  form.pesar {
    margin-top: 30px; padding: 16px 18px; background: #f4ead2;
    border: 2px dashed #8a683f; border-radius: 3px;
  }
  form.pesar label { font-weight: bold; }
  form.pesar input {
    font-family: "Courier New", monospace; font-size: 15px; padding: 7px 9px;
    width: min(460px, 90%); border: 1.5px solid #8a683f; background: #fffdf4;
  }
  form.pesar button {
    font-family: Georgia, serif; font-size: 15px; padding: 8px 18px; cursor: pointer;
    background: #5d4326; color: #f4ead2; border: none; border-radius: 3px;
  }
  #recado { font-style: italic; margin-top: 8px; }
  footer { color: #e8d9b8; font-size: 13px; margin-top: 34px; text-align: center; }
</style>
</head>
<body>
<div class="balcao">
  <header>
    <h1>⚖ ARA 462 · ÂNCORA</h1>
    <p class="slogan">Cada kilobyte, pesado na balança — sem sair da máquina.</p>
  </header>

  <div class="quadro-giz" id="quadro" aria-label="Quadro de preços da pesagem"></div>

  <svg class="balanca" viewBox="0 0 680 330" role="img" aria-label="Balança antiga de mercearia com dois pratos">
    <rect x="326" y="70" width="28" height="215" rx="6" fill="#8a6d3b"/>
    <rect x="262" y="282" width="156" height="20" rx="8" fill="#5d4326"/>
    <circle cx="340" cy="92" r="17" fill="#c9a227" stroke="#8a6d3b" stroke-width="4"/>
    <g id="travessao">
      <rect x="70" y="86" width="540" height="11" rx="5" fill="#c9a227"/>
      <circle cx="70" cy="91" r="10" fill="#a8841c"/>
      <circle cx="610" cy="91" r="10" fill="#a8841c"/>
      <g stroke="#4a4a4a" stroke-width="2.5" stroke-dasharray="5 4">
        <line x1="70" y1="96" x2="18" y2="196"/><line x1="70" y1="96" x2="70" y2="202"/>
        <line x1="70" y1="96" x2="122" y2="196"/>
        <line x1="610" y1="96" x2="558" y2="196"/><line x1="610" y1="96" x2="610" y2="202"/>
        <line x1="610" y1="96" x2="662" y2="196"/>
      </g>
      <path d="M8 196 Q70 238 132 196 L122 196 Q70 224 18 196 Z" fill="#b08a2e"/>
      <path d="M548 196 Q610 238 672 196 L662 196 Q610 224 558 196 Z" fill="#b08a2e"/>
      <text x="70" y="188" text-anchor="middle" font-family="Georgia,serif" font-size="15" fill="#f4ead2" id="prato-assets">assets</text>
      <text x="610" y="188" text-anchor="middle" font-family="Georgia,serif" font-size="15" fill="#f4ead2" id="prato-orcamento">orçamento</text>
    </g>
  </svg>
  <p class="veredito" id="veredito"></p>

  <h2>Pesos de ferro — clique para filtrar as etiquetas</h2>
  <div class="pesos" id="pesos"></div>

  <h2>Etiquetas amarradas (maiores culpados primeiro)</h2>
  <div class="etiquetas" id="etiquetas"></div>

  <form class="pesar" id="form-pesar">
    <label for="pasta">Pesar outra pasta desta máquina:</label><br>
    <input id="pasta" name="pasta" placeholder="/caminho/para/dist" autocomplete="off">
    <button type="submit">Pesar</button>
    <div id="recado"></div>
  </form>

  <footer>ARA 462 Âncora · 127.0.0.1:4620 · gzip é estimativa local · órfão é heurística com evidência, não sentença</footer>
</div>
<script>
const dadosIniciais = ` + dadosJSON + `;
const fmt = n => n >= 1e6 ? (n/1e6).toFixed(2).replace(".",",") + " MB"
  : n >= 1e3 ? (n/1e3).toFixed(1).replace(".",",") + " kB" : n + " B";
let filtro = null;

function desenhar(r) {
  const quadro = document.getElementById("quadro");
  let html = '<div class="linha"><span>' + r.raiz + '</span><span>' + r.arquivos + ' arquivos</span></div>';
  html += '<div class="linha"><span>total na balança</span><span>' + fmt(r.total_bytes) +
    ' (gzip ~' + fmt(r.total_gzip_estimado) + ')</span></div>';
  html += '<div class="linha"><span>orçamento</span><span>' + fmt(r.orcamento_total) + '</span></div>';
  if (r.estouro_total > 0)
    html += '<div class="linha estouro"><span>estouro</span><span>' + fmt(r.estouro_total) + '</span></div>';
  html += '<div class="linha"><span>economia estimada</span><span>' + fmt(r.economia_estimada) + '</span></div>';
  quadro.innerHTML = html;

  document.getElementById("prato-assets").textContent = fmt(r.total_bytes);
  document.getElementById("prato-orcamento").textContent = fmt(r.orcamento_total);
  const razao = r.orcamento_total ? r.total_bytes / r.orcamento_total : 1;
  const angulo = Math.max(-13, Math.min(13, (razao - 1) * 9));
  requestAnimationFrame(() => {
    document.getElementById("travessao").style.transform = "rotate(" + angulo + "deg)";
  });
  document.getElementById("veredito").innerHTML =
    "veredito do balconista: <b>" + r.veredito + "</b>" +
    (r.duplicados.length ? " · " + r.duplicados.length + " grupo(s) duplicado(s)" : "") +
    (r.orfaos.length ? " · " + r.orfaos.length + " órfão(s)" : "");

  const maior = Math.max(...r.categorias.map(c => c.bytes), 1);
  const pesos = document.getElementById("pesos");
  pesos.innerHTML = "";
  for (const c of r.categorias) {
    if (!c.arquivos) continue;
    const lado = 44 + Math.round(58 * Math.sqrt(c.bytes / maior));
    const b = document.createElement("button");
    b.className = "peso" + (filtro === c.categoria ? " ativo" : "");
    b.title = c.rotulo + ": " + fmt(c.bytes) + " de " + fmt(c.orcamento);
    b.innerHTML = '<span class="ferro" style="width:' + lado + 'px;height:' + lado +
      'px;font-size:' + Math.max(11, lado/4.4) + 'px">' + fmt(c.bytes) + '</span>' +
      '<span class="nome">' + c.rotulo + (c.estouro ? " ⚠" : "") + '</span>';
    b.onclick = () => { filtro = filtro === c.categoria ? null : c.categoria; desenhar(r); };
    pesos.appendChild(b);
  }

  const caixa = document.getElementById("etiquetas");
  caixa.innerHTML = "";
  for (const a of r.assets) {
    const d = document.createElement("article");
    d.className = "etiqueta" + (filtro && a.categoria !== filtro ? " oculta" : "");
    d.innerHTML = '<div class="caminho">' + a.caminho + '</div>' +
      '<div class="peso-valor">' + fmt(a.bytes) + '</div>' +
      '<div class="meta">' + a.categoria + ' · gzip ~' + fmt(a.gzip_estimado) +
      ' · hash ' + a.hash + (a.referenciado ? "" : " · sem referência") + '</div>' +
      a.achados.map(x => '<span class="achado">' + x + '</span>').join("");
    caixa.appendChild(d);
  }
}
desenhar(dadosIniciais);

document.getElementById("form-pesar").addEventListener("submit", async ev => {
  ev.preventDefault();
  const pasta = document.getElementById("pasta").value.trim();
  const recado = document.getElementById("recado");
  if (!pasta) { recado.textContent = "Escreva o caminho da pasta, freguês."; return; }
  recado.textContent = "Pesando…";
  try {
    const resp = await fetch("/api/scan", { method: "POST",
      headers: {"Content-Type": "application/json"}, body: JSON.stringify({pasta}) });
    const corpo = await resp.json();
    if (!resp.ok) { recado.textContent = "Não deu: " + (corpo.erro || resp.status); return; }
    filtro = null;
    desenhar(corpo);
    recado.textContent = "Pesagem nova no quadro, acima.";
    window.scrollTo({top: 0, behavior: "smooth"});
  } catch (e) { recado.textContent = "Não deu: " + e.message; }
});
</script>
</body>
</html>
`
}
