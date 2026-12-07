"""预算内图块组合枚举与 PNG（标准库 zlib/struct）编解码。"""

from __future__ import annotations

import struct
import zlib

from colorprint import Box, Job, Raster, Solution, Tile, validate_job
from engine import build_raster, largest_rectangle, lens_monotonic


def _better(candidate: Solution, best: Solution | None) -> bool:
    if best is None:
        return True
    candidate_area = candidate.crop.w * candidate.crop.h if candidate.has_crop else 0
    best_area = best.crop.w * best.crop.h if best.has_crop else 0
    if candidate_area != best_area:
        return candidate_area > best_area
    return candidate.cost < best.cost


def solve(job: Job) -> Solution:
    """枚举全部预算内组合（最多 16 块 => 65536 组）。"""
    validate_job(job)
    for name in ("red", "green", "blue"):
        lens_monotonic(job.plates[name])
    n = len(job.tiles)
    best: Solution | None = None
    for mask in range(1 << n):
        selected = [i for i in range(n) if mask & (1 << i)]
        cost = sum(job.tiles[i].cost for i in selected)
        if cost > job.budget:
            continue
        tiles = [job.tiles[i] for i in selected]
        raster = build_raster(job, tiles)
        crop = largest_rectangle(raster)
        candidate = Solution(
            job=job,
            selected=selected,
            tile_ids=[job.tiles[i].tile_id for i in selected],
            cost=cost,
            raster=raster,
            crop=crop,
            has_crop=crop.w > 0 and crop.h > 0,
        )
        if _better(candidate, best):
            best = candidate
    assert best is not None
    return best


def _png_chunk(tag: bytes, data: bytes) -> bytes:
    chunk = tag + data
    return struct.pack(">I", len(data)) + chunk + struct.pack(">I", zlib.crc32(chunk))


def encode_rgba_png(width: int, height: int, rgba_rows: list[bytearray]) -> bytes:
    """无第三方依赖的 8-bit RGBA PNG 编码。"""
    raw = bytearray()
    for row in rgba_rows:
        raw.append(0)  # filter type 0
        raw.extend(row)
    return b"".join(
        [
            b"\x89PNG\r\n\x1a\n",
            _png_chunk(b"IHDR", struct.pack(">IIBBBBB", width, height, 8, 6, 0, 0, 0)),
            _png_chunk(b"IDAT", zlib.compress(bytes(raw), 9)),
            _png_chunk(b"IEND", b""),
        ]
    )


def encode_full_png(raster: Raster) -> bytes:
    rows: list[bytearray] = []
    for y in range(raster.height):
        row = bytearray()
        for x in range(raster.width):
            r, g, b = raster.values[y][x]
            a = 255 if raster.valid[y][x] else 0
            row.extend((r, g, b, a))
        rows.append(row)
    return encode_rgba_png(raster.width, raster.height, rows)


def encode_crop_png(raster: Raster, box: Box) -> bytes:
    rows: list[bytearray] = []
    for y in range(box.y, box.y + box.h):
        row = bytearray()
        for x in range(box.x, box.x + box.w):
            r, g, b = raster.values[y][x]
            row.extend((r, g, b, 255))  # 裁框内全部有效
        rows.append(row)
    return encode_rgba_png(box.w, box.h, rows)


def _paeth(a: int, b: int, c: int) -> int:
    p = a + b - c
    pa, pb, pc = abs(p - a), abs(p - b), abs(p - c)
    if pa <= pb and pa <= pc:
        return a
    if pb <= pc:
        return b
    return c


def decode_rgba_png(data: bytes) -> tuple[int, int, list[list[tuple[int, int, int, int]]]]:
    """仅解码本工具写出的 8-bit RGBA、非隔行 PNG，供检查时回读。"""
    if not data.startswith(b"\x89PNG\r\n\x1a\n"):
        raise ValueError("不是 PNG")
    pos = 8
    width = height = bit_depth = color_type = 0
    idat = bytearray()
    while pos < len(data):
        (length,) = struct.unpack(">I", data[pos : pos + 4])
        tag = data[pos + 4 : pos + 8]
        body = data[pos + 8 : pos + 8 + length]
        pos += 12 + length
        if tag == b"IHDR":
            width, height, bit_depth, color_type, comp, filt, interlace = struct.unpack(
                ">IIBBBBB", body
            )
            if bit_depth != 8 or color_type != 6 or interlace != 0:
                raise ValueError("检查器只支持 8-bit RGBA 非隔行 PNG")
        elif tag == b"IDAT":
            idat.extend(body)
        elif tag == b"IEND":
            break
    channels = 4
    stride = width * channels
    inflated = zlib.decompress(bytes(idat))
    rows: list[list[tuple[int, int, int, int]]] = []
    prev = [0] * stride
    i = 0
    for _ in range(height):
        filter_type = inflated[i]
        i += 1
        scan = list(inflated[i : i + stride])
        i += stride
        recon = [0] * stride
        for j, value in enumerate(scan):
            left = recon[j - channels] if j >= channels else 0
            up = prev[j]
            up_left = prev[j - channels] if j >= channels else 0
            if filter_type == 0:
                recon[j] = value
            elif filter_type == 1:
                recon[j] = (value + left) & 0xFF
            elif filter_type == 2:
                recon[j] = (value + up) & 0xFF
            elif filter_type == 3:
                recon[j] = (value + ((left + up) // 2)) & 0xFF
            elif filter_type == 4:
                recon[j] = (value + _paeth(left, up, up_left)) & 0xFF
            else:
                raise ValueError(f"未知 PNG 滤镜 {filter_type}")
        rows.append([tuple(recon[k : k + 4]) for k in range(0, stride, 4)])  # type: ignore[misc]
        prev = recon
    return width, height, rows
