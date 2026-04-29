# UniApp 相亲 Demo

一个可直接演示的相亲应用 Demo（前端 UniApp + 后端 Go/Gin + MySQL）。

## 已有功能

- 推荐页 / 发现页（筛选）
- 用户详情页 + 打招呼
- 聊天列表 + 聊天窗口
- 个人资料编辑
- 中英切换（我的页）
- 红娘额度机制：
  - 默认可聊 10 人（按“有来有回”的会话计入）
  - 超限后可请求“红娘激活额度”

## 目录

- `pages/` 前端页面
- `components/` 通用组件
- `store/` Pinia 状态
- `utils/` 请求与 Mock
- `backend/` Go/Gin 后端
- `db/` MySQL 初始化脚本

## 快速体验（仅前端，无需后端）

当前已内置 **Mock 模式**（`utils/request.js` 中 `BASE_URL` 为空时自动启用），可直接在 HBuilderX 运行预览。

## 联调后端

1. 导入数据库：
   - 执行 `db/schema.sql`
   - 可选执行 `db/seed.sql`
2. 启动后端：
   - 进入 `backend/`
   - `go mod tidy`
   - 配置 `MYSQL_DSN`
   - `go run .`
3. 前端切到真实接口：
   - 在 `utils/request.js` 把 `BASE_URL` 改成你的后端地址（例如 `http://127.0.0.1:8080`）

## 说明

- 当前前端是“无登录演示模式”，后端通过 `X-User-Id` / `userId` / `DEMO_MODE` 来识别当前用户。
- 若用于正式环境，建议接回登录鉴权（JWT）并在后端开启严格权限校验。

