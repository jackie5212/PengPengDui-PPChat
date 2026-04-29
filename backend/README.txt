后端（Go + Gin + MySQL）

接口路径（均在 /api 下）：
- GET  /api/recommend/list?page&pageSize
- GET  /api/discover/list?page&pageSize&gender&ageMin&ageMax&city&education
- GET  /api/user/detail?id=...
- PUT  /api/user/profile   (body: avatar,nickname,gender,birthday,city,intro)
- POST /api/chat/create   (body: { targetUserId })
- GET  /api/chat/conversations
- GET  /api/chat/messages?conversationId=...
- POST /api/chat/send     (body: { conversationId, content })
- POST /api/quota/activate (body: { extra, reason, activatedBy })
- GET  /api/quota/info

当前用户获取（用于你前端还没接登录态的联调）：
1) 优先读取 header: X-User-Id
2) 否则读取 query: userId=...
3) 否则读取环境 DEMO_MODE（默认 true）和 DEMO_USER_ID（默认 1）

环境变量：
- MYSQL_DSN：例如 root:password@tcp(1.2.3.4:3306)/xq?parseTime=true&charset=utf8mb4&loc=Local
- LISTEN_ADDR：默认 :8080
- DEMO_MODE：默认 true
- DEMO_USER_ID：默认 1

运行方式（你本地机器需要已安装 Go）：
1) 进入 d:\PP\backend
2) go mod tidy
3) set MYSQL_DSN=你的连接串
4) go run .

数据库准备：
把 d:\PP\db\schema.sql 导入你的 MySQL，并确认触发器可用。
触发表用于实现“有来有回计入 used_count”和并发不重复计数。

