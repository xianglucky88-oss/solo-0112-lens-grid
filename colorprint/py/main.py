#!/usr/bin/env python3
"""命令行：check / trial / solve。运行建议使用 python3 -I。"""

from __future__ import annotations

import argparse
import json
import os
import sys

# python3 -I 不保证注入脚本目录；显式加入以支持同目录模块。
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

from colorprint import Job, Plate, Tile
from checks import run_checks
from solver import encode_crop_png, encode_full_png, solve
from trial import new_trial_job


def plate_from_dict(raw: dict) -> Plate:
    return Plate(
        width=int(raw["width"]),
        height=int(raw["height"]),
        center_x=float(raw["centerX"]),
        center_y=float(raw["centerY"]),
        k1=float(raw["k1"]),
        k2=float(raw["k2"]),
        values=[[int(v) for v in row] for row in raw["values"]],
    )


def tile_from_dict(raw: dict) -> Tile:
    return Tile(
        tile_id=str(raw["id"]),
        color=str(raw["color"]),
        x=int(raw["x"]),
        y=int(raw["y"]),
        width=int(raw["width"]),
        height=int(raw["height"]),
        values=[[int(v) for v in row] for row in raw["values"]],
        valid=[[bool(v) for v in row] for row in raw["valid"]],
        cost=int(raw["cost"]),
    )


def job_from_dict(raw: dict) -> Job:
    return Job(
        plates={name: plate_from_dict(raw["plates"][name]) for name in ("red", "green", "blue")},
        tiles=[tile_from_dict(t) for t in raw.get("tiles", [])],
        budget=int(raw["budget"]),
    )


def corner_to_dict(c) -> dict:
    return {"x": c.x, "y": c.y, "weight": c.weight, "value": c.value, "source": c.source}


def build_report(sol) -> dict:
    raster = sol.raster
    crop_colors = []
    if sol.has_crop:
        for y in range(sol.crop.y, sol.crop.y + sol.crop.h):
            for x in range(sol.crop.x, sol.crop.x + sol.crop.w):
                crop_colors.append(list(raster.values[y][x]))
    return {
        "selectedTileIds": sol.tile_ids,
        "totalCost": sol.cost,
        "budget": sol.job.budget,
        "crop": {
            "x": sol.crop.x,
            "y": sol.crop.y,
            "width": sol.crop.w,
            "height": sol.crop.h,
        },
        "hasPrintableCrop": sol.has_crop,
        "canvasSize": [raster.width, raster.height],
        "opaquePixels": sol.valid_pixel_count(),
        "cropPixels": sol.crop.w * sol.crop.h if sol.has_crop else 0,
        "cropColors": crop_colors,
        "png": {},
    }


def write_solution(directory: str, sol, include_proof: bool = False) -> None:
    os.makedirs(directory, exist_ok=True)
    report = build_report(sol)
    uncropped = os.path.join(directory, "uncropped.png")
    with open(uncropped, "wb") as f:
        f.write(encode_full_png(sol.raster))
    report["png"]["uncropped"] = "uncropped.png"
    if sol.has_crop:
        crop = os.path.join(directory, "crop.png")
        with open(crop, "wb") as f:
            f.write(encode_crop_png(sol.raster, sol.crop))
        report["png"]["crop"] = "crop.png"
    with open(os.path.join(directory, "report.json"), "w", encoding="utf-8") as f:
        json.dump(report, f, ensure_ascii=False, indent=2)
    if include_proof:
        proofs = []
        for y in range(sol.raster.height):
            for x in range(sol.raster.width):
                if not sol.raster.valid[y][x]:
                    continue
                pp = sol.raster.proof[y][x]
                proofs.append(
                    {
                        "x": pp.x,
                        "y": pp.y,
                        "rgb": list(pp.rgb),
                        "read": {
                            name: {
                                "sourceX": ch.source_x,
                                "sourceY": ch.source_y,
                                "value": ch.value,
                                "corners": [corner_to_dict(c) for c in ch.corners],
                            }
                            for name, ch in pp.read.items()
                        },
                    }
                )
        with open(os.path.join(directory, "pixel-proof.json"), "w", encoding="utf-8") as f:
            json.dump(proofs, f, ensure_ascii=False, indent=2)


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="分色补扫选购与三色校直")
    sub = parser.add_subparsers(dest="cmd", required=True)

    sub.add_parser("check", help="运行内置确定性检查")

    trial_p = sub.add_parser("trial", help="输出 9×9 试单结果")
    trial_p.add_argument("--out", default="trial-out")

    solve_p = sub.add_parser("solve", help="读取工单 JSON 并求解")
    solve_p.add_argument("--job", required=True)
    solve_p.add_argument("--out", default="solve-out")

    args = parser.parse_args(argv)
    if args.cmd == "check":
        run_checks()
        print("color print checks passed")
        return 0

    if args.cmd == "trial":
        for budget in (0, 1, 2):
            sol = solve(new_trial_job(budget))
            directory = os.path.join(args.out, f"budget-{budget}")
            write_solution(directory, sol, include_proof=(budget == 2))
            print(
                f"budget {budget} -> {directory}: tiles={sol.tile_ids} "
                f"cost={sol.cost} crop={sol.crop.as_tuple()} opaque={sol.valid_pixel_count()}"
            )
        return 0

    with open(args.job, "r", encoding="utf-8") as f:
        raw = json.load(f)
    sol = solve(job_from_dict(raw))
    write_solution(args.out, sol)
    print(
        f"tiles={sol.tile_ids} cost={sol.cost} crop={sol.crop.as_tuple()} "
        f"opaque={sol.valid_pixel_count()} -> {args.out}"
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())
