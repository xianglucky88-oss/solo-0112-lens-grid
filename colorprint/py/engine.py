"""径向映射、图块合并、按角点判有效的双线性取样。"""

from __future__ import annotations

import math

from colorprint import (
    BAD,
    Box,
    ChannelProof,
    ColorPrintError,
    Corner,
    EPS,
    Job,
    PixelProof,
    Plate,
    Raster,
    Tile,
    COLOR_NAMES,
)


def _scale(plate: Plate) -> float:
    # 与既有工作台一致：max(w-1,h-1)/2 为归一化半径
    return max(plate.width - 1, plate.height - 1) / 2


def normalized(x: float, y: float, plate: Plate) -> tuple[float, float]:
    s = _scale(plate)
    return (
        (x - plate.center_x * (plate.width - 1)) / s,
        (y - plate.center_y * (plate.height - 1)) / s,
    )


def denormalized(qx: float, qy: float, plate: Plate) -> tuple[float, float]:
    s = _scale(plate)
    return (
        qx * s + plate.center_x * (plate.width - 1),
        qy * s + plate.center_y * (plate.height - 1),
    )


def source_point(canvas_x: int, canvas_y: int, plate: Plate) -> tuple[float, float]:
    """画布整数像素在该色原片上的逆向取样坐标。"""
    nx, ny = normalized(float(canvas_x), float(canvas_y), plate)
    r2 = nx * nx + ny * ny
    factor = 1 + plate.k1 * r2 + plate.k2 * r2 * r2  # f = 1+k1 r^2+k2 r^4
    return denormalized(nx * factor, ny * factor, plate)


def lens_monotonic(plate: Plate) -> None:
    rmax2 = 0.0
    for x in (0.0, float(plate.width - 1)):
        for y in (0.0, float(plate.height - 1)):
            nx, ny = normalized(x, y, plate)
            rmax2 = max(rmax2, nx * nx + ny * ny)

    def g(t: float) -> float:
        return 1 + 3 * plate.k1 * t + 5 * plate.k2 * t * t

    lowest = min(g(0.0), g(rmax2))
    if plate.k2 > 0:
        t = -3 * plate.k1 / (10 * plate.k2)
        if 0 < t < rmax2:
            lowest = min(lowest, g(t))
    if lowest <= 0.01 or not math.isfinite(lowest):
        raise ColorPrintError("色版径向映射在视场内不单调")


class MergedPlate:
    def __init__(self, width: int, height: int):
        self.width = width
        self.height = height
        self.values = [[0] * width for _ in range(height)]
        self.readable = [[False] * width for _ in range(height)]
        self.source = [[""] * width for _ in range(height)]


def merge_tiles(job: Job, color: str, selected: list[Tile]) -> MergedPlate:
    """原片好格保留原读数；仅已付费且在该图块有效的读数可填回。"""
    plate = job.plates[color]
    merged = MergedPlate(plate.width, plate.height)
    for y in range(plate.height):
        for x in range(plate.width):
            if plate.values[y][x] != BAD:
                merged.values[y][x] = plate.values[y][x]
                merged.readable[y][x] = True
                merged.source[y][x] = "original"
    for tile in selected:
        if tile.color != color:
            continue
        for ty in range(tile.height):
            for tx in range(tile.width):
                if not tile.valid[ty][tx]:
                    continue  # 图块内坏点仍无读数
                x, y = tile.x + tx, tile.y + ty
                value = tile.values[ty][tx]
                if merged.readable[y][x]:
                    if merged.values[y][x] != value:
                        raise ColorPrintError(
                            f"同一坏格的补扫灰度不一致: {color} ({x},{y}) "
                            f"{merged.source[y][x]}={merged.values[y][x]} vs tile:{tile.tile_id}={value}"
                        )
                    continue
                merged.values[y][x] = value
                merged.readable[y][x] = True
                merged.source[y][x] = f"tile:{tile.tile_id}"
    return merged


def sample_channel(merged: MergedPlate, sx: float, sy: float) -> tuple[int, list[Corner], bool]:
    """双线性取样；每个正权重角点都有读数时才有效，角点可来自不同图块。"""
    if (
        sx < -EPS
        or sy < -EPS
        or sx > merged.width - 1 + EPS
        or sy > merged.height - 1 + EPS
    ):
        return 0, [], False
    x = min(max(sx, 0.0), float(merged.width - 1))
    y = min(max(sy, 0.0), float(merged.height - 1))
    x0 = math.floor(x)
    y0 = math.floor(y)
    x1 = min(x0 + 1, merged.width - 1)
    y1 = min(y0 + 1, merged.height - 1)
    fx = x - x0
    fy = y - y0
    weights = (
        (1 - fx) * (1 - fy),
        fx * (1 - fy),
        (1 - fx) * fy,
        fx * fy,
    )
    corners_xy = ((x0, y0), (x1, y0), (x0, y1), (x1, y1))
    proof: list[Corner] = []
    acc = 0.0
    weight_sum = 0.0
    for weight, (cx, cy) in zip(weights, corners_xy):
        if weight <= EPS:
            continue
        if not merged.readable[cy][cx]:
            return 0, [], False
        value = merged.values[cy][cx]
        acc += weight * value
        weight_sum += weight
        proof.append(
            Corner(
                x=cx,
                y=cy,
                weight=weight,
                value=value,
                source=merged.source[cy][cx],
            )
        )
    if weight_sum <= EPS:
        return 0, [], False
    # 与 Go math.Round 对齐：非负灰度的 0.5 向上取整（Python round 为银行家舍入）
    value = math.floor(acc / weight_sum + 0.5)
    return int(value), proof, True


def build_raster(job: Job, selected: list[Tile]) -> Raster:
    width = job.plates["red"].width
    height = job.plates["red"].height
    merged = {name: merge_tiles(job, name, selected) for name in COLOR_NAMES}
    values = [[[0, 0, 0] for _ in range(width)] for _ in range(height)]
    valid = [[False] * width for _ in range(height)]
    proof: list[list[PixelProof | None]] = [[None] * width for _ in range(height)]
    for y in range(height):
        for x in range(width):
            pixel_proof = PixelProof(x=x, y=y, rgb=(0, 0, 0), read={})
            all_valid = True
            rgb = [0, 0, 0]
            for ci, name in enumerate(COLOR_NAMES):
                sx, sy = source_point(x, y, job.plates[name])
                value, corners, ok = sample_channel(merged[name], sx, sy)
                if not ok:
                    all_valid = False
                rgb[ci] = value
                pixel_proof.read[name] = ChannelProof(
                    source_x=sx, source_y=sy, value=value, corners=corners
                )
            pixel_proof.rgb = tuple(rgb)  # type: ignore[assignment]
            values[y][x] = rgb
            valid[y][x] = all_valid
            proof[y][x] = pixel_proof
    return Raster(width=width, height=height, values=values, valid=valid, proof=proof)


def largest_rectangle(raster: Raster) -> Box:
    """有效掩模中的最大全有效矩形；并列保留靠上、靠左者。"""
    hist = [0] * raster.width
    best = Box(0, 0, 0, 0)
    for y in range(raster.height):
        for x in range(raster.width):
            hist[x] = hist[x] + 1 if raster.valid[y][x] else 0
        stack: list[int] = []
        for x in range(raster.width + 1):
            current = hist[x] if x < raster.width else 0
            while stack and hist[stack[-1]] > current:
                top = stack.pop()
                left = stack[-1] + 1 if stack else 0
                box_h = hist[top]
                candidate = Box(x=left, y=y - box_h + 1, w=x - left, h=box_h)
                if candidate.w * candidate.h > best.w * best.h:
                    best = candidate
            stack.append(x)
    return best
