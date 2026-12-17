#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Coral-album memory table: polaroid cards per generation on a dark table,
thread bars and project cards beside them — mirroring the real UI.
"""
import math
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
CORAL = (255, 111, 97)
PEACH = (255, 158, 125)
PALE = (255, 181, 158)
CREAM = (255, 244, 236)
INK = (74, 36, 48)


def font(size, bold=False):
    name = "DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"
    path = "/usr/share/fonts/truetype/dejavu/" + name
    if os.path.exists(path):
        return ImageFont.truetype(path, size)
    return ImageFont.load_default()


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (23, 11, 16))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(23 + int(16 * y / H), 11 + int(8 * y / H), 16 + int(12 * y / H)))
    d.ellipse([-200, -240, 440, 300], fill=CORAL + (52,))
    d.ellipse([840, 440, 1380, 920], fill=PEACH + (40,))
    # top bar pills
    d.rounded_rectangle([48, 36, 640, 92], 28, fill=(255, 233, 226, 20), outline=PALE + (90,))
    d.text((72, 50), "ARA 1384 · Cultural Genealogy Atelier", font=font(24, True), fill=(255, 233, 226))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=CORAL if i == 0 else (255, 233, 226, 22))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(51, 16, 26) if i == 0 else (255, 217, 207))
    d.text((52, 116), "The memory table — Almeida–Ribeiro", font=font(30, True), fill=CREAM)
    # memory-table panel with polaroids per generation
    d.rounded_rectangle([48, 172, 724, 694], 32, fill=(255, 111, 97, 26), outline=PALE + (90,), width=2)
    gens = [("1/1", "gen 0", 1.00), ("2/2", "gen 1", 1.00), ("3/4", "gen 2", 0.75), ("2/8", "gen 3", 0.25)]
    for i, (count, lab, comp) in enumerate(gens):
        x = 84 + (i % 2) * 320
        y = 206 + (i // 2) * 244
        lift = int(6 * math.sin(t * math.pi * 2 + i))
        d.rounded_rectangle([x, y + lift, x + 284, y + 216 + lift], 10, fill=CREAM)
        d.rounded_rectangle([x + 16, y + 16 + lift, x + 268, y + 132 + lift], 6, fill=CORAL)
        d.ellipse([x + 112, y + 30 + lift, x + 172, y + 90 + lift], fill=(255, 233, 226))
        d.text((x + 96, y + 96 + lift), count, font=font(34, True), fill=CREAM)
        d.text((x + 18, y + 146 + lift), lab, font=font(24, True), fill=INK)
        d.text((x + 170, y + 148 + lift), f"{int(comp * 100)}%", font=font(22, True), fill=(201, 79, 94))
        d.rounded_rectangle([x + 18, y + 186 + lift, x + 266, y + 200 + lift], 7, fill=(243, 213, 200))
        d.rounded_rectangle([x + 18, y + 186 + lift, x + 18 + 248 * comp * (0.9 + 0.1 * t), y + 200 + lift], 7, fill=CORAL)
    # side cards: richness + top threads / projects
    cards = [("RICHNESS", "78 / 100"), ("TOP THREAD", "bordado · 3"), ("AT RISK", "forro · 1")]
    for i, (lab, val) in enumerate(cards):
        y = 172 + i * 132
        d.rounded_rectangle([752, y, 1152, y + 112], 28, fill=(255, 233, 226, 18), outline=PALE + (80,))
        d.text((782, y + 18), lab, font=font(19, True), fill=PALE)
        d.text((782, y + 48), val, font=font(36, True), fill=(255, 255, 255))
    d.rounded_rectangle([752, 568, 1152, 694], 28, fill=CORAL + (235,))
    d.text((782, 588), "ALBUM · MAP · AUDIO", font=font(20, True), fill=(51, 16, 26))
    d.text((782, 622), "5 projects to create", font=font(30, True), fill=(51, 16, 26))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.35).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"),
                   save_all=True, append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
