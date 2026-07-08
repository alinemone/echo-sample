package orders

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	auth "github.com/basalam/backbone-auth-go"
	"github.com/basalam/backbone-auth-go/testauth"
	errs "github.com/basalam/backbone-errors-go"
	orm "github.com/basalam/backbone-orm-go"
	"github.com/basalam/go-service-template/internal/database/models"
	"github.com/basalam/go-service-template/internal/services"
	"github.com/labstack/echo/v4"
)

// mockOrderService is a hand-rolled mock of services.OrderService.
type mockOrderService struct {
	created *models.Order
	err     error
	gotUser int64
	gotIn   services.CreateOrderInput
}

func (m *mockOrderService) Create(_ context.Context, userID int64, in services.CreateOrderInput) (*models.Order, error) {
	m.gotUser, m.gotIn = userID, in
	return m.created, m.err
}

func (m *mockOrderService) Get(_ context.Context, userID, orderID int64) (*models.Order, error) {
	if m.created != nil && m.created.ID == orderID && m.created.UserID == userID {
		return m.created, nil
	}
	return nil, errs.NotFound("order:not_found")
}

func (m *mockOrderService) List(context.Context, int64, string, int) (orm.Page[*models.Order], error) {
	return orm.Page[*models.Order]{Items: []*models.Order{}}, nil
}

func (m *mockOrderService) ExpireStale(context.Context) (int64, error) { return 0, nil }

// newTestServer assembles the same edge stack as api.NewServer (error
// handler, validator, test-mode auth) without needing any infrastructure.
func newTestServer(svc services.OrderService) *echo.Echo {
	e := echo.New()
	e.HTTPErrorHandler = errs.EchoHTTPErrorHandler(errs.HandlerConfig{})
	e.Validator = errs.NewEchoValidator()
	e.Use(auth.Middleware(auth.MiddlewareConfig{TestMode: true, Optional: true}))

	create := CreateOrderController{Orders: svc}
	get := GetOrderController{Orders: svc}
	list := ListOrdersController{Orders: svc}
	e.POST("/v1/orders", create.Handle)
	e.GET("/v1/orders", list.Handle)
	e.GET("/v1/orders/:id", get.Handle)
	return e
}

const validBody = `{"items":[{"title":"شال","price":100000},{"title":"عسل","price":250000}]}`

func request(e *echo.Echo, method, path, body string, decorate func(*http.Request)) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	}
	if decorate != nil {
		decorate(req)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestCreateOrder(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		decorate   func(*http.Request)
		wantStatus int
	}{
		{
			name:       "anonymous is 401",
			body:       validBody,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "missing permission is 403",
			body:       validBody,
			decorate:   func(r *http.Request) { testauth.AsUser(r, "42", "order.read") },
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "empty items is 422",
			body:       `{"items":[]}`,
			decorate:   func(r *http.Request) { testauth.AsUser(r, "42", "order.create") },
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name:       "zero price is 422",
			body:       `{"items":[{"title":"x","price":0}]}`,
			decorate:   func(r *http.Request) { testauth.AsUser(r, "42", "order.create") },
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name:       "happy path is 201",
			body:       validBody,
			decorate:   func(r *http.Request) { testauth.AsUser(r, "42", "order.create") },
			wantStatus: http.StatusCreated,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockOrderService{created: &models.Order{
				Base:   orm.Base{ID: 7},
				UserID: 42, Status: models.OrderStatusPending, Amount: 350000,
			}}
			e := newTestServer(svc)
			rec := request(e, http.MethodPost, "/v1/orders", tc.body, tc.decorate)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s", rec.Code, tc.wantStatus, rec.Body.String())
			}
			if tc.wantStatus == http.StatusUnprocessableEntity {
				var body errs.ValidationBody
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body.Detail) == 0 {
					t.Errorf("422 must have FastAPI shape: %s", rec.Body.String())
				}
			}
			if tc.wantStatus == http.StatusCreated {
				if svc.gotUser != 42 || len(svc.gotIn.Items) != 2 {
					t.Errorf("service received user=%d items=%d", svc.gotUser, len(svc.gotIn.Items))
				}
				var res OrderResource
				if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || res.ID != 7 {
					t.Errorf("bad resource: %s", rec.Body.String())
				}
			}
		})
	}
}

func TestGetOrder(t *testing.T) {
	svc := &mockOrderService{created: &models.Order{Base: orm.Base{ID: 7}, UserID: 42}}
	e := newTestServer(svc)

	rec := request(e, http.MethodGet, "/v1/orders/7", "", func(r *http.Request) { testauth.AsUser(r, "42") })
	if rec.Code != http.StatusOK {
		t.Fatalf("own order: status = %d, body %s", rec.Code, rec.Body.String())
	}

	// Another user's order is a 404, never a 403 leak of existence.
	rec = request(e, http.MethodGet, "/v1/orders/7", "", func(r *http.Request) { testauth.AsUser(r, "99") })
	if rec.Code != http.StatusNotFound {
		t.Fatalf("foreign order: status = %d, want 404", rec.Code)
	}

	rec = request(e, http.MethodGet, "/v1/orders/not-a-number", "", func(r *http.Request) { testauth.AsUser(r, "42") })
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("bad id: status = %d, want 422", rec.Code)
	}
}
