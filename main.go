package main

import (
	"ImOverlord/call-bell/internal/button"
	"ImOverlord/call-bell/internal/config"
	"ImOverlord/call-bell/internal/env"
	"ImOverlord/call-bell/internal/logger"
	"ImOverlord/call-bell/internal/metrics"
	"ImOverlord/call-bell/internal/notification"
	"ImOverlord/call-bell/internal/responses"
	"fmt"
	"html/template"
	"io"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/rs/zerolog/log"
)

const responsesPath = "responses/jokes.yaml"

type Template struct {
	templates *template.Template
}

func (t *Template) Render(w io.Writer, name string, data any, _ echo.Context) error {
	return t.templates.ExecuteTemplate(w, name, data)
}

func newTemplates() *Template {
	return &Template{
		templates: template.Must(template.ParseGlob("views/*.html")),
	}
}

type State struct {
	Buttons []config.Buttons
	Message string
}

func main() {
	envConfig := env.Load()

	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.Use(middleware.RequestIDWithConfig(middleware.RequestIDConfig{
		RequestIDHandler: func(c echo.Context, s string) {
			c.Set("RequestID", s)
		},
	}))
	e.Use(logger.AddLogger())
	e.Use(logger.Middleware())
	e.Static("/", "views")
	e.Renderer = newTemplates()
	metrics.Handler(e)

	var notificationService notification.Notification
	switch envConfig.NotificationType {
	case "mattermost", "slack":
		notificationService = notification.NewSlackNotification(envConfig.NotificationURL)
	case "chatto":
		notificationService = notification.NewChattoNotification(envConfig.NotificationURL)
	case "ntfy":
		notificationService = notification.NewNtfyNotification(envConfig.NotificationURL)
	default:
		log.Fatal().Msg("NotificationType is invalid")
	}

	conf := config.ReadConfig()
	defaultResponses, loadErr := responses.Load(responsesPath)
	if loadErr != nil {
		log.Fatal().Err(loadErr).Msg("Unable to load responses")
	}
	buttons, loadErr := button.NewMap(conf.Buttons, defaultResponses)
	if loadErr != nil {
		log.Fatal().Err(loadErr).Msg("Unable to load buttons")
	}
	// Used when the requested type matches no configured button.
	unknownButton, loadErr := button.New(config.Buttons{Message: "button has been clicked"}, defaultResponses)
	if loadErr != nil {
		log.Fatal().Err(loadErr).Msg("Unable to create the default button")
	}

	e.GET("/", func(context echo.Context) error {
		return context.Render(http.StatusOK, "index", State{Buttons: conf.Buttons})
	})

	e.POST("/notify", func(context echo.Context) error {
		logger := logger.GetContextLogger(context)
		btn, found := buttons[context.QueryParam("type")]
		if !found {
			btn = unknownButton
		}
		if err := notificationService.Notify(btn.Message); err != nil {
			logger.Error().Err(err).Msg("Error while creating notification")
			return context.Render(
				http.StatusInternalServerError,
				"message",
				State{Buttons: conf.Buttons, Message: "Error"},
			)
		}
		response, err := btn.Response()
		if err != nil {
			logger.Error().Err(err).Msg("Failed to pick a response")
		}
		return context.Render(http.StatusOK, "message", State{Buttons: conf.Buttons, Message: response})
	})
	log.Info().Msgf("Starting server on port %s", envConfig.Port)
	log.Fatal().Err(e.Start(fmt.Sprintf(":%s", envConfig.Port))).Msg("Error while starting HTTP server")
}
