package main

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/nugrohoac/volley-tournament-backend/transport/http/match"

	"github.com/nugrohoac/volley-tournament-backend/cmd"
	"github.com/nugrohoac/volley-tournament-backend/transport/http/tournament"
)

func main() {
	e := echo.New()
	v := validator.New()

	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"}, // Or restrict to your frontend URL, e.g. []string{"http://localhost:3000"}
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	public := e.Group("/public")
	tournament.RegisterPathTournament(public, cmd.TournamentService, v)
	match.RegisterPathMatch(public, cmd.MatchService, v)

	if err := e.Start(":" + cmd.PortApp); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}
