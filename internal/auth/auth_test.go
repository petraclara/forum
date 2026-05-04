package auth

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"forum/internal/handlers/models"

	"github.com/DATA-DOG/go-sqlmock"
)

type MockRenderer struct {
	LastData interface{}
}

func (m *MockRenderer) RenderTemplate(w http.ResponseWriter, tmpl string, data interface{}) {
	m.LastData = data
	w.WriteHeader(http.StatusOK)
}
func setupHandler(t *testing.T) (*AuthHandler, sqlmock.Sqlmock, *MockRenderer) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}

	mockRenderer := &MockRenderer{}

	return &AuthHandler{
		DB:       db,
		Renderer: mockRenderer,
	}, mock, mockRenderer
}

func makeRegisterRequest(fields map[string]string) *http.Request {
	form := url.Values{}
	for k, v := range fields {
		form.Set(k, v)
	}
	req := httptest.NewRequest("POST", "/register", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return req
}
func TestRegister_MissingFields(t *testing.T) {
	h, _, _ := setupHandler(t)

	req := makeRegisterRequest(map[string]string{})
	w := httptest.NewRecorder()

	h.Register(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}
func TestRegister_PasswordMismatch(t *testing.T) {
	h, _, mockRenderer := setupHandler(t)

	req := makeRegisterRequest(map[string]string{
		"username":        "john",
		"email":           "john@example.com",
		"password":        "secret123",
		"confirmPassword": "wrong",
	})

	w := httptest.NewRecorder()
	h.Register(w, req)

	data, ok := mockRenderer.LastData.(models.RegisterPageData)
	if !ok {
		t.Fatalf("expected RegisterPageData")
	}

	if data.Error != "passwords dont match" {
		t.Errorf("expected error message, got %s", data.Error)
	}
}
func TestRegister_DBError(t *testing.T) {
	h, mock, mockRenderer := setupHandler(t)

	mock.ExpectExec("INSERT INTO users").
		WithArgs("john", sqlmock.AnyArg(), "john@example.com").
		WillReturnError(fmt.Errorf("duplicate"))

	req := makeRegisterRequest(map[string]string{
		"username":        "john",
		"email":           "john@example.com",
		"password":        "secret123",
		"confirmPassword": "secret123",
	})

	w := httptest.NewRecorder()
	h.Register(w, req)

	data := mockRenderer.LastData.(models.RegisterPageData)

	if data.Error == "" {
		t.Errorf("expected error message")
	}
}
func TestRegister_Success(t *testing.T) {
	h, mock, _ := setupHandler(t)

	mock.ExpectExec("INSERT INTO users").
		WithArgs("john", sqlmock.AnyArg(), "john@example.com").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectExec("INSERT INTO sessions").
		WillReturnResult(sqlmock.NewResult(1, 1))

	req := makeRegisterRequest(map[string]string{
		"username":        "john",
		"email":           "john@example.com",
		"password":        "secret123",
		"confirmPassword": "secret123",
	})

	w := httptest.NewRecorder()
	h.Register(w, req)

	if w.Code != http.StatusSeeOther {
		t.Errorf("expected redirect, got %d", w.Code)
	}
}