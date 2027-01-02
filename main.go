package main

import (
	"ImOverlord/call-bell/internal/button"
	"ImOverlord/call-bell/internal/config"
	"ImOverlord/call-bell/internal/env"
	"ImOverlord/call-bell/internal/logger"
	"ImOverlord/call-bell/internal/metrics"
	"ImOverlord/call-bell/internal/notification"
	"ImOverlord/call-bell/internal/responses"
	"context"
	"fmt"
	"html/template"
	"io"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/rs/zerolog/log"
)

const responsesPath = "responses/jokes.yaml"

type Template struct {
	templates *template.Template
}

func (t *Template) Render(_ *echo.Context, w io.Writer, name string, data any) error {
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
	// Failed shows the call error instead of Message.
	Failed bool
}

// withButton calls next with the button named by the type query parameter.
// It rejects the request if the type is missing or matches no button.
func withButton(
	buttons map[string]*button.Button,
	next func(c *echo.Context, btn *button.Button) error,
) echo.HandlerFunc {
	return func(c *echo.Context) error {
		buttonType := c.QueryParam("type")
		if buttonType == "" {
			return echo.NewHTTPError(http.StatusBadRequest, "the type query parameter is required")
		}
		btn, found := buttons[buttonType]
		if !found {
			return echo.NewHTTPError(http.StatusNotFound, "no button has this type")
		}
		return next(c, btn)
	}
}

func main() {
	envConfig := env.Load()

	e := echo.New()
	e.Use(middleware.RequestIDWithConfig(middleware.RequestIDConfig{
		RequestIDHandler: func(c *echo.Context, s string) {
			c.Set("RequestID", s)
		},
	}))
	e.Use(logger.AddLogger())
	e.Use(logger.Middleware())
	e.Static("/", "views")
	e.Renderer = newTemplates()
	metrics.Handler(e)

	httpClient := notification.NewHTTPClient()
	var notificationService notification.Notification
	switch envConfig.NotificationType {
	case "mattermost", "slack":
		notificationService = notification.NewSlackNotification(envConfig.NotificationURL, httpClient)
	case "chatto":
		notificationService = notification.NewChattoNotification(envConfig.NotificationURL, httpClient)
	case "ntfy":
		notificationService = notification.NewNtfyNotification(envConfig.NotificationURL, httpClient)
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
	for _, btn := range conf.Buttons {
		if btn.Type == "" {
			log.Warn().Str("text", btn.Text).Msg("Button has no type, its calls will be rejected")
		}
	}

	e.GET("/", func(c *echo.Context) error {
		return c.Render(http.StatusOK, "index", State{Buttons: conf.Buttons})
	})

	e.POST("/notify", withButton(buttons, func(c *echo.Context, btn *button.Button) error {
		logger := logger.GetContextLogger(c)
		// The call must still go out if the caller closes the page, so the
		// context is detached from the request's cancellation.
		ctx := context.WithoutCancel(c.Request().Context())
		if err := notificationService.Notify(ctx, btn.Message); err != nil {
			logger.Error().Err(err).Msg("Error while creating notification")
			return c.Render(
				http.StatusInternalServerError,
				"message",
				State{Buttons: conf.Buttons, Failed: true},
			)
		}
		response, err := btn.Response()
		if err != nil {
			logger.Error().Err(err).Msg("Failed to pick a response")
		}
		return c.Render(http.StatusOK, "message", State{Buttons: conf.Buttons, Message: response})
	}), rejectCrossSite())
	log.Info().Msgf("Starting server on port %s", envConfig.Port)
	server := echo.StartConfig{Address: fmt.Sprintf(":%s", envConfig.Port), HideBanner: true, HidePort: true}
	// A context that is never cancelled leaves SIGINT and SIGTERM to stop the process.
	log.Fatal().Err(server.Start(context.Background(), e)).Msg("Error while starting HTTP server")
}
