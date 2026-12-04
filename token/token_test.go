package token

import (
	"strings"
	"testing"
)

func TestGenerateTokenRequiresStrongSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "too-short")

	if _, err := GenerateToken("user", "", 1); err == nil {
		t.Fatal("GenerateToken() succeeded with a short secret")
	}
}

func TestGenerateAndVerifyToken(t *testing.T) {
	t.Setenv("JWT_SECRET", strings.Repeat("x", 32))

	generated, err := GenerateToken("user", "technician", 2)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	claims, err := VerifyToken(generated)
	if err != nil {
		t.Fatalf("VerifyToken() error = %v", err)
	}
	if claims.Username != "user" || claims.Role != 2 {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}
