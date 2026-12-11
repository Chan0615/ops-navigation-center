package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"gopkg.in/yaml.v3"
)

// Config 应用配置（config.yaml）
type Config struct {
	Server struct {
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
	} `yaml:"server"`
	Database struct {
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		Name     string `yaml:"name"`
		Charset  string `yaml:"charset"`
	} `yaml:"database"`
	Auth struct {
		DevUser string `yaml:"dev_user"`
	} `yaml:"auth"`
	LDAP string `yaml:"ldap"`
}

// App 应用依赖集合
type App struct {
	db        *sql.DB
	config    Config
	uploadDir string
}

func loadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var config Config
	err = yaml.Unmarshal(data, &config)
	return config, err
}

func main() {
	configPath := os.Getenv("OPS_NAV_CONFIG")
	if configPath == "" {
		configPath = "config.yaml"
	}
	config, err := loadConfig(configPath)
	if err != nil {
		log.Fatal(err)
	}
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=true&loc=Local", config.Database.User, config.Database.Password, config.Database.Host, config.Database.Port, config.Database.Name, config.Database.Charset)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err = db.Ping(); err != nil {
		log.Fatal("database connection failed: ", err)
	}

	uploadDir := os.Getenv("OPS_NAV_UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "uploads"
	}
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Fatal("create upload dir failed: ", err)
	}

	app := &App{db: db, config: config, uploadDir: uploadDir}

	// 保证始终至少有一个管理员：库里没有任何 admin 时，把最早注册的用户提升为管理员。
	var adminCount int
	if err = db.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'admin'").Scan(&adminCount); err == nil && adminCount == 0 {
		var firstID int64
		var firstUser string
		if err = db.QueryRow("SELECT id, username FROM users ORDER BY id LIMIT 1").Scan(&firstID, &firstUser); err == nil {
			if _, err = db.Exec("UPDATE users SET role = 'admin' WHERE id = ?", firstID); err == nil {
				log.Printf("no admin found, promoted first user %s (id=%d) to admin", firstUser, firstID)
			}
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", app.health)
	mux.HandleFunc("POST /api/v1/auth/login", app.login)
	mux.HandleFunc("GET /api/v1/me", app.me)
	mux.HandleFunc("GET /api/v1/users", app.listUsers)
	mux.HandleFunc("PUT /api/v1/users/{id}", app.updateUserRole)
	mux.HandleFunc("GET /api/v1/navigation/home", app.home)
	mux.HandleFunc("GET /api/v1/systems", app.listSystems)
	mux.HandleFunc("POST /api/v1/systems", app.createSystem)
	mux.HandleFunc("PUT /api/v1/systems/{id}", app.updateSystem)
	mux.HandleFunc("DELETE /api/v1/systems/{id}", app.deleteSystem)
	mux.HandleFunc("POST /api/v1/systems/{id}/favorite", app.favorite)
	mux.HandleFunc("DELETE /api/v1/systems/{id}/favorite", app.unfavorite)
	mux.HandleFunc("GET /api/v1/categories", app.categories)
	mux.HandleFunc("GET /api/v1/groups", app.groups)
	mux.HandleFunc("GET /api/v1/tags", app.tags)
	mux.HandleFunc("POST /api/v1/upload", app.uploadIcon)
	mux.Handle("GET /uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir(uploadDir))))
	server := &http.Server{Addr: fmt.Sprintf("%s:%d", config.Server.Host, config.Server.Port), Handler: cors(mux)}
	log.Printf("ops navigation center listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization,X-User-Name")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}
		next.ServeHTTP(w, r)
	})
}
