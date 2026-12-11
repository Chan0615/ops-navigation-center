USE ops_navigation;

-- 去环境、去团队，新增分组字段（适用于按旧 001_init.sql 建好的库）。
-- 幂等执行：重复运行不会报 1060 Duplicate column 之类的错误。

SET @v_group = (SELECT COUNT(*) FROM information_schema.columns
  WHERE table_schema = DATABASE() AND table_name = 'systems' AND column_name = 'group_name');
SET @sql = IF(@v_group = 0,
  'ALTER TABLE systems ADD COLUMN group_name VARCHAR(64) NOT NULL DEFAULT ''未分组'' AFTER owner_name',
  'SELECT ''group_name: already exists, skip'' AS info');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @v_env = (SELECT COUNT(*) FROM information_schema.columns
  WHERE table_schema = DATABASE() AND table_name = 'systems' AND column_name = 'environment');
SET @sql = IF(@v_env > 0,
  'ALTER TABLE systems DROP COLUMN environment',
  'SELECT ''environment: already dropped, skip'' AS info');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @v_team = (SELECT COUNT(*) FROM information_schema.columns
  WHERE table_schema = DATABASE() AND table_name = 'systems' AND column_name = 'team');
SET @sql = IF(@v_team > 0,
  'ALTER TABLE systems DROP COLUMN team',
  'SELECT ''team: already dropped, skip'' AS info');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;