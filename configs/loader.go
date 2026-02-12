package configs

import (
	"context"
	"database/sql"
	"os"
	"time"

	docs "skeleton-golang/api"
	"skeleton-golang/pkg/logger"
	"skeleton-golang/pkg/mysql"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	AppName         string
	AppEnv          string
	Mysql           mysql.MySQLInterface
	MySqlLatency    int64
}

var GlobalConfig AppConfig
var MysqlDB *sql.DB

func (cfg *AppConfig) Bootstrap(ctx context.Context) {

	log := logger.New("START_FILES_ENV")

	err := godotenv.Load(".env")
	if err != nil {
		log.Error("Arquivo .env não encontrado!", nil, err)
		os.Exit(1)
	}

	cfg.AppName = os.Getenv("APP_NAME")
	cfg.AppEnv = os.Getenv("APP_ENV")

	cfg.Mysql = mysql.New(
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USERNAME"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		5,
		5,
		time.Duration(60),
	)

	docs.SwaggerInfo.Title = "Swagger Skeleton API"
	docs.SwaggerInfo.Description = "This is a sample doc."
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Host = "petstore.swagger.io"
	docs.SwaggerInfo.BasePath = "/v1"
	docs.SwaggerInfo.Schemes = []string{"http", "https"}

}
