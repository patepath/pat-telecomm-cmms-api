package main

import (
	"cmms-api/token"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAddRequiresAdminToken(t *testing.T) {
	t.Setenv("JWT_SECRET", strings.Repeat("x", 32))
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.POST("/user/add/:token", (&LoginHandler{}).Add)

	technicianToken, err := token.GenerateToken("technician", "", 2)
	if err != nil {
		t.Fatal(err)
	}

	for _, testCase := range []struct {
		name       string
		token      string
		statusCode int
	}{
		{name: "invalid token", token: "invalid", statusCode: http.StatusUnauthorized},
		{name: "non-admin token", token: technicianToken, statusCode: http.StatusForbidden},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/user/add/"+testCase.token, strings.NewReader(`{}`))
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			if response.Code != testCase.statusCode {
				t.Fatalf("status = %d, want %d", response.Code, testCase.statusCode)
			}
		})
	}
}

func TestUserJSONOmitsPasswordButAcceptsItOnInput(t *testing.T) {
	user := User{Id: 1, Name: "tech", Password: "password-hash"}
	data, err := json.Marshal(user)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "password-hash") || strings.Contains(string(data), `"password"`) {
		t.Fatalf("serialized user contains password data: %s", data)
	}

	var decoded User
	if err := json.Unmarshal([]byte(`{"name":"tech","password":"password-hash"}`), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Password != "password-hash" {
		t.Fatalf("decoded password = %q, want password input to remain supported", decoded.Password)
	}
}
