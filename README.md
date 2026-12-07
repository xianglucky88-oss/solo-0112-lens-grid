# 镜格校直台

用户输入径向光学参数和测试格图，逆向重采样图像并检查校直残差、像素有效覆盖和视场裁切，导出校正图像。

## 运行

需要 Go 1.22 或更高版本，Linux 或 macOS 均可构建。不需要外部包。

```sh
mkdir -p build
go build -o build/lens-grid .
./build/lens-grid -check
./build/lens-grid -addr 127.0.0.1:8080
```
打开浏览器 http://127.0.0.1:8080 。编辑输入，计算校样并下载产物；载入样例可恢复原始输入。工作流检查使用内置样例和真实 HTTP 处理函数。单元测试建设暂缓。

可上传 PNG、JPEG 或 WebP。浏览器将透明背景合成到白底并转换为灰度；宽、高须在 8 到 160 像素之间。导入时会清空样例观测点并切换为手动系数，可录入新的观测后再启用拟合。

## 直边标定

`POST /api/run` 可在原有径向校正之外提交共享直边工单 `edges`：

```json
{
  "edges": {
    "groups": [
      {
        "id": "horizontal-edge",
        "orientation": "horizontal",
        "tolerance": 3.3,
        "points": [
          {"x": 18.92, "y": 28.37, "suspect": false},
          {"x": 85.05, "y": 49.46, "suspect": true}
        ]
      },
      {
        "id": "vertical-edge",
        "orientation": "vertical",
        "tolerance": 1.2,
        "points": [{"x": 64.06, "y": 22.77}]
      }
    ],
    "maxRemovals": 1,
    "k1Candidates": [-0.08, -2.0],
    "k2Candidates": [0.018, -0.1]
  }
}
```

规则：

- 至少一组 `horizontal` 和一组 `vertical`；每组至少三个不同坐标，未标 `"suspect": true` 的点不得移除。
- `maxRemovals` 是整份工单共享的移除点数上限；求解器只枚举预先标记的疑点。
- 两个系数数组做笛卡尔候选；每个组合必须通过原有 `monotonic` 光学检查，所有采点必须能唯一反解径向坐标并落在未裁校样视场内。
- 所有组共用一个纸面旋正角。横组按旋转后 `y` 坐标的最窄水平带、竖组按 `x` 坐标的最窄垂直带约束，半带宽（像素）不得超过本组 `tolerance`。
- 选择顺序为：移除点数最少 → 各组 `(半带宽 / 容差)^2` 之和最小 → 系数组合与顶层 `k1/k2` 工单初值的欧氏距离最小 → 确定性稳定顺序。
- 旋正稿保持原尺寸，以 `centerX/centerY` 与原画幅半径尺度定义的光心旋转；每个成品像素先映射到源图完整浮点位置，再调用原有双线性插值，并由取样有效性生成最大可裁矩形。
- 响应中的 `preview` 是带中线、留用点和移除疑点的 SVG 叠加图；`edge-proof.png` 为未裁原尺寸校样，`edge-crop.png` 为最大有效矩形裁图，`edge-calibration.json` 给出坐标映射。标记不会写入 PNG。
- 找不到同时满足所有组和预算的方案时，`/api/run` 返回 422，不交付产物。

`GET /api/edge-demo` 返回一张确定性斜放图纸的成功验收工单；`GET /api/edge-demo?trial=zero` 和 `?trial=mandatory` 分别返回零预算、把邻近线疑点改为必留的失败变体。`./build/workbench -check` 会自动执行这三次验收，并验证成功方案恰好动用一个共享移除名额、恢复共用旋正角与真实候选模型。
