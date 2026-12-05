package base

import (
	"fmt"
)

type Warehouse struct { ID int64 }

type Cache interface {
    Put(id int64, value any)
    Get(id int64) (any, bool)
}

type Storage struct {
    Cache Cache
}

func (s *Storage) Set(warehouse *Warehouse) {
    s.Cache.Put(warehouse.ID, warehouse)
}

func (s *Storage) Get(id int64) *Warehouse {
    item, ok := s.Cache.Get(id)
    if !ok {
        return nil
    }

    warehouse, ok := item.(*Warehouse)
    if !ok {
        return nil
    }
    return warehouse
}

type MemoryCache struct {
    data map[int64]any
}

func NewMemoryCache() *MemoryCache {
    return &MemoryCache{data: make(map[int64]any)}
}

func (c *MemoryCache) Put(id int64, value any) {
    c.data[id] = value
}

func (c *MemoryCache) Get(id int64) (any, bool) {
    v, ok := c.data[id]
    return v, ok
}

var _ Cache = (*MemoryCache)(nil)

type LogCache struct {
    data map[int64]any
    log  []string
}

func NewLogCache() *LogCache {
    return &LogCache{data: make(map[int64]any), log: []string{}}
}

func (c *LogCache) Put(id int64, value any) {
    c.data[id] = value
    c.log = append(c.log, fmt.Sprintf("put %d", id))
}

func (c *LogCache) Get(id int64) (any, bool) {
    v, ok := c.data[id]
    return v, ok
}

var _ Cache = (*LogCache)(nil)

func Describe(v any) string {
    switch v.(type) {
    case *MemoryCache:
        return "MemoryCache"
    case *LogCache:
        return "LogCache"
    default:
        return "unknown"
    }
}