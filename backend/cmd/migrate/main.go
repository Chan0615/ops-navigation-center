package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"gopkg.in/yaml.v3"
)

type config struct {
	Database struct {
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		Name     string `yaml:"name"`
		Charset  string `yaml:"charset"`
	} `yaml:"database"`
}

func main() {
	path := os.Getenv("OPS_NAV_CONFIG")
	if path == "" {
		path = "config.yaml"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	var cfg config
	if err = yaml.Unmarshal(data, &cfg); err != nil {
		log.Fatal(err)
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=true&loc=Local",
		cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.Name, cfg.Database.Charset)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err = db.Ping(); err != nil {
		log.Fatal("database connection failed: ", err)
	}

	hasColumn := func(name string) bool {
		var n int
		_ = db.QueryRow(`SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'systems' AND column_name = ?`, name).Scan(&n)
		return n > 0
	}

	if _, err := db.Exec(`INSERT IGNORE INTO categories (name, sort_order) VALUES ('客服平台',5),('外网',6)`); err != nil {
		log.Fatal("seed categories failed: ", err)
	}
	log.Println("seeded categories: 客服平台 / 外网")

	if !hasColumn("category_id") {
		if _, err := db.Exec(`ALTER TABLE systems ADD COLUMN category_id BIGINT NULL AFTER owner_name, ADD KEY idx_systems_category (category_id)`); err != nil {
			log.Fatal("add category_id failed: ", err)
		}
		log.Println("applied: add category_id")
	} else {
		log.Println("skip: category_id already exists")
	}

	if hasColumn("group_name") {
		if _, err := db.Exec(`INSERT IGNORE INTO categories(name) SELECT DISTINCT group_name FROM systems WHERE LENGTH(group_name) > 0`); err != nil {
			log.Fatal("backfill categories failed: ", err)
		}
		if _, err := db.Exec(`UPDATE systems s JOIN categories c ON c.name = s.group_name AND LENGTH(s.group_name) > 0 SET s.category_id = c.id`); err != nil {
			log.Fatal("backfill category_id failed: ", err)
		}
		if _, err := db.Exec(`ALTER TABLE systems DROP COLUMN group_name`); err != nil {
			log.Fatal("drop group_name failed: ", err)
		}
		log.Println("applied: backfill category_id + drop group_name")
	} else {
		log.Println("skip: group_name already migrated")
	}

	if !hasColumn("visibility") {
		if _, err := db.Exec(`ALTER TABLE systems ADD COLUMN visibility VARCHAR(16) NOT NULL DEFAULT 'private'`); err != nil {
			log.Fatal("add visibility failed: ", err)
		}
		log.Println("applied: add visibility")
	} else {
		log.Println("skip: visibility already exists")
	}

	log.Println("migration done")
}