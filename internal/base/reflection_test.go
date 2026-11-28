package base

import (
	"reflect"
	"testing"
)

type Profile struct {
    Name   string `json:"name"`
    Age    int    `json:"age,omitempty"`
    Secret string `json:"-"`
}

func TestNonZeroFields_Profile(t *testing.T) {
    t.Parallel()
    got, err := NonZeroFields(Profile{Name: "Alice", Age: 0, Secret: "token"})
    if err != nil {
        t.Fatalf("неожидали ошибку: %v", err)
    }

    want := map[string]any{"name": "Alice"}
    if !reflect.DeepEqual(got, want) {
        t.Fatalf("ожидали %v, получили %v", want, got)
    }
}

func TestNonZeroFields_Pointer(t *testing.T) {
    t.Parallel()
    got, err := NonZeroFields(&Profile{Name: "Alice", Secret: "token"})
    if err != nil {
        t.Fatalf("неожидали ошибку: %v", err)
    }

    want := map[string]any{"name": "Alice"}
    if !reflect.DeepEqual(got, want) {
        t.Fatalf("ожидали %v, получили %v", want, got)
    }
}

func TestNonZeroFields_AllZero(t *testing.T) {
    t.Parallel()
    got, err := NonZeroFields(Profile{})
    if err != nil {
        t.Fatalf("неожидали ошибку: %v", err)
    }
    if got == nil {
        t.Fatal("map не должна быть nil")
    }
    if len(got) != 0 {
        t.Fatalf("ожидали пустую map, получили %v", got)
    }
}

func TestNonZeroFields_Nil(t *testing.T) {
    t.Parallel()
    if _, err := NonZeroFields(nil); err == nil {
        t.Fatal("ожидали ошибку для nil")
    }
}

func TestNonZeroFields_NilPointer(t *testing.T) {
    t.Parallel()
    var p *Profile
    if _, err := NonZeroFields(p); err == nil {
        t.Fatal("ожидали ошибку для nil-указателя")
    }
}

func TestNonZeroFields_DoublePointer(t *testing.T) {
    t.Parallel()
    p := &Profile{Name: "Alice"}
    if _, err := NonZeroFields(&p); err == nil {
        t.Fatal("ожидали ошибку для двойного указателя")
    }
}

func TestNonZeroFields_WrongType(t *testing.T) {
    t.Parallel()
    cases := []any{42, "hello", []int{1, 2}, map[string]int{"a": 1}}
    for _, in := range cases {
        if _, err := NonZeroFields(in); err == nil {
            t.Errorf("ожидали ошибку для %T", in)
        }
    }
}

func TestNonZeroFields_NonExportedSkipped(t *testing.T) {
    t.Parallel()
    type S struct {
        Public  string
        private string
    }
    got, err := NonZeroFields(S{Public: "ok", private: "hidden"})
    if err != nil {
        t.Fatalf("неожидали ошибку: %v", err)
    }
    want := map[string]any{"Public": "ok"}
    if !reflect.DeepEqual(got, want) {
        t.Fatalf("ожидали %v, получили %v", want, got)
    }
}

func TestNonZeroFields_EmptyTagName(t *testing.T) {
    t.Parallel()
    type S struct {
        Field string `json:",omitempty"`
    }
    got, err := NonZeroFields(S{Field: "value"})
    if err != nil {
        t.Fatalf("неожидали ошибку: %v", err)
    }
    want := map[string]any{"Field": "value"}
    if !reflect.DeepEqual(got, want) {
        t.Fatalf("ожидали %v, получили %v", want, got)
    }
}

func TestNonZeroFields_EmptyNonNilSlice(t *testing.T) {
    t.Parallel()
    type S struct {
        Items []int `json:"items,omitempty"`
    }
    got, err := NonZeroFields(S{Items: []int{}})
    if err != nil {
        t.Fatalf("неожидали ошибку: %v", err)
    }
    if _, ok := got["items"]; !ok {
        t.Fatalf("ожидали ключ %q в результате, получили %v", "items", got)
    }
}

func TestNonZeroFields_NilSlice(t *testing.T) {
    t.Parallel()
    type S struct {
        Items []int `json:"items"`
    }
    got, err := NonZeroFields(S{})
    if err != nil {
        t.Fatalf("неожидали ошибку: %v", err)
    }
    if _, ok := got["items"]; ok {
        t.Fatalf("не ожидали ключ %q в результате", "items")
    }
}

