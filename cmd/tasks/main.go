package main

import (
	"fmt"

	"github.com/viktorbeznosov/job4j_go_lang_base/internal/base"
)



func main() {
    err := base.ValidateName("")
    if (err != nil) {
        fmt.Printf("Error %v", err)
    }
}


