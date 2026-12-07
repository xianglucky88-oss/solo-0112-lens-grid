"""确定性领域检查：预算 0/1/2、整数点、双块共补、PNG 透明边回读。"""

from __future__ import annotations

from colorprint import Box, Corner
from engine import build_raster, largest_rectangle
from solver import decode_rgba_png, encode_crop_png, encode_full_png
from trial import new_trial_job


def _check_budget(budget: int) -> None:
    job = new_trial_job(budget)
    from solver import solve

    sol = solve(job)
    if budget in (0, 1):
        assert sol.cost == 0 and sol.selected == [], f"预算 {budget} 应为零费用"
        assert sol.has_crop and sol.crop.as_tuple() == (4, 4, 1, 1), sol.crop
        assert tuple(sol.raster.values[4][4]) == (120, 90, 140)
        if budget == 1:
            # 右侧任一单块只出孤点，裁幅不增
            for idx in (1, 2):
                raster = build_raster(job, [job.tiles[idx]])
                box = largest_rectangle(raster)
                assert box.w * box.h == 1, (job.tiles[idx].tile_id, box)
        return

    # budget == 2
    assert sol.cost == 2 and len(sol.selected) == 2
    assert set(sol.tile_ids) == {"R5", "R6"}, sol.tile_ids
    assert sol.has_crop and sol.crop.as_tuple() == (4, 4, 3, 1), sol.crop
    want = [(120, 90, 140), (70, 90, 140), (180, 90, 140)]
    for i, expected in enumerate(want):
        assert tuple(sol.raster.values[4][4 + i]) == expected, (i, sol.raster.values[4][4 + i])
    assert sol.valid_pixel_count() == 3
    _check_integer_point(sol)
    _check_two_tile_color(sol)
    _check_png(sol)


def _check_integer_point(sol) -> None:
    red = sol.raster.proof[4][4].read["red"]
    assert (red.source_x, red.source_y) == (4.0, 4.0), (red.source_x, red.source_y)
    assert len(red.corners) == 1
    assert red.corners[0] == Corner(
        x=4, y=4, weight=1.0, value=120, source="original"
    ), red.corners[0]
    green = sol.raster.proof[4][5].read["green"]
    assert (green.source_x, green.source_y) == (5.0, 4.0) and green.value == 90


def _check_two_tile_color(sol) -> None:
    red = sol.raster.proof[4][5].read["red"]
    assert red.source_x == 5.0625 and red.source_y == 4.0 and red.value == 70, red
    weights: dict[str, float] = {}
    for corner in red.corners:
        weights[corner.source] = weights.get(corner.source, 0.0) + corner.weight
    assert len(red.corners) == 2
    assert weights["tile:R5"] == 0.9375 and weights["tile:R6"] == 0.0625, weights


def _check_png(sol) -> None:
    full_bytes = encode_full_png(sol.raster)
    width, height, rows = decode_rgba_png(full_bytes)
    assert (width, height) == (9, 9)
    opaque = sum(1 for row in rows for _, _, _, a in row if a == 255)
    transparent = sum(1 for row in rows for _, _, _, a in row if a == 0)
    assert (opaque, transparent) == (3, 78), (opaque, transparent)
    assert all(a in (0, 255) for row in rows for *_, a in row)

    crop_bytes = encode_crop_png(sol.raster, sol.crop)
    width, height, rows = decode_rgba_png(crop_bytes)
    assert (width, height) == (3, 1)
    assert all(a == 255 for row in rows for *_, a in row)
    assert [tuple(p[:3]) for p in rows[0]] == [
        (120, 90, 140),
        (70, 90, 140),
        (180, 90, 140),
    ]


def run_checks() -> None:
    for budget in (0, 1, 2):
        _check_budget(budget)
