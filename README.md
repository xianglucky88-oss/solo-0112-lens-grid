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
