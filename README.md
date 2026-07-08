# go-service-template — قالب میکروسرویس Go/Echo باسلام

قالب پایه برای مهاجرت سرویس‌های پایتونی (FastAPI) به Go. ساختار، همان مدل ذهنی
سرویس‌هایی مثل order و salam-gate است — با اسکلت استاندارد Go.

## شروع یک سرویس جدید

```bash
cp -r go-service-template my-service && cd my-service
make rename NAME=my-service      # یا sed دستی؛ ماژول و APP_NAME عوض می‌شود
cp .env.example .env             # مقادیر لوکال
go build ./...
```

## چهار باینری (مثل چهار deployable پایتونی)

| باینری | معادل پایتون | اجرا |
|---|---|---|
| `cmd/api` | `app.py` | `go run ./cmd/api` |
| `cmd/worker` | `worker.py` | `go run ./cmd/worker` (`--worker <name>` برای یک ورکر) |
| `cmd/scheduler` | `scheduler.py` | `go run ./cmd/scheduler` |
| `cmd/console` | `console.py` | `go run ./cmd/console orders:backfill --dry-run` |

داکر: یک ایمیج، انتخاب باینری با آرگومان (`docker run img worker`) — سازگار با Titan.
بیلد ایمیج تا قبل از publish شدن backbone از پوشه‌ی والد: `make docker-build`.

## ساختار

```
internal/
├── setup/        # همتای src/setup: config (env+default)، logger، sentry،
│                 # database (چند-DB با Registry)، redis، kafka، auth، translator،
│                 # app.go = ریشه‌ی ترکیب (repos + sdks + services)
├── api/
│   ├── server.go              # زنجیره‌ی میدلور: recover→request-id→log→auth→client-secret
│   ├── controllers/           # endpointهای سیستمی: /health-check، /metrics (با secret)
│   └── v1/<domain>/           # هر endpoint یک struct با Handle — بدون ارث‌بری
├── database/{models,repositories,migrations}
├── services/     # contracts.go (اینترفیس‌ها = درز mock) + پیاده‌سازی‌ها
├── sdks/internals/<service>/  # الگوی SDK داخلی (نمونه: wallet)
├── workers/      # کانسیومر Kafka + ورکر شاردشده
├── jobs/         # کرون‌جاب‌ها
└── console/      # دستورات cobra
```

## الگوی کنترلر (بدون کلاس پایه)

```go
func (ct *CreateOrderController) Handle(c echo.Context) error {
    user, err := auth.AssurePermission(c, "order.create")  // 401/403
    if err != nil { return err }
    var req CreateOrderRequest
    if err := c.Bind(&req); err != nil { return err }
    if err := c.Validate(req); err != nil { return err }   // 422 هم‌شکل FastAPI
    order, err := ct.Orders.Create(c.Request().Context(), user.ID, req.ToInput())
    if err != nil { return err }                           // errs.* → هندلر مرکزی
    return c.JSON(http.StatusCreated, ResourceFromModel(order))
}
```

خطاها فقط `return` می‌شوند؛ `errs.EchoHTTPErrorHandler` (در server.go) همه را یکدست
رندر می‌کند: `errs.Validation("order:not_found", "path", "id")` → 422 با پیام فارسی از
`resources/translation/phrases.json`؛ `errs.NotFound/Forbidden/...` → `{"message": ...}`؛
خطای ناشناخته → Sentry + «Internal Server Error» (در Debug کامل).

## احراز هویت

- میدلور auth سراسری و Optional است: توکن Bearer → whoami سرویس auth (با کش redis) →
  `User` روی `context.Context`. در هر لایه: `auth.CurrentUser(ctx)` / `auth.MustUser(ctx)`.
- کنترلرها با `auth.AssureAuthenticated(c)` / `AssurePermission(c, "perm")` تصمیم می‌گیرند.
- **TEST_MODE=true**: هدر `Authorization` همان user id و `Permissions` یک CSV است — تست و
  توسعه بدون سرویس auth (helper تست: `testauth.AsUser(req, "42", "order.create")`).
- سرویس‌به‌سرویس: `X-Client-Secret` مقابل `CLIENT_SECRETS` → ‏`auth.AssureClient(c, "order_processing")`.

## دیتابیس (backbone-orm)

```go
// مدل: تگ‌های bun + orm.Base (+ orm.SoftDeletes برای حذف نرم)
type Order struct {
    bun.BaseModel `bun:"table:app.orders,alias:o"`
    orm.Base
    orm.SoftDeletes
    UserID int64        `bun:"user_id"`
    Items  []*OrderItem `bun:"rel:has-many,join:id=order_id"`
}

// ریپازیتوری: embed جنریک + متدهای خاص
type OrderRepository struct{ orm.Repository[*models.Order] }

// تراکنش: tx روی context سوار می‌شود؛ همان متدهای repo داخل و خارج tx کار می‌کنند
err := orm.RunInTx(ctx, repo.DB(), func(ctx context.Context) error {
    if err := orders.Create(ctx, o); err != nil { return err }
    return items.CreateMany(ctx, list)
})
```

**چند دیتابیس**: در `setup/database.go` با `reg.Register(ctx, "analytics", ...)` ثبت کنید و
ریپازیتوری را با `reg.MustDB("analytics")` بسازید؛ تراکنش‌های هر کانکشن ایزوله‌اند.

**صفحه‌بندی**: `repo.Paginate(ctx, q, orm.Cursor{Sort:"created_at", Desc:true, Limit:20, After:cursor})`
— keyset با tiebreaker اجباری روی id؛ خروجی `{data, next_cursor, has_more}`.

## افزودن نسخه‌ی جدید API

پکیج `internal/api/v2` بسازید (routes.go + پکیج‌های دامنه با DTOهای خودش) و در
`api/server.go` سطر `v2.RegisterRoutes(e.Group("/v2"), app)` را باز کنید. سرویس‌ها مشترک‌اند؛ DTOها per-version.

## تست و verify

```bash
go test ./...                                # کنترلر (mock سرویس + TestMode) و بقیه
migrate -path internal/database/migrations -database "$DSN" up
ORM_TEST_DSN=$DSN go test ./internal/database/...   # تست‌های integration ریپازیتوری

# دود‌آزمایی دستی (TEST_MODE=true):
go run ./cmd/api
curl localhost:8080/health-check
curl -X POST localhost:8080/v1/orders \
  -H "Authorization: 42" -H "Permissions: order.create" \
  -H "Content-Type: application/json" \
  -d '{"items":[{"title":"شال","price":100000}]}'          # → 201
# بدون Permissions → 403 ، آیتم خالی → 422 {detail:[...]}
curl "localhost:8080/v1/orders?limit=2" -H "Authorization: 42"   # صفحه‌بندی cursor
```

نکته‌ی شبکه: در صورت 403 از `proxy.golang.org`، از `GOPROXY=https://goproxy.io,direct` استفاده کنید.
