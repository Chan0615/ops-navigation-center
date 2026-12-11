USE ops_navigation;

-- 可见范围：public（公开，所有登录用户可见）/ private（仅负责人和管理员可见）
-- 幂等执行，重复跑不会报错。也推荐直接用：go run ./cmd/migrate

SET @has_vis = (SELECT COUNT(*) FROM information_schema.columns
  WHERE table_schema = DATABASE() AND table_name = 'systems' AND column_name = 'visibility');
SET @sql = IF(@has_vis = 0,
  'ALTER TABLE systems ADD COLUMN visibility VARCHAR(16) NOT NULL DEFAULT ''private''',
  'SELECT ''visibility: exists, skip'' AS info');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;