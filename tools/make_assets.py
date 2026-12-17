#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Reflects the real UI: dark indigo premium dashboard whose hero component is
the technical-reserve shelves, one archive box per record.
"""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = (99, 102, 241)      # indigo neon
ACCENT2 = (129, 140, 248)
# (id, format, score, grade colour) — the fixed demo, worst first
BOXES = [
    ("MUS-0005", "swf", 30, (244, 63, 94)),
    ("MUS-0006", "doc", 50, (245, 158, 11)),
    ("MUS-0004", "wmv", 68, ACCENT2),
    ("MUS-0007", "png", 70, ACCENT2),
    ("MUS-0006", "pdf", 73, ACCENT2),
    ("MUS-0002", "jpeg", 85, ACCENT2),
    ("MUS-0001", "tiff", 100, ACCENT2),
    ("MUS-0003", "wav", 100, ACCENT2),
]


def font(size, bold=False):
    name = "DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"
    path = "/usr/share/fonts/truetype/dejavu/" + name
    if os.path.exists(path):
        return ImageFont.truetype(path, size)
    return ImageFont.load_default()


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (11, 10, 31))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(int(11 + 12 * y / H), int(10 + 8 * y / H), int(31 + 34 * y / H)))
    d.ellipse([-180, -220, 460, 340], fill=ACCENT + (70,))
    d.ellipse([840, 430, 1380, 920], fill=(49, 46, 129, 90))
    # top pills
    d.rounded_rectangle([48, 36, 620, 92], 28, fill=(255, 255, 255, 16), outline=(165, 180, 252, 90))
    d.text((72, 50), "ARA 1312 · Museum Archive", font=font(26, True), fill=(238, 240, 255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=ACCENT if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(255, 255, 255) if i == 0 else (199, 210, 254))
    d.text((52, 116), "Technical reserve shelves", font=font(32, True), fill=(240, 241, 255))
    # hero panel with two shelves of archive boxes
    d.rounded_rectangle([48, 172, 800, 700], 32, fill=(255, 255, 255, 14), outline=(165, 180, 252, 80), width=2)
    for shelf in range(2):
        base_y = 420 if shelf == 0 else 660
        for i in range(4):
            rid, fmt, score, col = BOXES[shelf * 4 + i]
            x = 84 + i * 176
            h = int((86 + score * 0.62) * (0.82 + 0.18 * t)) if shelf == 0 else int(86 + score * 0.62)
            d.rounded_rectangle([x, base_y - h, x + 150, base_y], 12,
                                fill=(55, 48, 163, 150), outline=(199, 210, 254, 150), width=2)
            d.rectangle([x, base_y - h, x + 150, base_y - h + 9], fill=col)
            d.text((x + 14, base_y - h + 20), rid, font=font(18, True), fill=(238, 240, 255))
            d.text((x + 14, base_y - h + 46), fmt, font=font(17), fill=(199, 210, 254))
            d.text((x + 14, base_y - 52), str(score), font=font(36, True), fill=(255, 255, 255))
        d.rounded_rectangle([70, base_y, 778, base_y + 14], 5, fill=ACCENT)
    # side KPI cards (real demo numbers)
    cards = [("MEAN SCORE", "72.0"), ("NO CHECKSUM", "3"), ("UNKNOWN RIGHTS", "2")]
    for i, (lab, val) in enumerate(cards):
        y = 172 + i * 150
        d.rounded_rectangle([832, y, 1152, y + 128], 28, fill=(255, 255, 255, 16), outline=(165, 180, 252, 70))
        d.text((862, y + 20), lab, font=font(19, True), fill=ACCENT2)
        d.text((862, y + 54), val, font=font(44, True), fill=(255, 255, 255))
    d.rounded_rectangle([832, 622, 1152, 700], 28, fill=ACCENT)
    d.text((886, 646), "AUDIT · AUDITAR", font=font(24, True), fill=(255, 255, 255))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.9).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
