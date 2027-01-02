package main

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

// rejectCrossSite returns a middleware that answers 403 to state-changing
// requests sent by a browser from another origin. Requests without browser
// headers, such as those from scripts, are allowed.
func rejectCrossSite() echo.MiddlewareFunc {
	protection := http.NewCrossOriginProtection()
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			req := c.Request()
			if err := protection.Check(req); err != nil && !isPlainHTTPHtmx(req) {
				return echo.NewHTTPError(http.StatusForbidden, "cross-site requests are not allowed").Wrap(err)
			}
			return next(c)
		}
	}
}

// isPlainHTTPHtmx reports whether htmx sent the request from a page that the
// browser does not consider secure, so without a Sec-Fetch-Site header.
//
// Such a request is safe even if its Origin and Host differ, which happens
// behind a reverse proxy that rewrites Host. Another site cannot add the
// HX-Request header, as browsers ask for a CORS permission that call-bell
// never grants.
func isPlainHTTPHtmx(req *http.Request) bool {
	return req.Header.Get("Sec-Fetch-Site") == "" && req.Header.Get("Hx-Request") == "true"
}
