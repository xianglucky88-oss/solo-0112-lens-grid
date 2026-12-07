#!/usr/bin/env python3
"""独立回读磁盘 PNG，打印透明/不透明像素与颜色，供人工核对。"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from solver import decode_rgba_png

for path in sys.argv[1:]:
    with open(path, "rb") as f:
        w, h, rows = decode_rgba_png(f.read())
    print(f"== {path}  {w}x{h}")
    for y, row in enumerate(rows):
        marks = []
        for r, g, b, a in row:
            if a == 0:
                marks.append("....")
            else:
                marks.append(f"{r:3d},{g:3d},{b:3d}")
        print(f"y={y}: " + " | ".join(marks))
