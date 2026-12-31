#!/usr/bin/env python3
"""Preview-only helper: draws the Go renderer's text ops onto its shape PNG
with Noto Sans CJK (stand-in for Microsoft YaHei UI / Segoe UI on Windows)."""
import json, sys
from PIL import Image, ImageDraw, ImageFont

REG = "/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc"
BOLD = "/usr/share/fonts/opentype/noto/NotoSansCJK-Bold.ttc"
_cache = {}

def font(px, bold):
    k = (round(px * 4), bold)
    if k not in _cache:
        _cache[k] = ImageFont.truetype(BOLD if bold else REG, max(1, round(px)), index=2)  # SC
    return _cache[k]

def main(shape, js, outp):
    base = Image.open(shape).convert("RGBA")
    ops = json.load(open(js)) or []
    out = base
    for o in ops:
        layer = Image.new("RGBA", base.size, (0, 0, 0, 0))
        d = ImageDraw.Draw(layer)
        f = font(o["px"], o["bold"])
        s = o["s"]
        w = o["w"]
        if o.get("ellipsis") and d.textlength(s, font=f) > w + 0.5:
            while s and d.textlength(s + "…", font=f) > w:
                s = s[:-1]
            s += "…"
        tw = d.textlength(s, font=f)
        if o["align"] == 1:
            x = o["x"] + (w - tw) / 2
        elif o["align"] == 2:
            x = o["x"] + w - tw
        else:
            x = o["x"]
        y = o["y"] + o["h"] / 2
        col = (o["r"], o["g"], o["b"], int(round(255 * o["a"])))
        d.text((x, y), s, font=f, fill=col, anchor="lm")
        c0, c1 = o.get("clip0", 0), o.get("clip1", 0)
        if c1 > c0:
            m = Image.new("L", base.size, 0)
            ImageDraw.Draw(m).rectangle((0, round(c0), base.size[0], round(c1) - 1), fill=255)
            a = layer.getchannel("A")
            from PIL import ImageChops
            layer.putalpha(ImageChops.multiply(a, m))
        out = Image.alpha_composite(out, layer)
    out.save(outp)

if __name__ == "__main__":
    main(*sys.argv[1:4])
