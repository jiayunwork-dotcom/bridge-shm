Go 桥梁振动监测后端：无参数即在 :8080 起 HTTP，对加速度/应变时序算 RMS、DFT 主频和对数衰减阻尼，并可对照基线报频率跌落；传入 CSV 时改走命令行。

# bridge-shm 是桥梁结构健康监测（SHM）振动分析服务

提供加速度/应变传感器时序数据的频谱分析、模态参数识别和长期监测告警。

## 构建 / 运行 / 测试

```text
go build ./...
./bridge-shm -series example/vibration.csv
go test ./...
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
