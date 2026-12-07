"""分色补扫选购与三色校直工具（仅依赖 Python 标准库）。"""

from __future__ import annotations

import math
from dataclasses import dataclass, field
from typing import Optional

COLOR_NAMES = ("red", "green", "blue")
COLOR_INDEX = {"red": 0, "green": 1, "blue": 2}
BAD = -1
EPS = 1e-8


class ColorPrintError(ValueError):
    """领域输入或求解错误。"""


@dataclass
class Plate:
    width: int
    height: int
    center_x: float
    center_y: float
    k1: float
    k2: float
    values: list[list[int]]  # -1 表示坏格/无读数


@dataclass
class Tile:
    tile_id: str
    color: str
    x: int
    y: int
    width: int
    height: int
    values: list[list[int]]
    valid: list[list[bool]]
    cost: int


@dataclass
class Job:
    plates: dict[str, Plate]
    tiles: list[Tile]
    budget: int


@dataclass
class Corner:
    x: int
    y: int
    weight: float
    value: int
    source: str  # "original" 或 "tile:<id>"


@dataclass
class ChannelProof:
    source_x: float
    source_y: float
    value: int
    corners: list[Corner]


@dataclass
class PixelProof:
    x: int
    y: int
    rgb: tuple[int, int, int]
    read: dict[str, ChannelProof]


@dataclass
class Box:
    x: int
    y: int
    w: int
    h: int

    def as_tuple(self) -> tuple[int, int, int, int]:
        return (self.x, self.y, self.w, self.h)


@dataclass
class Raster:
    width: int
    height: int
    values: list[list[list[int]]]
    valid: list[list[bool]]
    proof: list[list[Optional[PixelProof]]]


@dataclass
class Solution:
    job: Job
    selected: list[int]
    tile_ids: list[str]
    cost: int
    raster: Raster
    crop: Box
    has_crop: bool

    def valid_pixel_count(self) -> int:
        return sum(1 for row in self.raster.valid for v in row if v)


def _finite(v: float) -> bool:
    return math.isfinite(v) and abs(v) < 1e300


def validate_job(job: Job) -> None:
    if set(job.plates) != set(COLOR_NAMES):
        raise ColorPrintError("需要 red/green/blue 三张色版")
    width = height = 0
    for ci, name in enumerate(COLOR_NAMES):
        p = job.plates[name]
        if ci == 0:
            width, height = p.width, p.height
        if (p.width, p.height) != (width, height):
            raise ColorPrintError("三色原片和画布必须同尺寸")
        if p.width <= 0 or p.height <= 0 or len(p.values) != p.height:
            raise ColorPrintError(f"{name} 尺寸与数据不一致")
        for y, row in enumerate(p.values):
            if len(row) != p.width:
                raise ColorPrintError(f"{name} 第 {y} 行宽度错误")
            for v in row:
                if v != BAD and not (0 <= v <= 255):
                    raise ColorPrintError(f"{name} 灰度必须为 0..255 或 -1(坏格)")
        if not all(_finite(v) for v in (p.k1, p.k2, p.center_x, p.center_y)):
            raise ColorPrintError(f"{name} 光学参数非法")
        if not (0 <= p.center_x <= 1 and 0 <= p.center_y <= 1):
            raise ColorPrintError(f"{name} 光心比例越界")
    if len(job.tiles) > 16:
        raise ColorPrintError("每份工单至多 16 块补扫")
    if job.budget < 0:
        raise ColorPrintError("预算不能为负")
    for ti, t in enumerate(job.tiles):
        if t.color not in COLOR_INDEX:
            raise ColorPrintError(f"补扫 {ti} 色版非法")
        if t.cost <= 0:
            raise ColorPrintError(f"补扫 {ti} 费用必须为正整数")
        if t.width <= 0 or t.height <= 0 or t.x < 0 or t.y < 0:
            raise ColorPrintError(f"补扫 {ti} 矩形位置非法")
        plate = job.plates[t.color]
        if t.x + t.width > plate.width or t.y + t.height > plate.height:
            raise ColorPrintError(f"补扫 {ti} 超出原片范围")
        if len(t.values) != t.height or len(t.valid) != t.height:
            raise ColorPrintError(f"补扫 {ti} 数据尺寸不符")
        for y in range(t.height):
            if len(t.values[y]) != t.width or len(t.valid[y]) != t.width:
                raise ColorPrintError(f"补扫 {ti} 第 {y} 行宽度错误")
            for v in t.values[y]:
                if not (0 <= v <= 255):
                    raise ColorPrintError(f"补扫 {ti} 灰度越界")
