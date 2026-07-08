package orders

import (
	"net/http"
	"strconv"

	auth "github.com/basalam/backbone-auth-go"
	errs "github.com/basalam/backbone-errors-go"
	"github.com/basalam/go-service-template/internal/services"
	"github.com/labstack/echo/v4"
)

// GetOrderController handles GET /v1/orders/:id.
type GetOrderController struct {
	Orders services.OrderService
}

// Handle returns one of the authenticated user's orders.
func (ct *GetOrderController) Handle(c echo.Context) error {
	user, err := auth.AssureAuthenticated(c)
	if err != nil {
		return err
	}

	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || orderID <= 0 {
		return errs.Validation("general:invalid_id", "path", "id")
	}

	order, err := ct.Orders.Get(c.Request().Context(), user.ID, orderID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, ResourceFromModel(order))
}
