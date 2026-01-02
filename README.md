# BiliBeacon - Bilibili 直播/动态通知机器人

[![Go Version](https://img.shields.io/badge/Go-1.22+-blue)](https://go.dev)
[![License](https://img.shields.io/badge/License-GPL--3.0-green)](LICENSE)

一个使用 Go 语言编写的高性能 Bilibili 直播通知机器人，整合了 [StarBot](https://github.com/Starlwr/StarBot) 的直播报告功能和 [bilibili-dynamic-mirai-plugin](https://github.com/Colter23/bilibili-dynamic-mirai-plugin) 的精美绘图风格。

## ✨ 特性

- 🚀 **高性能并发**：Go 协程实现多直播间同时监听
- 📦 **轻量部署**：单二进制文件，无需 JVM 或 Python 运行时
- 🎨 **美观推送**：精美的动态/直播推送卡片
- 📊 **丰富报告**：词云、榜单、互动曲线的直播总结
- 🔌 **多平台支持**：OneBot v11 协议支持各类 QQ 框架

## 📁 项目结构

```
BiliBeacon/
├── cmd/bililive/       # 主程序入口
├── internal/
│   ├── api/            # Bilibili API 客户端
│   ├── danmaku/        # 弹幕 WebSocket 监听
│   ├── draw/           # 图片绘制引擎
│   ├── monitor/        # 监控管理器
│   ├── pusher/         # 消息推送适配器
│   ├── stats/          # 数据统计
│   ├── storage/        # 数据持久化
│   └── config/         # 配置管理
├── assets/             # 静态资源 (字体/图片)
└── configs/            # 配置文件
```

## 🚀 快速开始

### 安装

```bash
# 克隆项目
git clone https://github.com/GEMILUXVII/BiliBeacon.git
cd BiliBeacon

# 安装依赖
go mod tidy

# 编译
go build -o bilibeacon ./cmd/bililive
```

### 配置

```bash
# 复制配置文件
cp configs/config.example.yaml configs/config.yaml

# 编辑配置
vim configs/config.yaml
```

### 运行

```bash
./bilibeacon
```

## ⚙️ 配置说明

详见 [configs/config.example.yaml](configs/config.example.yaml)

## 📜 开源许可

本项目基于 GPL-3.0 许可证开源。

## 🙏 致谢

- [StarBot](https://github.com/Starlwr/StarBot) - 直播报告功能参考
- [bilibili-dynamic-mirai-plugin](https://github.com/Colter23/bilibili-dynamic-mirai-plugin) - 绘图风格参考
- [bilibili-API-collect](https://github.com/SocialSisterYi/bilibili-API-collect) - B 站 API 文档
