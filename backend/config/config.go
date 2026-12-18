package config

import (
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
	"net/url"
	"os"
	"sharevault/models"
	"strconv"
)

type Config struct {
	Secret      []byte
	Origin, Dir string
	Limit       int64
}

func Load() (Config, *gorm.DB) {
	// Environment variables take priority over backend and Compose defaults.
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")
	c := Config{[]byte(os.Getenv("JWT_SECRET")), os.Getenv("WEB_ORIGIN"), os.Getenv("UPLOAD_DIR"), 25 << 20}
	if c.Dir == "" {
		c.Dir = "uploads"
	}
	if c.Origin == "" {
		c.Origin = "http://localhost:5173"
	}
	if v := os.Getenv("MAX_UPLOAD_MB"); v != "" {
		n, e := strconv.ParseInt(v, 10, 32)
		if e != nil || n < 1 {
			log.Fatal("Invalid MAX_UPLOAD_MB")
		}
		c.Limit = n << 20
	}
	if len(c.Secret) < 32 {
		log.Fatal("Set JWT_SECRET (32+ bytes)")
	}
	if err := os.MkdirAll(c.Dir, 0700); err != nil {
		log.Fatal(err)
	}
	db, err := Open(databaseURL())
	if err != nil {
		log.Fatal("Database connection or migration failed")
	}
	return c, db
}

func databaseURL() string {
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		return dsn
	}
	if os.Getenv("POSTGRES_PASSWORD") == "" {
		log.Fatal("Set DATABASE_URL or POSTGRES_PASSWORD")
	}
	host := os.Getenv("DB_HOST")
	if host == "" {
		host = "localhost:5433"
	}
	u := url.URL{Scheme: "postgres", Host: host, User: url.UserPassword(os.Getenv("POSTGRES_USER"), os.Getenv("POSTGRES_PASSWORD")), Path: "/" + os.Getenv("POSTGRES_DB"), RawQuery: "sslmode=disable"}
	return u.String()
}

func Open(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true, Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return nil, err
	}
	return db, db.AutoMigrate(&models.User{}, &models.File{}, &models.ShareLink{})
}
