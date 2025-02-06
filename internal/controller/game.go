package controller

import (
	"log/slog"

	"github.com/claystation/skipbo/internal/db"
	"github.com/claystation/skipbo/internal/models"
	"github.com/claystation/skipbo/internal/responses"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type GameController struct {
	db db.Database
}

func (g GameController) registerRoutes(r *gin.Engine) {
	game := r.Group("/game")
	{
		game.GET("/:id", g.GetGame)
		game.POST("", g.CreateGame)
	}
}

func NewGameController(r *gin.Engine, db db.Database) GameController {
	controller := GameController{
		db: db,
	}
	controller.registerRoutes(r)
	return controller
}

func (g *GameController) GetGame(ctx *gin.Context) {
	id := ctx.Param("id")
	gameId, err := uuid.Parse(id)
	if err != nil {
		slog.Error("Cannot parse game id", slog.Any("err", err))
		ctx.JSON(400, gin.H{
			"error": "invalid ID supplied",
		})
		return
	}
	game := g.db.GetGame(gameId)
	ctx.JSON(200, responses.ConvertToResponseGame(game))
}

func (g *GameController) CreateGame(ctx *gin.Context) {
	type NewGameRequest struct {
		Player1 string `json:"player1" binding:"required"`
		Player2 string `json:"player2" binding:"required"`
		Player3 string `json:"player3"`
		Player4 string `json:"player4"`
	}

	var req NewGameRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}
	players := []*models.Player{
		models.NewPlayer(req.Player1),
		models.NewPlayer(req.Player2),
	}
	if req.Player3 != "" {
		players = append(players, models.NewPlayer(req.Player3))
	}
	if req.Player4 != "" {
		players = append(players, models.NewPlayer(req.Player4))
	}

	game := models.NewGame(players)
	g.db.SaveGame(game)

	// Process the request and create the game
	ctx.JSON(201, responses.ConvertToResponseGame(game))
}
