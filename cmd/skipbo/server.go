package main

import (
	"log/slog"

	"github.com/claystation/skipbo/internal/controller"
	"github.com/claystation/skipbo/internal/db"
	"github.com/gin-gonic/gin"
)

func main() {
	slog.Info("Starting Clays Skip Bo Server (CSBS)")
	db := db.NewMemoryDB()
	r := gin.Default()
	controller.NewGameController(r, db)

	r.Run() // listen and serve on 0.0.0.0:8080
}
