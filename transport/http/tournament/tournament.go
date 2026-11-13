package tournament

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"

	tourSvc "github.com/nugrohoac/volley-tournament-backend/application/tournament/service"
)

type handler struct {
	svc tourSvc.Service
	vld *validator.Validate
}

func (h *handler) getActive(c *echo.Context) error {
	t, err := h.svc.GetActive(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err)
	}

	return c.JSON(http.StatusOK, t)
}

func RegisterPathTournament(e *echo.Group, svc tourSvc.Service, vld *validator.Validate) {
	h := &handler{
		svc: svc,
		vld: vld,
	}

	e.GET("/tournament/active", h.getActive)
}
