-- 可选：初始化一些示例用户和 quota（真正项目由注册接口创建即可）

SET NAMES utf8mb4;

-- 示例用户
INSERT INTO users (phone, nickname, gender, city, intro)
VALUES
  ('13800000001', 'Alice', '女', '上海', '喜欢旅行'),
  ('13800000002', 'Bob', '男', '北京', '喜欢运动')
ON DUPLICATE KEY UPDATE nickname = VALUES(nickname);

-- 初始化 quota：used_count=0, limit_total=10
-- 由于 users.id 是自增，这里用 phone 查到 id 再插入 quota。
INSERT IGNORE INTO chat_quota(user_id, limit_total, used_count)
SELECT id, 10, 0
FROM users
WHERE phone IN ('13800000001', '13800000002');

