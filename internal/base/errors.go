package base

import "fmt"

type ValidationError struct {
    Field  string
    Reason string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation failed: field %s: %s", e.Field, e.Reason)
}

func ValidateName(name string) error {
    if name != "" {
        return nil
    }

    return &ValidationError{Field: "name"}
}

var _ error = (*ValidationError)(nil)

func ValidateEmail(email string) error {
    if email == "" {
        original := &ValidationError{Field: "email", Reason: "empty"}
        return fmt.Errorf("validate email: %w", original)
    }
    return nil
}