#!/usr/bin/env python3
"""Gera assets/demo.gif e assets/print.png (820×460) com PIL.

A cena é a balança da mercearia com os valores reais da demo
(`./bin/ara462 demo`): total 7,39 MB, orçamento 3,00 MB,
veredito TOMBANDO, economia estimada 4,05 MB. O GIF mostra o
travessão inclinando até tombar para o lado dos assets.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
L, A = 820, 460

MADEIRA = (122, 90, 56)
MADEIRA_ESCURA = (93, 67, 38)
LATAO = (201, 162, 39)
CREME = (244, 234, 210)
TINTA = (58, 44, 28)
GIZ_FUNDO = (46, 58, 51)
VERMELHO = (163, 59, 46)


def fonte(tamanho, negrito=False):
    nomes = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
    ]
    for nome in nomes:
        if os.path.exists(nome):
            return ImageFont.truetype(nome, tamanho)
    return ImageFont.load_default()


def cena(angulo_graus, mostrar_etiquetas=True):
    img = Image.new("RGB", (L, A), MADEIRA)
    d = ImageDraw.Draw(img)
    for x in range(0, L, 122):  # tábuas do balcão
        d.line([(x, 0), (x, A)], fill=MADEIRA_ESCURA, width=4)
    d.rectangle([0, 392, L, A], fill=MADEIRA_ESCURA)

    d.text((410, 34), "ARA 462 · ÂNCORA", font=fonte(34, True),
           fill=CREME, anchor="mm")
    d.text((410, 66), "Cada kilobyte, pesado na balança",
           font=fonte(17), fill=(232, 217, 184), anchor="mm")

    # Quadro de giz à esquerda.
    d.rectangle([28, 96, 268, 300], fill=GIZ_FUNDO, outline=MADEIRA_ESCURA, width=9)
    linhas = [
        ("total", "7,39 MB"), ("gzip ~", "6,27 MB"),
        ("orçamento", "3,00 MB"), ("estouro", "4,39 MB"),
        ("economia ~", "4,05 MB"), ("veredito", "TOMBANDO"),
    ]
    y = 122
    for rotulo, valor in linhas:
        cor = (255, 181, 157) if rotulo in ("estouro", "veredito") else (242, 240, 228)
        d.text((46, y), rotulo, font=fonte(16), fill=cor)
        d.text((250, y), valor, font=fonte(16, True), fill=cor, anchor="ra")
        y += 30

    # Balança: coluna, base e travessão inclinado.
    cx, cy = 520, 150
    d.rounded_rectangle([cx - 11, cy, cx + 11, 372], 6, fill=(138, 109, 59))
    d.rounded_rectangle([cx - 78, 368, cx + 78, 390], 8, fill=MADEIRA_ESCURA)
    ang = math.radians(angulo_graus)
    dx, dy = 205 * math.cos(ang), 205 * math.sin(ang)
    esq, dir_ = (cx - dx, cy - dy), (cx + dx, cy + dy)
    d.line([esq, dir_], fill=LATAO, width=10)
    for px, py, rotulo in (esq + ("3,00 MB",), dir_ + ("7,39 MB",)):
        d.ellipse([px - 9, py - 9, px + 9, py + 9], fill=(168, 132, 28))
        topo_prato = py + 92
        for ox in (-46, 0, 46):
            for t in range(0, 92, 12):  # corrente tracejada
                x1 = px + ox * t / 92
                d.line([(x1, py + t), (px + ox * (t + 6) / 92, py + t + 6)],
                       fill=(40, 40, 40), width=2)
        d.pieslice([px - 58, topo_prato - 26, px + 58, topo_prato + 34],
                   15, 165, fill=(176, 138, 46))
        d.text((px, topo_prato - 40), rotulo, font=fonte(17, True),
               fill=CREME, anchor="mm")
    # Peso de ferro no prato pesado.
    px, py = dir_
    d.ellipse([px - 24, py + 52, px + 24, py + 92], fill=(38, 38, 38))
    d.text((px, py + 72), "JS", font=fonte(15, True), fill=(232, 232, 232), anchor="mm")
    d.ellipse([cx - 14, cy - 14, cx + 14, cy + 14], fill=LATAO,
              outline=(138, 109, 59), width=4)

    if mostrar_etiquetas:
        etiquetas = [
            ("video/intro.mp4", "2,80 MB", "vídeo"),
            ("img/hero.jpg ×2", "1,45 MB", "duplicado"),
            ("js/esquecido.js", "150,0 kB", "órfão"),
        ]
        x = 44
        for caminho, peso, selo in etiquetas:
            d.line([(x + 16, 330), (x + 26, 356)], fill=(217, 201, 163), width=2)
            d.rounded_rectangle([x, 352, x + 218, 428], 4, fill=(227, 196, 147))
            d.ellipse([x + 10, 360, x + 24, 374], outline=(185, 143, 86), width=3)
            d.text((x + 34, 360), caminho, font=fonte(14), fill=TINTA)
            d.text((x + 16, 386), peso, font=fonte(21, True), fill=TINTA)
            largura_selo = 12 + 10 * len(selo)
            d.rectangle([x + 212 - largura_selo, 392, x + 212, 414],
                        outline=VERMELHO, width=2)
            d.text((x + 218 - largura_selo, 395), selo.upper(),
                   font=fonte(12, True), fill=VERMELHO)
            x += 242
    return img


def main():
    destino = os.path.join(RAIZ, "assets")
    os.makedirs(destino, exist_ok=True)
    quadros = [cena(a) for a in (0, 2, 4.5, 7, 9.5, 11.5, 12.5, 12.5)]
    quadros[0].save(os.path.join(destino, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=420, loop=0)
    cena(12.5).save(os.path.join(destino, "print.png"))
    print("assets/demo.gif e assets/print.png gerados (820×460)")


if __name__ == "__main__":
    main()
