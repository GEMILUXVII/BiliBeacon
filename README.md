# <div align="center">BiliBeacon</div>

<div align="center">
	<strong>Bilibili 直播与动态监控、推送与报告工具</strong>
</div>

<br>
<div align="center">
	<a href="https://github.com/GEMILUXVII/BiliBeacon/tags"><img src="https://img.shields.io/github/v/tag/GEMILUXVII/BiliBeacon?sort=semver&label=VERSION&style=for-the-badge&color=2196F3" alt="Version"></a>
	<a href="LICENSE"><img src="https://img.shields.io/badge/license-GPL--3.0-009688?style=for-the-badge" alt="License"></a>
	<a href="https://go.dev"><img src="https://img.shields.io/badge/Go-1.24+-00ADD8?style=for-the-badge&logo=go" alt="Go"></a>
</div>

<div align="center">
	<a href="https://github.com/GEMILUXVII/BiliBeacon"><img src="https://img.shields.io/badge/REPO-GEMILUXVII/BiliBeacon-6A1B9A?style=for-the-badge" alt="Repo"></a>
	<a href="https://github.com/botuniverse/onebot-11"><img src="https://img.shields.io/badge/OneBotv11-Compatible-FF5722?style=for-the-badge&logo=qq" alt="OneBot v11 Support"></a>
	<a href="https://github.com/GEMILUXVII/BiliBeacon/commits/main"><img src="https://img.shields.io/github/last-commit/GEMILUXVII/BiliBeacon?style=for-the-badge&color=2196F3" alt="Updated"></a>
</div>

## 介绍

BiliBeacon 是由 `GEMILUXVII` 开发的 Bilibili 直播/动态监控与推送工具，使用 Go 编写，目标是提供稳定、高效的直播弹幕监听、动态检测、图像化推送与报告生成功能。

本项目适用于需要在群组或私聊中自动发布主播开播/下播、直播报告与最新动态的场景，支持 OneBot、QQ 官方机器人及 Webhook 推送等多种推送适配器。

> **注意：** 本项目在更改模块路径或发布新版本时会更新导入路径，请参考发行说明迁移。

## 核心特性

- 内置订阅管理网页，可修改主播、通知开关与推送目标，支持变更预览和配置备份
- 实时弹幕监听（多房间并发）
- 自动重连与断线恢复（可配置退避策略）
- 动态检测并去重推送（可持久化最近动态 ID）
- 精美图文卡片：开播卡片、直播报告（词云、排行）
- 多种推送适配器（OneBot、QQ 官方机器人、Webhook）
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
│   ├── pusher/         # 推送适配器（OneBot/QQ 官方机器人/Webhook）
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

### 登录 B 站

配置好推送和订阅后，首次启动时可以将 `account` 各项留空，执行以下命令。

```bash
./bilibeacon -login
```

使用哔哩哔哩 App 扫描终端二维码，或在运行程序的电脑上打开终端给出的临时链接。网页只监听本机回环地址，无需启用 HTTP API。在容器或远程主机中运行时，直接扫描终端二维码即可。请勿分享二维码或链接。

确认登录后，程序会校验账号、保存会话并启动监控。下次直接运行 `./bilibeacon`。旧版扫码用户需重新执行一次 `-login`。

- 会话保存在 `configs/config.yaml.session.json`，不改写 YAML。文件含明文凭据，请限制读取权限，勿上传或分享。容器运行时需持久化并允许写入 `configs` 目录。
- 获得续期令牌后，程序每天检查一次是否需要续期。读取接口返回未登录时也会尝试恢复。若日志提示重新扫码，请停掉原进程并重新运行 `-login`。
- 仍可手动填写四项 Cookie，或通过 `account.cookie_file` 导入 Netscape 文件。手动 Cookie 变更后会优先使用新配置，不沿用扫码令牌。手动登录不支持自动续期。

### 在浏览器中管理订阅

准备好 `configs/config.yaml`，配置推送方式，删除不需要的示例主播。暂时没有订阅时可设置 `subscriptions: []`。

```bash
# 首次扫码并启用管理页
./bilibeacon -login -web

# 已有会话或手动 Cookie 时，直接启动管理页
./bilibeacon -web
```

1. 打开终端显示的管理地址，默认是 [http://127.0.0.1:8080/](http://127.0.0.1:8080/)。`-web` 仅在本次运行启用本机访问，沿用 `server.port` 和 `server.api_key`。未设置密钥时会在终端显示本次运行的随机密钥。
2. 选择「添加主播」，填入 B 站 UID，选择开播、下播、直播报告和动态通知。动态检测读取当前账号的关注动态，请先用该账号关注主播。
3. 添加群或私聊目标。QQ 官方机器人只接受群 OpenID。点击「查看更改」，核对目标后选择「保存并应用」。

页面右上角可切换暮橙、青柚和桃杏三种配色，也可暂停背景动画。外观偏好保存在当前浏览器中。系统开启「减少动态效果」时，页面默认静止。

保存时先将原文件备份到 `configs/config.yaml.bak`，再更新 YAML 中的订阅。直播设置立即更新，动态设置从下一次轮询开始生效。仅开启动态时不连接弹幕。已开始发送的通知可能仍会送达原目标。

备份包含原文件中的敏感信息，请妥善保管。需要回退时，停止服务，用备份替换 `configs/config.yaml` 后重启。若手动编辑过配置文件，请重启服务加载最新内容，再通过网页修改。

如需每次启动都提供管理页，可配置以下字段并正常启动。管理页只编辑订阅，账号、推送适配器和绘图参数仍由原配置管理。

```yaml
server:
  enable: true
  web: true
  host: "127.0.0.1"
  port: 8080
  api_key: "" # 必须换成自己的随机密钥
```

Docker 部署时，在容器配置中将 `host` 设为 `"0.0.0.0"`，在 Compose 中将端口映射限制为 `"127.0.0.1:8080:8080"`，并以可写方式挂载整个 `configs` 目录。使用普通启动命令，避免 `-web` 覆盖容器监听地址。

### 使用 QQ 官方机器人推送到群

在 [QQ 开放平台](https://q.qq.com/) 创建机器人，获取 AppID 和 AppSecret，将机器人加入目标群，并确认该群允许机器人主动发言。群推送使用 [QQ OpenAPI](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_messages.post.html)，无需运行 OneBot。每个实例通过 `push.type` 选择一种推送方式。

1. 在 `configs/config.yaml` 中配置 `push`。推荐通过运行进程的环境变量 `BILIBEACON_QQ_APP_ID` 和 `BILIBEACON_QQ_APP_SECRET` 提供凭证。对应字段留空时才读取环境变量。不要提交真实密钥。

   ```yaml
   push:
     type: qqofficial
     qqofficial:
       app_id: ""
       app_secret: ""
   ```

2. 获取目标群的 `group_openid`。已有同一 AppID 的 [群 @ 事件](https://bot.q.qq.com/wiki/develop/api-v2/autogen/event/group_at_message_create.html) 时，可直接取事件中的 `d.group_openid`。也可以在项目根目录运行下面的命令，在终端提示连接成功后，去目标群 @机器人 并输入 `群ID`。

   ```bash
   ./bilibeacon -qq-group-id
   ```

   该命令只需 QQ 凭证，使用 [QQ WebSocket 网关](https://bot.q.qq.com/wiki/develop/api-v2/dev-prepare/event-emit/websocket.html) 接收群 @ 事件。收到第一条匹配消息后打印群 OpenID 并退出，最多等待 3 分钟。它不会发消息、写配置或启动 B 站监控。若机器人使用其他事件接收方式，可以直接从已有事件取值。

3. 更新 `subscriptions` 中每个推送目标。QQ 官方适配器仅支持群聊，请删除数字 `id`，填入同一机器人获取的 `group_openid`。更换 AppID 后需重新获取。HTTP 接口 `/api/room/add` 的 `targets` 使用相同字段。

   ```yaml
   subscriptions:
     - uid: 487550002
       name: "某主播"
       targets:
         - type: group
           group_openid: "替换为终端输出的群 OpenID"
       features:
         live_start: true
         live_end: true
         live_report: true
         dynamic: true
         at_all: false
   ```

4. 填好 B 站账号配置，正常启动服务。日常推送通过 HTTPS 主动发送，不需要持续运行 `-qq-group-id`。使用仓库中的 Docker Compose 时，凭证可由宿主机环境传入，配置文件通过 `./configs` 挂载。Compose 默认引用已有的 `bot-net` 外部网络，仅使用 QQ 官方接口时可以移除 Compose 中两处 `bot-net` 引用。

**使用提示**

- 卡片直接[上传到 QQ](https://bot.q.qq.com/wiki/develop/api-v2/autogen/api/v2_groups_group_openid_files.post.html)，不需要公网图床。超过直传限制时自动转为 JPEG 并按需缩小。如果平台明确拒绝哔哩哔哩链接或图文组合，会尝试只发图片。纯文本通知中的链接被拒时，改用房间号或动态 ID。
- `at_all: true` 时先发送开播图片，再单独发送 @全体 文本。按 [QQ 官方变更记录](https://bot.q.qq.com/wiki/develop/api-v2/changelog.html)，机器人需要群管理员权限，每群每天限一次。建议默认关闭。
- 如果发送失败，优先检查日志中的业务错误码和 `trace_id`。`40034105` 表示无主动推送权限，`40034101` 表示机器人不在群内，`40034100` 表示达到[平台频控或配额](https://bot.q.qq.com/wiki/develop/api-v2/server-inter/message/overview.html)。请核对机器人、群授权及目标 ID。

### 运行

```bash
./bilibeacon
```

或使用 docker-compose（如项目根含 `docker-compose.yml`）

## 常用命令与 API

- `./bilibeacon -version` 显示版本号，不读取配置或启动服务。
- `/api/room/add` 和 `/api/room/remove` 仅临时管理直播房间。要持久保存订阅，请使用管理页。
- 启用管理页后，`GET /api/subscriptions` 返回订阅和 `revision`。使用 `PUT` 提交 `revision` 和完整的 `subscriptions` 列表，空列表会清空订阅。两个请求均要求 `X-API-Key` 请求头，UID 和目标 ID 用十进制字符串表示。若返回 409，请重新加载最新配置并核对修改。
- 参考 `cmd/bilibeacon/main.go` 与 `internal/server/api.go` 获取可用接口与参数。

## 配置说明

详细配置项请参考 `configs/config.example.yaml`，核心部分：

- `account`：B 站账号设置，支持[扫码登录](#登录-b-站)、手动填写 Cookie 或使用 `cookie_file`。
- `push`：推送适配器与目标配置（OneBot / QQ 官方机器人 / Webhook）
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
