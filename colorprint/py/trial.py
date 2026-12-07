"""题面 9×9 三色分色试单。"""

from __future__ import annotations

from colorprint import BAD, Job, Plate, Tile


def new_trial_job(budget: int) -> Job:
    n = 9
    red = [[BAD] * n for _ in range(n)]
    # 红片第 4 行仅第 3、4、7 列有效，灰度依次 80、120、200
    red[4][3] = 80
    red[4][4] = 120
    red[4][7] = 200

    green = [[BAD] * n for _ in range(n)]
    blue = [[140] * n for _ in range(n)]  # 蓝片全有效，灰度 140
    for x in range(n):
        green[4][x] = 90  # 绿片仅第 4 行有效，灰度 90

    plates = {
        "red": Plate(
            width=n,
            height=n,
            center_x=4 / 8,
            center_y=4 / 8,
            k1=1,
            k2=0,
            values=red,
        ),
        "green": Plate(
            width=n, height=n, center_x=0.5, center_y=0.5, k1=0, k2=0, values=green
        ),
        "blue": Plate(
            width=n, height=n, center_x=0.5, center_y=0.5, k1=0, k2=0, values=blue
        ),
    }

    def single(tile_id: str, x: int, value: int, cost: int) -> Tile:
        return Tile(
            tile_id=tile_id,
            color="red",
            x=x,
            y=4,
            width=1,
            height=1,
            values=[[value]],
            valid=[[True]],
            cost=cost,
        )

    tiles = [
        single("R2", 2, 32, 2),
        single("R5", 5, 64, 1),
        single("R6", 6, 160, 1),
    ]
    return Job(plates=plates, tiles=tiles, budget=budget)
