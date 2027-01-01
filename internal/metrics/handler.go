package metrics

import (
	"net/http"

	echoprometheus "github.com/labstack/echo-prometheus"
	"github.com/labstack/echo/v5"
)

func Handler(e *echo.Echo) {
	e.Use(echoprometheus.NewMiddleware(""))

	e.GET("/health", func(context *echo.Context) error {
		return context.String(http.StatusOK, "Healthy")
	})
	e.GET("/metrics", echoprometheus.NewHandler())
}
