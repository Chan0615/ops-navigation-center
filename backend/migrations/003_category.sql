USE ops_navigation;

-- 用 categories 表承载「分组」：systems 增加 category_id，废弃 group_name。
-- 幂等执行，重复跑不会报错。也推荐直接用：go run ./cmd/migrate

INSERT IGNORE INTO categories(name, sort_order) VALUES ('客服平台', 5), ('外网', 6);

SET @has_cat = (SELECT COUNT(*) FROM information_schema.columns
  WHERE table_schema = DATABASE() AND table_name = 'systems' AND column_name = 'category_id');
SET @sql = IF(@has_cat = 0,
  'ALTER TABLE systems ADD COLUMN category_id BIGINT NULL AFTER owner_name, ADD KEY idx_systems_category (category_id)',
  'SELECT ''category_id: exists, skip'' AS info');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @has_gn = (SELECT COUNT(*) FROM information_schema.columns
  WHERE table_schema = DATABASE() AND table_name = 'systems' AND column_name = 'group_name');

SET @sql = IF(@has_gn > 0,
  'INSERT IGNORE INTO categories(name) SELECT DISTINCT group_name FROM systems WHERE LENGTH(group_name) > 0',
  'SELECT ''group_name: already migrated, skip'' AS info');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = IF(@has_gn > 0,
  'UPDATE systems s JOIN categories c ON c.name = s.group_name AND LENGTH(s.group_name) > 0 SET s.category_id = c.id',
  'SELECT ''group_name: already migrated, skip'' AS info');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

SET @sql = IF(@has_gn > 0,
  'ALTER TABLE systems DROP COLUMN group_name',
  'SELECT ''group_name: already dropped, skip'' AS info');
PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;