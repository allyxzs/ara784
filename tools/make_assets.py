#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): agência bancária com
painel LED chamando senhas, guichês de vidro e cadeiras de espera; no GIF
o painel chama A102 -> A104 -> N101 e cada senha se levanta ao guichê."""
from PIL import Image, ImageDraw, ImageFont
import os

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
W, H = 820, 460


def fonte(tam, negrito=False, mono=False):
    if mono:
        nomes = ["/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf",
                 "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"]
    else:
        nomes = ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
                 else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]
    for n in nomes:
        if os.path.exists(n):
            return ImageFont.truetype(n, tam)
    return ImageFont.load_default()


SENHAS = [("A102", "cobranca", (192, 57, 43)), ("A104", "webhook", (192, 57, 43)),
          ("N101", "email", (23, 126, 99)), ("N105", "foto", (23, 126, 99)),
          ("B103", "relatorio", (138, 151, 165)), ("B106", "cache", (138, 151, 165))]
CHAMADAS = [("A102", 1), ("A104", 2), ("N101", 2), ("N105", 1), ("B103", 2), ("B106", 1)]


def cena(quadro=99):
    img = Image.new("RGB", (W, H), (207, 221, 208))
    d = ImageDraw.Draw(img)
    # piso quadriculado da agência
    for x in range(0, W, 56):
        for y in range(0, H, 56):
            if (x // 56 + y // 56) % 2:
                d.rectangle([x, y, x + 56, y + 56], fill=(223, 232, 221))
    chamada = min(quadro // 2, len(CHAMADAS) - 1) if quadro < 90 else len(CHAMADAS) - 1
    senha, guiche = CHAMADAS[chamada]
    # painel LED
    d.rounded_rectangle([150, 18, 670, 96], 10, fill=(16, 21, 28), outline=(43, 58, 66), width=6)
    d.text((190, 38), "SENHA", font=fonte(14, True), fill=(143, 184, 168))
    d.text((190, 72), senha, font=fonte(40, mono=True), fill=(255, 59, 48), anchor="lm")
    d.text((630, 38), "DIRIJA-SE AO", font=fonte(14, True), fill=(143, 184, 168), anchor="ra")
    d.text((630, 72), f"GUICHE {guiche}", font=fonte(28, mono=True), fill=(255, 214, 10), anchor="rm")
    # faixa da agência
    d.rectangle([40, 110, 780, 146], fill=(14, 92, 70))
    d.text((60, 128), "ARA 784 — FILA DE JOBS", font=fonte(20, True), fill=(234, 245, 238), anchor="lm")
    d.text((760, 128), "5 atendidas · 1 arquivo morto", font=fonte(14), fill=(191, 227, 210), anchor="rm")
    # guichês de vidro
    for g in (1, 2):
        x = 70 + (g - 1) * 360
        d.rectangle([x, 162, x + 320, 268], fill=(180, 214, 205), outline=(91, 122, 110), width=4)
        d.line([x + 30, 268, x + 120, 162], fill=(220, 240, 234), width=10)  # reflexo no vidro
        d.text((x + 160, 184), f"GUICHE {g}", font=fonte(15, True), fill=(51, 82, 74), anchor="mm")
        atual = [s for s, gg in CHAMADAS[:chamada + 1] if gg == g]
        d.text((x + 160, 228), atual[-1] if atual else "—", font=fonte(42, mono=True),
               fill=(14, 92, 70), anchor="mm")
        for bx in range(x, x + 320, 48):  # balcão de madeira
            d.rectangle([bx, 268, bx + 46, 292], fill=(138, 107, 69))
    # cadeiras de espera com senhas de papel
    for i, (s, nome, cor) in enumerate(SENHAS):
        x = 52 + i * 124
        chamada_agora = s == senha and quadro < 90
        dy = -14 if chamada_agora else 0
        d.rectangle([x, 322 + dy, x + 104, 404 + dy], fill=(255, 253, 244), outline=(157, 184, 169))
        d.rectangle([x, 322 + dy, x + 104, 334 + dy], fill=cor)
        d.text((x + 52, 360 + dy), s, font=fonte(24, mono=True), fill=(18, 60, 51), anchor="mm")
        d.text((x + 52, 388 + dy), nome, font=fonte(13), fill=(91, 122, 110), anchor="mm")
        d.rounded_rectangle([x + 6, 416, x + 98, 434], 6, fill=(51, 82, 74))  # assento
        if s == "A104":  # carimbo do arquivo morto
            d.text((x + 52, 446), "ARQUIVO MORTO", font=fonte(11, True), fill=(192, 57, 43), anchor="mm")
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(quadro=99).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(q) for q in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=260, loop=0)
    print("print.png e demo.gif gerados")


if __name__ == "__main__":
    main()
