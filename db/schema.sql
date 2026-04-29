-- MySQL 8.0+
-- 相亲 App：红娘激活聊天额度（limit） + “有来有回”计入已用额度（used）
-- 使用建议：在云数据库上新建一个 schema 名称后，把以下 SQL 导入即可

SET NAMES utf8mb4;

-- =========================
-- 基础表：用户/会话/消息
-- =========================

CREATE TABLE IF NOT EXISTS users (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  phone VARCHAR(20) NOT NULL,
  nickname VARCHAR(64) DEFAULT NULL,
  avatar VARCHAR(255) DEFAULT NULL,
  gender VARCHAR(2) DEFAULT NULL,         -- '男'/'女'
  birthday DATE DEFAULT NULL,
  city VARCHAR(64) DEFAULT NULL,
  intro VARCHAR(255) DEFAULT NULL,
  education VARCHAR(32) DEFAULT NULL,
  salary VARCHAR(32) DEFAULT NULL,
  marriage VARCHAR(32) DEFAULT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uniq_users_phone (phone),
  KEY idx_users_city (city)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 会话：A/B 双方的 pair
CREATE TABLE IF NOT EXISTS conversations (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_a_id BIGINT UNSIGNED NOT NULL,
  user_b_id BIGINT UNSIGNED NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uniq_conversation_pair (user_a_id, user_b_id),
  KEY idx_conversation_user_a (user_a_id),
  KEY idx_conversation_user_b (user_b_id),
  CONSTRAINT fk_conversation_user_a FOREIGN KEY (user_a_id) REFERENCES users (id) ON DELETE CASCADE,
  CONSTRAINT fk_conversation_user_b FOREIGN KEY (user_b_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 消息
CREATE TABLE IF NOT EXISTS messages (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  conversation_id BIGINT UNSIGNED NOT NULL,
  sender_id BIGINT UNSIGNED NOT NULL,
  content TEXT NOT NULL,
  message_type VARCHAR(16) NOT NULL DEFAULT 'text',
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_messages_conversation (conversation_id),
  KEY idx_messages_sender (sender_id),
  CONSTRAINT fk_messages_conversation FOREIGN KEY (conversation_id) REFERENCES conversations (id) ON DELETE CASCADE,
  CONSTRAINT fk_messages_sender FOREIGN KEY (sender_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- =========================
-- 红娘额度逻辑
-- =========================

-- 每个用户的配额：
-- - limit_total：总可激活（默认 10，可由红娘激活增加）
-- - used_count：已计入“有来有回”的会话数量（会话双方都至少发过一次消息）
CREATE TABLE IF NOT EXISTS chat_quota (
  user_id BIGINT UNSIGNED NOT NULL,
  limit_total INT NOT NULL DEFAULT 10,
  used_count INT NOT NULL DEFAULT 0,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (user_id),
  CONSTRAINT fk_quota_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 用来去重计数：同一个用户-会话，只会被计入一次
CREATE TABLE IF NOT EXISTS conversation_reciprocal_counts (
  user_id BIGINT UNSIGNED NOT NULL,
  conversation_id BIGINT UNSIGNED NOT NULL,
  counted_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (user_id, conversation_id),
  KEY idx_crc_conversation (conversation_id),
  KEY idx_crc_user (user_id),
  CONSTRAINT fk_crc_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
  CONSTRAINT fk_crc_conversation FOREIGN KEY (conversation_id) REFERENCES conversations (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 红娘激活日志（方便审计/回溯）
CREATE TABLE IF NOT EXISTS chat_quota_activations (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  user_id BIGINT UNSIGNED NOT NULL,
  extra_added INT NOT NULL,
  reason VARCHAR(255) DEFAULT NULL,
  activated_by VARCHAR(64) DEFAULT NULL,  -- 例如 'admin'/'matchmaker_user'
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  KEY idx_activation_user (user_id),
  CONSTRAINT fk_activation_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- =========================
-- 触发器：消息入库后，判断是否“有来有回”
-- =========================

DELIMITER $$

CREATE TRIGGER trg_messages_after_insert_reciprocal
AFTER INSERT ON messages
FOR EACH ROW
BEGIN
  DECLARE a_id BIGINT UNSIGNED;
  DECLARE b_id BIGINT UNSIGNED;
  DECLARE a_sent INT DEFAULT 0;
  DECLARE b_sent INT DEFAULT 0;

  -- 获取会话参与者
  SELECT user_a_id, user_b_id
    INTO a_id, b_id
  FROM conversations
  WHERE id = NEW.conversation_id
  LIMIT 1;

  -- 若会话不存在，直接结束（理论上不会发生）
  IF a_id IS NULL OR b_id IS NULL THEN
    RETURN;
  END IF;

  -- 判断双方是否都发过至少一条消息
  SELECT COUNT(*) INTO a_sent
  FROM messages
  WHERE conversation_id = NEW.conversation_id AND sender_id = a_id;

  SELECT COUNT(*) INTO b_sent
  FROM messages
  WHERE conversation_id = NEW.conversation_id AND sender_id = b_id;

  IF a_sent >= 1 AND b_sent >= 1 THEN
    /*
      并发安全版本：
      - conversation_reciprocal_counts 的主键 (user_id, conversation_id) 做去重
      - 使用 INSERT IGNORE + ROW_COUNT()：只有首次成功插入时才递增 used_count
      这样即使两个消息并发写入，也不会重复计数。
    */

    -- 1) 给 user_a 计数（去重）
    INSERT IGNORE INTO conversation_reciprocal_counts(user_id, conversation_id)
    VALUES (a_id, NEW.conversation_id);

    IF ROW_COUNT() = 1 THEN
      INSERT INTO chat_quota(user_id, limit_total, used_count)
      VALUES (a_id, 10, 1)
      ON DUPLICATE KEY UPDATE
        used_count = used_count + 1;
    END IF;

    -- 2) 给 user_b 计数（去重）
    INSERT IGNORE INTO conversation_reciprocal_counts(user_id, conversation_id)
    VALUES (b_id, NEW.conversation_id);

    IF ROW_COUNT() = 1 THEN
      INSERT INTO chat_quota(user_id, limit_total, used_count)
      VALUES (b_id, 10, 1)
      ON DUPLICATE KEY UPDATE
        used_count = used_count + 1;
    END IF;
  END IF;
END$$

DELIMITER ;

-- =========================
-- 提醒：上线使用前建议做的两点
-- 1) conversation 的 pair 唯一性需要你在创建会话时保证顺序一致（user_a_id < user_b_id 或类似规则）。
-- 2) 若“有来有回”是更严格的定义（例如必须包含对方首次回复才算），需要把触发器判定逻辑改掉。
-- =========================

