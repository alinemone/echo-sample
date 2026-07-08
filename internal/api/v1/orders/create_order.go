package orders

import (
	"net/http"

	auth "github.com/basalam/backbone-auth-go"
	"github.com/basalam/go-service-template/internal/services"
	"github.com/labstack/echo/v4"
)

// CreateOrderController handles POST /v1/orders. One struct per endpoint,
// constructor-injected dependencies, no base class: the authorize → bind →
// validate → service pipeline is written out linearly, and every error is
// simply returned — the central error handler renders it.
type CreateOrderController struct {
	Orders services.OrderService
}

// Handle creates an order for the authenticated user.
func (ct *CreateOrderController) Handle(c echo.Context) error {
	// authorize
	user, err := auth.AssurePermission(c, "order.create")
	if err != nil {
		return err
	}

	// bind + validate (validation failures render as FastAPI-shape 422)
	var req CreateOrderRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(req); err != nil {
		return err
	}

	// process
	order, err := ct.Orders.Create(c.Request().Context(), user.ID, req.ToInput())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, ResourceFromModel(order))
}
