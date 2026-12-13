#!/usr/bin/env python3
"""Render the frames emitted by gifgen (scratch/frames.txt) into a GIF.

Throwaway demo tooling, twin of scratch/gifgen.
"""
import sys
from PIL import Image, ImageDraw, ImageFont

COLS, ROWS = 150, 28
PAD = 14
FONT = "/usr/share/fonts/truetype/LiberationMono-Regular.ttf"
FONT_SIZE = 14

BG = (16, 17, 19)    # console-ish dark
FG = (212, 212, 212) # near-white text


def load_frames(path):
    frames, cur = [], None
    with open(path, encoding="utf-8", errors="replace") as f:
        for line in f:
            line = line.rstrip("\n")
            if line.startswith("FRAME "):
                cur = (int(line.split()[1]), [])
            elif line == "END":
                frames.append(cur)
                cur = None
            elif cur is not None:
                tag, text = line.split("\t", 1) if "\t" in line else ("N", line)
                cur[1].append((tag == "R", text))
    return frames


def main():
    src, dst = sys.argv[1], sys.argv[2]
    frames = load_frames(src)
    if not frames:
        sys.exit("no frames")

    font = ImageFont.truetype(FONT, FONT_SIZE)
    char_w = int(font.getlength("M"))
    ascent, descent = font.getmetrics()
    char_h = ascent + descent
    W, H = COLS * char_w + 2 * PAD, ROWS * char_h + 2 * PAD

    imgs = []
    for duration, lines in frames:
        img = Image.new("RGB", (W, H), BG)
        d = ImageDraw.Draw(img)
        y = PAD
        for rev, text in lines[:ROWS]:
            if rev:  # reverse video spans the whole terminal width
                d.rectangle([0, y, W, y + char_h], fill=FG)
            d.text((PAD, y), text, font=font, fill=BG if rev else FG)
            y += char_h
        # A handful of grays keeps the antialiased text clean while making the
        # GIF palette (and thus the file) small.
        img = img.quantize(colors=16)
        imgs.append((img, duration))

    durations = [d for _, d in imgs]
    try:
        imgs[0][0].save(dst, save_all=True,
                        append_images=[i for i, _ in imgs[1:]],
                        duration=durations, loop=0, optimize=True)
    except TypeError:  # older Pillow: one duration for all frames
        imgs[0][0].save(dst, save_all=True,
                        append_images=[i for i, _ in imgs[1:]],
                        duration=durations[1] if len(durations) > 1 else 1000,
                        loop=0, optimize=True)

    total = sum(durations) / 1000
    print(f"{dst}: {len(imgs)} frames, {W}x{H}, {total:.0f} s")


if __name__ == "__main__":
    main()
