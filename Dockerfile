# ===== 构建阶段 =====
FROM golang:1.24-alpine AS builder

WORKDIR /app

# 安装构建依赖（CGO for SQLite）
RUN apk add --no-cache gcc musl-dev

# 复制依赖文件并下载
COPY go.mod go.sum ./
RUN go mod download

# 复制源码
COPY . .

# 构建二进制
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o bilibeacon ./cmd/bilibeacon

# ===== 运行阶段 =====
FROM alpine:latest

WORKDIR /app

# 安装运行时依赖
RUN apk add --no-cache ca-certificates tzdata

# 复制构建产物
COPY --from=builder /app/bilibeacon .
COPY --from=builder /app/assets ./assets
COPY --from=builder /app/configs ./configs

# 创建数据目录
RUN mkdir -p /app/data

# 暴露端口
EXPOSE 8080

# 启动命令
CMD ["./bilibeacon"]
