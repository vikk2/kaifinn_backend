package main

import (
	"fmt"

	"kaifinn-api/configs"
	"kaifinn-api/configs/database"
	"kaifinn-api/configs/redis"
	"kaifinn-api/handler"
	"kaifinn-api/router"
)

func main(){
	app_configs := configs.NewConfig();

	app := router.New()

	db_pool := database.GetDB();
	defer db_pool.Close();

	// redis
	rds := redis.NewRedisClient()

	handler.NewServiceHandler(app, db_pool, rds)

	app.Listen(fmt.Sprintf("%s:%d", app_configs.AppHost, app_configs.AppPort))
}