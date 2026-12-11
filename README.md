# <div align="center">BiliBeacon</div>

<div align="center">
	<strong>Bilibili 直播与动态监控、推送与报告工具</strong>
</div>

<br>
<div align="center">
	<a href="CHANGELOG.md"><img src="https://img.shields.io/badge/VERSION-v0.1.0-2196F3?style=for-the-badge" alt="Version"></a>
	<a href="LICENSE"><img src="https://img.shields.io/badge/license-GPL--3.0-009688?style=for-the-badge" alt="License"></a>
	<a href="https://go.dev"><img src="https://img.shields.io/badge/Go-1.24+-00ADD8?style=for-the-badge&logo=go" alt="Go"></a>
</div>

<div align="center">
	<a href="https://github.com/GEMILUXVII/BiliBeacon"><img src="https://img.shields.io/badge/REPO-GEMILUXVII/BiliBeacon-6A1B9A?style=for-the-badge" alt="Repo"></a>
	<a href="https://github.com/botuniverse/onebot-11"><img src="https://img.shields.io/badge/OneBotv11-Compatible-FF5722?style=for-the-badge&logo=qq" alt="OneBot v11 Support"></a>
	<a href="https://github.com/GEMILUXVII/BiliBeacon"><img src="https://img.shields.io/badge/UPDATED-2026.01.02-2196F3?style=for-the-badge" alt="Updated"></a>
</div>

## 介绍

BiliBeacon 是由 `GEMILUXVII` 开发的 Bilibili 直播/动态监控与推送工具，使用 Go 编写，目标是提供稳定、高效的直播弹幕监听、动态检测、图像化推送与报告生成功能。

本项目适用于需要在群组或私聊中自动发布主播开播/下播、直播报告与最新动态的场景，支持 OneBot/HTTP 推送等多种推送适配器。

> **注意：** 本项目在更改模块路径或发布新版本时会更新导入路径，请参考发行说明迁移。

## 核心特性

- 实时弹幕监听（多房间并发）
- 自动重连与断线恢复（可配置退避策略）
- 动态检测并去重推送（可持久化最近动态 ID）
- 精美图文卡片：开播卡片、直播报告（词云、排行）
- 多种推送适配器（OneBot、Webhook 等）
- 可扩展存储（SQLite/Redis）用于缓存与锁

## 项目结构

```
BiliBeacon/
├── cmd/bilibeacon/     # 主程序入口
├── configs/            # 配置文件示例
├── internal/
│   ├── api/            # Bilibili API 客户端
│   ├── danmaku/        # 弹幕协议、连接与重连逻辑
│   ├── draw/           # 图片绘制与卡片生成
│   ├── monitor/        # 管理器、事件处理
│   ├── pusher/         # 推送适配器（OneBot/Webhook）
│   ├── storage/        # 持久化实现（SQLite/Valkey）
│   └── config/         # 配置加载与校验
├── assets/             # 字体与图片资源
└── README.md
```

## 快速开始

### 克隆与构建

```bash
# 克隆到本地
git clone https://github.com/GEMILUXVII/BiliBeacon.git
cd BiliBeacon

# 拉取依赖并构建
go mod tidy
go build -o bilibeacon ./cmd/bilibeacon
```

### 配置

复制示例配置并按需修改：

```bash
cp configs/config.example.yaml configs/config.yaml
# 编辑配置文件
vim configs/config.yaml
```

主要配置项示例见 `configs/config.example.yaml`：账号 Cookie、推送目标、存储类型、图像配置等。

### 运行

```bash
./bilibeacon
```

或使用 docker-compose（如项目根含 `docker-compose.yml`）

## 常用命令与 API

- 本程序通过配置文件启动，提供本地 HTTP API（可选），用于查询状态、添加/删除订阅房间。
- 参考 `cmd/bilibeacon/main.go` 与 `internal/server/api.go` 获取可用接口与参数。

## 配置说明

详细配置项请参考 `configs/config.example.yaml`，核心部分：

- `account`：B 站账号相关 Cookie（用于部分需要身份的接口，可直接填三项或提供 `cookie_file` 读取 Netscape 导出，如 cookiesl.txt）
- `push`：推送适配器与目标配置（OneBot / Webhook）
- `storage`：SQLite 或 Valkey/Redis，用于持久化与锁
- `check`：动态检测与轮询间隔配置
- `image`：绘图宽度、字体与词云配置

## 文件结构（示例）

```
cmd/bilibeacon/main.go     # 程序入口与 API 适配器
configs/config.example.yaml
internal/api/*              # B站 API 客户端
internal/danmaku/*          # 协议、连接、重连
internal/monitor/*          # 管理器、事件处理
internal/draw/*             # 绘图与卡片生成
internal/pusher/*           # 推送实现
```

## 贡献

欢迎提交 Pull Request 和 Issue。提交代码时请遵循以下提交消息规范：

### 提交类型

| 类型       | 说明                                     |
| ---------- | ---------------------------------------- |
| `feat`     | 新功能                                   |
| `fix`      | Bug 修复                                 |
| `docs`     | 文档变更                                 |
| `style`    | 代码格式调整（空格、分号等，不影响逻辑） |
| `refactor` | 代码重构（既非新功能也非 Bug 修复）      |
| `perf`     | 性能优化                                 |
| `test`     | 添加或修正测试                           |
| `chore`    | 构建过程或辅助工具的变动                 |
| `revert`   | 回滚提交                                 |
| `ci`       | CI/CD 相关变更                           |
| `build`    | 构建系统变更                             |

### 提交格式

```
<类型>: <简短描述>

[可选的详细描述]
```

示例：

```
feat: 新增加密 ZIP 打包功能
fix: 修复客户端类型配置错误
docs: 更新 README 安装说明
```

## 许可证

[![](https://www.gnu.org/graphics/agplv3-155x51.png "AGPL v3 logo")](https://www.gnu.org/licenses/agpl-3.0.txt)

Copyright (C) 2025 GEMILUXVII

This program is free software: you can redistribute it and/or modify it under the terms of the GNU Affero General Public License as published by the Free Software Foundation, either version 3 of the License, or any later version.

This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
