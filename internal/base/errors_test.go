package base

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestValidationError_IsOriginal(t *testing.T) {
    t.Parallel()
    original := &ValidationError{Field: "email", Reason: "empty"}
    wrapped := fmt.Errorf("validate email: %w", original)

    if !errors.Is(wrapped, original) {
        t.Fatal("errors.Is должен найти original в цепочке")
    }
}

func TestValidateEmail_Empty(t *testing.T) {
    t.Parallel()
    err := ValidateEmail("")
    if err == nil {
        t.Fatal("ожидали ошибку для пустого email")
    }

    var ve *ValidationError
    if !errors.As(err, &ve) {
        t.Fatalf("ожидали *ValidationError, получили %T", err)
    }
    if ve.Field != "email" || ve.Reason != "empty" {
        t.Errorf("поля: ожидали email/empty, получили %q/%q", ve.Field, ve.Reason)
    }

    if !strings.Contains(err.Error(), "validate email") {
        t.Errorf("текст должен содержать контекст, получили %q", err.Error())
    }
}

func TestValidateEmail_Valid(t *testing.T) {
    t.Parallel()
    if err := ValidateEmail("a@b.c"); err != nil {
        t.Fatalf("ожидали nil, получили %v", err)
    }
}

func TestValidateName_Success(t *testing.T) {
    t.Parallel()
	err := ValidateName("Alice")
	if err != nil {
		t.Fatalf("ожидали nil, получили %v", err)
	}
}

func TestValidateName_Error(t *testing.T) {
    t.Parallel()
	err := ValidateName("")
	if err == nil {
		t.Fatal("ожидали ошибку для пустого имени")
	}

	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("ожидали *ValidationError, получили %T", err)
	}
	if ve.Field != "name" {
		t.Errorf("Field: ожидали %q, получили %q", "name", ve.Field)
	}
}