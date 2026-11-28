package user_handlers

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/pnaskardev/pubjudge/gateway/pkg/entities"
	"github.com/pnaskardev/pubjudge/gateway/pkg/user"
)

// recordingService counts inserts; its other methods are unimplemented and panic if called.
type recordingService struct {
	user.Service
	inserted int
}

func (s *recordingService) InsertUser(u *entities.User) (*entities.User, error) {
	s.inserted++
	return u, nil
}

func register(t *testing.T, svc user.Service, password string) int {
	t.Helper()
	app := fiber.New()
	app.Post("/register", AddUser(svc))
	body := `{"firstname":"a","username":"u","password":"` + password + `"}`
	req := httptest.NewRequest("POST", "/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("register request: %v", err)
	}
	return resp.StatusCode
}

func TestRegisterRejectsUnhashablePasswordWithoutInserting(t *testing.T) {
	svc := &recordingService{}
	status := register(t, svc, strings.Repeat("x", 73))
	if status != fiber.StatusBadRequest {
		t.Fatalf("got %d, want 400", status)
	}
	if svc.inserted != 0 {
		t.Fatalf("inserted %d users, want 0", svc.inserted)
	}
}

func TestRegisterInsertsHashedUser(t *testing.T) {
	svc := &recordingService{}
	status := register(t, svc, "pw")
	if status != fiber.StatusOK {
		t.Fatalf("got %d, want 200", status)
	}
	if svc.inserted != 1 {
		t.Fatalf("inserted %d users, want 1", svc.inserted)
	}
}
