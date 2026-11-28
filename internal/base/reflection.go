package base

import (
	"fmt"
	"reflect"
	"strings"
)

func structValue(v any) (reflect.Value, error) {
    value := reflect.ValueOf(v)

   if !value.IsValid() {
       return reflect.Value{}, fmt.Errorf("expected struct, got nil")
   }

    if value.Kind() == reflect.Pointer {
        value = value.Elem()
        if value.Kind() != reflect.Struct {
            return reflect.Value{}, fmt.Errorf("expected struct pointer, got %s pointer", value.Kind())
        }

        if value.Kind() == reflect.Pointer {
            return reflect.Value{}, fmt.Errorf("expected struct, got double pointer")
        }
    }

    if value.Kind() != reflect.Struct {
        return reflect.Value{}, fmt.Errorf("expected struct, got %s", value.Kind())
    }

    return value, nil
}

func fieldName(field reflect.StructField) (string, bool) {
    tag := field.Tag.Get("json")
    if tag == "-" {
        return "", false
    }
    name, _, _ := strings.Cut(tag, ",")
    if name == "" {
        name = field.Name
    }
    return name, true
}


func NonZeroFields(v any) (map[string]any, error) {
    value, err := structValue(v)
    if err != nil {
        return nil, err
    }

    result := make(map[string]any)

    typ := value.Type()
    for i := 0; i < value.NumField(); i++ {
        field := typ.Field(i)
        item := value.Field(i) 
        if !field.IsExported() || !item.CanInterface() || item.IsZero() {
            continue
        }

        fieldName, ok := fieldName(field)

        if !ok {
            continue
        }

        result[fieldName] = item.Interface()
    }

    return result, nil
}


