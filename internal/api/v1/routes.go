// Package v1 wires the /v1 route tree. API versioning is package-per-
// version: to add /v2, create internal/api/v2 (its own routes.go + domain
// packages with their own DTOs) and mount it in api/server.go — services
// are shared, DTOs are not.
package v1

import (
	"github.com/basalam/go-service-template/internal/api/v1/orders"
	"github.com/basalam/go-service-template/internal/setup"
	"github.com/labstack/echo/v4"
)

// RegisterRoutes mounts every v1 endpoint group.
func RegisterRoutes(g *echo.Group, app *setup.App) {
	registerOrderRoutes(g, app)
}

func registerOrderRoutes(g *echo.Group, app *setup.App) {
	create := orders.CreateOrderController{Orders: app.Services.Orders}
	get := orders.GetOrderController{Orders: app.Services.Orders}
	list := orders.ListOrdersController{Orders: app.Services.Orders}

	g.POST("/orders", create.Handle)
	g.GET("/orders", list.Handle)
	g.GET("/orders/:id", get.Handle)
}
