# Guestbook 留言簿

匿名聊天式共享板，部署后用户可发布文字、图片和文件，支持多房间、身份标识、消息过期。适配飞牛 NAS 及任意 Linux 服务器。

![demo](screenshots/demo1.png)

---

## 功能特性

### 核心功能
- **文字消息**：输入框直接输入，Enter 换行，点击发送
- **图片分享**：Ctrl+V 粘贴剪贴板截图，或点击 ＋ 选择图片
- **文件分享**：拖放任意文件到页面，或点击 ＋ 选择文件
- **混合发布**：文字 + 图片 + 文件一次性发出
- **复制/下载**：纯文字消息可一键复制，有附件消息可一键下载

### 聊天室（房间）
- **多房间**：点击标题栏切换不同聊天室，消息按房间隔离
- **新建房间**：输入新房间 ID 即可创建，支持数字、字母、汉字（最多 15 字符）
- **房间重命名**：点击「修改」直接编辑当前房间 ID
- **自动清理**：房间内消息全部过期/删除后，房间自动从列表消失
- **房间上限**：默认最多 20 个房间，可通过启动参数调整

### 用户身份
- **头像 + 昵称**：首次访问选择头像和名称，信息存于浏览器本地
- **颜色区分**：不同用户的消息卡片自动分配不同底色和边框颜色
- **点击可改**：点击标题栏头像可随时修改

### 消息管理
- **过期时间**：默认 24 小时，可改为 1h / 6h / 7d / 30d / 永久
- **立即删除**：消息过期菜单中含「立即删除」选项
- **倒计时显示**：每条消息显示剩余存活时间
- **消息上限**：每房间默认最多 200 条，超限弹窗提示
- **长文本**：内容过长自动截断，点击「展开全部」查看完整内容

### 界面体验
- **最新置顶**：消息按时间倒序，最新消息在最上方，刷新无需滚动
- **向下翻历史**：滚动到底部自动加载更早消息
- **5 秒轮询**：自动获取他人发布的新消息
- **图片预览**：点击图片在本页弹层查看，支持键盘 ← → 切换
- **拖动滚动**：鼠标按住空白区域可拖动滚动列表
- **移动端适配**：安全区域适配，响应式布局，输入框自动展开

---

## 技术栈

| 层 | 技术 |
|------|------|
| 后端 | Go 1.25+, net/http |
| 数据库 | SQLite (modernc.org/sqlite, 纯 Go) |
| 前端 | 原生 HTML/CSS/JS，无框架 |
| 部署 | Docker / Docker Compose / 直接运行 |

特点：编译为单一二进制文件（~10MB），无外部运行时依赖。

---

## 部署

### 方式一：Docker（推荐 NAS）

```bash
git clone http://your-git-server/lzy/go_fileshare.git
cd guestbook

# 确保 guestbook 二进制已编译（Linux amd64）
docker compose up -d --build
```

服务运行在 `http://NAS_IP:8080`。

`docker-compose.yml` 可调整环境变量：

```yaml
environment:
  - MAX_ROOMS=20            # 最大房间数
  - MAX_ITEMS_PER_ROOM=200  # 每房间最大消息数
```

### 方式二：直接运行

```bash
# Linux
chmod +x guestbook && ./guestbook

# Windows
.\guestbook.exe -room 20 -msg 200
```

命令行参数优先级高于环境变量。

### 目录结构

```
guestbook/
├── guestbook              # Linux 二进制
├── guestbook.exe          # Windows 二进制
├── Dockerfile
├── docker-compose.yml
├── rebuild.sh             # 一键重建脚本
├── install.sh             # systemd 安装脚本
├── web/                   # 前端文件
│   ├── templates/
│   │   └── index.html
│   └── static/
│       ├── style.css
│       └── app.js
└── data/                  # 运行时数据（自动创建）
    ├── share.db           # SQLite 数据库
    └── files/             # 上传的文件
```

`web/` 目录挂载为 Docker volume，改前端文件无需重新构建镜像，`docker compose restart` 即可生效。

---

## API

### `GET /api/items?room={id}&limit=20&before={id}`
获取房间内的消息列表（最新置顶）

### `GET /api/items?room={id}&after={id}`
获取指定 ID 之后的新消息（轮询用）

### `POST /api/items`
发布消息（multipart/form-data）

| 字段 | 说明 |
|------|------|
| `content` | 文字内容 |
| `room_id` | 房间 ID |
| `user_name` | 用户昵称 |
| `user_avatar` | 用户头像（emoji） |
| `files` | 附件（可选，可多个） |

### `GET /api/rooms`
获取活跃房间列表

### `GET /api/limits`
获取当前限制配置

### `PATCH /api/rooms`
重命名房间（JSON body: `{"old_id":"1001","new_id":"闲聊"}`）

### `PATCH /api/items/{id}/expire`
修改消息过期时间（JSON body: `{"time":"24h"}`，可选值：1h / 6h / 24h / 7d / 30d / never）

### `DELETE /api/items/{id}`
删除消息（同时删除附件文件）

### `GET /file/{filename}`
下载或查看上传的文件

---

## 开发

### 环境要求
- Go 1.25+（国内需配置代理：`go env -w GOPROXY=https://goproxy.cn,direct`）

### 构建

```powershell
# Windows
go build -o guestbook.exe .

# Linux（交叉编译）
$env:GOOS="linux"; $env:GOARCH="amd64"; $env:CGO_ENABLED="0"; go build -ldflags="-s -w" -o guestbook .
```

### 本地开发

```bash
go run .
# 打开 http://localhost:8080
```

修改前端文件后刷新浏览器即可（`web/` 从磁盘读取，非嵌入二进制）。

---

## 许可

MIT License
