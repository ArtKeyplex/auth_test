package login

import (
	"auth_test/internal/service"
	"auth_test/mocks"
	"encoding/base64"
	"github.com/stretchr/testify/mock"
	"net/http"
	"net/http/httptest"
	"testing"
)

type MockUserService struct {
	ValidateCredentialsFunc func(login, password string) (bool, error)
	GenerateTokenFunc       func(login string) (string, error)
	RefreshTokenFunc        func(login string) (string, error)
}

func TestLogin(t *testing.T) {
	mockUS := new(mocks.UserService)
	mockUS.On("ValidateCredentials", "InvalidLogin", "ValidPass").Return(false, service.ErrUserNotFound)
	mockUS.On("ValidateCredentials", "ValidLogin", "InvalidPass").Return(false, service.ErrInvalidCredentials)
	mockUS.On("ValidateCredentials", mock.Anything, mock.Anything).Return(true, nil)

	mockUS.On("GenerateToken", "Настя").Return("", service.ErrInternal)
	mockUS.On("GenerateToken", mock.Anything).Return("generatedToken", nil)

	handler := &LoginHandler{
		UserService: mockUS,
	}

	tests := []struct {
		name           string
		authHeader     string
		expectedStatus int
	}{
		{
			name:           "Валидные данные",
			authHeader:     "Basic " + base64.StdEncoding.EncodeToString([]byte("ValidLogin:ValidPass")),
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Невалидный логин",
			authHeader:     "Basic " + base64.StdEncoding.EncodeToString([]byte("InvalidLogin:ValidPass")),
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Невалидный пароль",
			authHeader:     "Basic " + base64.StdEncoding.EncodeToString([]byte("ValidLogin:InvalidPass")),
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Внутрення ошибка GT",
			authHeader:     "Basic " + base64.StdEncoding.EncodeToString([]byte("Настя:1234")),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/", nil)
			req.Header.Add("Authorization", tt.authHeader)
			resp := httptest.NewRecorder()
			handler.ServeHTTP(resp, req)
			if resp.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, resp.Code)
			}
		})
	}
}
