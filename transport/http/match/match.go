package match

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"

	matchSvc "github.com/nugrohoac/volley-tournament-backend/application/match/service"
	"github.com/nugrohoac/volley-tournament-backend/model"
)

type handler struct {
	svc matchSvc.Service
	vld *validator.Validate
}

func (h *handler) getActive(c *echo.Context) error {
	filter := model.MatchFilter{}

	if tIDStr := c.QueryParam("tournament_id"); tIDStr != "" {
		tID, err := strconv.Atoi(tIDStr)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}
		filter.TournamentID = uint64(tID)
	}

	if dateStr := c.QueryParam("date"); dateStr != "" {
		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}
		filter.Date = date
	}

	m, err := h.svc.Fetch(c.Request().Context(), filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, m)
}

func RegisterPathMatch(e *echo.Group, svc matchSvc.Service, vld *validator.Validate) {
	h := &handler{
		svc: svc,
		vld: vld,
	}

	e.GET("/match", h.getActive)
}
