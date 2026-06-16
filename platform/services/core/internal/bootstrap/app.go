package bootstrap

import (
	"fmt"
	"platform/core/internal/config"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type App struct {
	router *gin.Engine
	db     *gorm.DB
}

func NewApp(cfg config.ConfigStruct) (*App, error) {
	// Initialize database connection
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.MySQL.Username, cfg.MySQL.Password, cfg.MySQL.Host, cfg.MySQL.Port, cfg.MySQL.DBName)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	router := gin.Default()

	// TODO: 添加Router初始化和db初始化

	return &App{
		router: router,
		db:     db,
	}, nil
}

func (app *App) Start(cfg config.ConfigStruct) error {
	return app.router.Run(":" + cfg.Server.Port)
}

func (app *App) Stop() {
}
