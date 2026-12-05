package updatechecks

import (
	"net/http"

	"go.laravel.com/web"

	"app/services"
)

func Store(r *web.Request) *web.Response {
	checker := services.From(r).Updates
	if checker == nil {
		return web.Abort(http.StatusNotFound)
	}

	result, err := checker.Check(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(result)
}
