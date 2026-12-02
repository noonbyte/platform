package api

import (
	sdk "github.com/getsentry/sentry-go"
	fibersentry "github.com/gofiber/contrib/v3/sentry"

	"github.com/gofiber/fiber/v3"
)

func InternalServerError(c fiber.Ctx, err error) error {

	if err != nil {
		if hub := fibersentry.GetHubFromContext(c); hub != nil {
			hub.WithScope(func(scope *sdk.Scope) {
				scope.SetTag("http.method", c.Method())
				scope.SetTag("http.path", c.Path())

				hub.CaptureException(err)
			})
		} else {
			sdk.CaptureException(err)
		}
	}

	return ErrorResponse(c, fiber.StatusInternalServerError, Error{
		Code:        "ERR_INTERNAL_ERROR",
		Description: "Something went wrong! Please try again later.",
	})
}
