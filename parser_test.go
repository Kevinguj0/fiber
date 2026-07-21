package fiber

import (
	"testing"

	"github.com/gofiber/fiber/v2/utils"
	"github.com/valyala/fasthttp"
)

type UserRequest struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	IsAdmin  bool   `json:"is_admin"`
}

func Test_BodyParser_StructReuse(t *testing.T) {
	app := New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{}).(*Ctx)
	defer app.ReleaseCtx(c)

	// Pre-populate struct (simulating a dirty object from sync.Pool)
	user := UserRequest{
		Username: "alice",
		Role:     "admin",
		IsAdmin:  true,
	}

	// Subsequent payload missing 'role' and 'is_admin'
	jsonPayload := []byte(`{"username": "bob"}`)
	c.Request().SetBody(jsonPayload)
	c.Request().Header.SetContentType(MIMEApplicationJSON)

	err := c.BodyParser(&user)
	utils.AssertEqual(t, nil, err)

	// Assertions to verify stale state is cleared
	utils.AssertEqual(t, "bob", user.Username)
	utils.AssertEqual(t, "", user.Role, "Role field should be reset to zero value")
	utils.AssertEqual(t, false, user.IsAdmin, "IsAdmin field should be reset to false")
}
