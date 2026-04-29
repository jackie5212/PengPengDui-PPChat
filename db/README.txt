把这些 SQL 上传到你的云端数据库，用于初始化“红娘激活聊天额度 + 有来有回计数”相关数据结构。

当前脚本默认使用：
- MySQL 8.0（InnoDB）

关键逻辑：
1) `messages` 写入后触发器自动判断同一 `conversation` 的双方是否都发过至少一条消息。
2) 一旦双方都发过，则把该 `conversation` 计入双方各自的 `chat_quota.used_count`（通过 `conversation_reciprocal_counts` 表去重）。
3) “红娘激活”只需要更新 `chat_quota.limit_total`（最好同时写 activation 日志）。

你可以把后端“是否允许开聊”校验为：
`chat_quota.used_count < chat_quota.limit_total`

