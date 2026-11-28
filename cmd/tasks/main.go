package main

import (
	"fmt"

	"github.com/viktorbeznosov/job4j_go_lang_base/internal/base"
)

type User struct {
    Name string
    Age int
}

type Profile struct {
    Name   string `json:"name"`
    Age    int    `json:"age,omitempty"`
    Secret string `json:"-"`
}

func main() {
    fmt.Println(base.NonZeroFields(&Profile{Name: "Foo", Age:10, Secret: "secret"}))
}


