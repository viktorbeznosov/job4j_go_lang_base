package main

import (
	"fmt"

	"github.com/viktorbeznosov/job4j_go_lang_base/internal/base"
)

func main() {
    storage := &base.Storage{Cache: base.NewMemoryCache()}
    warehouse := base.Warehouse{ID: 100}
    storage.Set(&warehouse)
    fmt.Println(storage.Get(100))
}


