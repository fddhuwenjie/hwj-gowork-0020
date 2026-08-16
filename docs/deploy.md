# 容器部署

仓库内 `Dockerfile` 与 `benzhi.Dockerfile` 内容一致，可按目标平台构建。

```bash
./build_docker.sh hwj-gowork-0020:amd64 linux/amd64
./build_docker.sh hwj-gowork-0020:arm64 linux/arm64
docker run --rm --network none hwj-gowork-0020:amd64 go test ./...
```

容器固定使用 `GOTOOLCHAIN=local`，项目无第三方依赖，可在无网络环境完成测试、静态检查和构建。
