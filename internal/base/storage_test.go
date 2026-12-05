package base

import (
	"slices"
	"testing"
)

type cacheStub struct {
	value any
	found bool
}

func (c *cacheStub) Put(int64, any) {}

func (c *cacheStub) Get(int64) (any, bool) {
	return c.value, c.found
}

func TestStorage_Get_ReturnsWarehouseSetEarlier(t *testing.T) {
	t.Parallel()
	storage := &Storage{Cache: NewMemoryCache()}
	storage.Set(&Warehouse{ID: 100})

	got := storage.Get(100)
	if got == nil {
		t.Fatal("ожидали склад с ID 100, получили nil")
	}
	if got.ID != 100 {
		t.Fatalf("ID: ожидали 100, получили %d", got.ID)
	}
}

func TestStorage_Get_ReturnsSamePointer(t *testing.T) {
	t.Parallel()
	storage := &Storage{Cache: NewMemoryCache()}
	warehouse := &Warehouse{ID: 100}
	storage.Set(warehouse)

	if got := storage.Get(100); got != warehouse {
		t.Fatalf("ожидали тот же указатель на склад, получили %v", got)
	}
}

func TestStorage_Get_MissingID_ReturnsNil(t *testing.T) {
	t.Parallel()
	storage := &Storage{Cache: NewMemoryCache()}
	storage.Set(&Warehouse{ID: 100})

	if got := storage.Get(999); got != nil {
		t.Fatalf("ожидали nil для отсутствующего ID, получили %v", got)
	}
}

func TestStorage_Set_MultipleWarehouses(t *testing.T) {
	t.Parallel()
	storage := &Storage{Cache: NewMemoryCache()}
	ids := []int64{1, 2, 3}
	for _, id := range ids {
		storage.Set(&Warehouse{ID: id})
	}

	for _, id := range ids {
		got := storage.Get(id)
		if got == nil {
			t.Errorf("ожидали склад с ID %d, получили nil", id)
			continue
		}
		if got.ID != id {
			t.Errorf("ID: ожидали %d, получили %d", id, got.ID)
		}
	}
}

func TestStorage_Set_SameIDTwice_ReturnsLast(t *testing.T) {
	t.Parallel()
	storage := &Storage{Cache: NewMemoryCache()}
	storage.Set(&Warehouse{ID: 7})
	last := &Warehouse{ID: 7}
	storage.Set(last)

	if got := storage.Get(7); got != last {
		t.Fatalf("ожидали последний сохранённый склад, получили %v", got)
	}
}

func TestStorage_Set_UsesWarehouseIDAsKey(t *testing.T) {
	t.Parallel()
	cache := NewMemoryCache()
	storage := &Storage{Cache: cache}
	warehouse := &Warehouse{ID: 42}

	storage.Set(warehouse)

	if cache.data[42] != warehouse {
		t.Fatalf("ожидали в кэше склад под ключом 42, получили %v", cache.data)
	}
	if len(cache.data) != 1 {
		t.Fatalf("ожидали в кэше 1 запись, получили %d", len(cache.data))
	}
}

func TestStorage_Get_UnexpectedValueInCache_ReturnsNil(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value any
		found bool
	}{
		{name: "ключ отсутствует", found: false},
		{name: "значение есть, но ключ не найден", value: &Warehouse{ID: 1}, found: false},
		{name: "nil при существующем ключе", value: nil, found: true},
		{name: "строка", value: "not a warehouse", found: true},
		{name: "число", value: 42, found: true},
		{name: "значение Warehouse вместо указателя", value: Warehouse{ID: 1}, found: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			storage := &Storage{Cache: &cacheStub{value: tt.value, found: tt.found}}

			if got := storage.Get(1); got != nil {
				t.Fatalf("ожидали nil, получили %v", got)
			}
		})
	}
}

func TestStorage_Get_NilPointerInCache_ReturnsNil(t *testing.T) {
	t.Parallel()
	var nilWarehouse *Warehouse
	storage := &Storage{Cache: &cacheStub{value: nilWarehouse, found: true}}

	if got := storage.Get(1); got != nil {
		t.Fatalf("ожидали nil, получили %v", got)
	}
}

func TestMemoryCache_PutThenGet_ReturnsValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value any
	}{
		{name: "число", value: 42},
		{name: "строка", value: "text"},
		{name: "структура", value: Warehouse{ID: 5}},
		{name: "указатель", value: &Warehouse{ID: 5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cache := NewMemoryCache()
			cache.Put(1, tt.value)

			got, ok := cache.Get(1)
			if !ok {
				t.Fatal("ожидали, что ключ существует")
			}
			if got != tt.value {
				t.Fatalf("ожидали %v, получили %v", tt.value, got)
			}
		})
	}
}

func TestMemoryCache_Get_MissingKey_ReturnsNilFalse(t *testing.T) {
	t.Parallel()
	cache := NewMemoryCache()

	got, ok := cache.Get(999)
	if ok {
		t.Fatalf("ожидали false для отсутствующего ключа, получили true и %v", got)
	}
	if got != nil {
		t.Fatalf("ожидали nil, получили %v", got)
	}
}

func TestMemoryCache_Put_SameKeyTwice_ReturnsLast(t *testing.T) {
	t.Parallel()
	cache := NewMemoryCache()
	cache.Put(1, "first")
	cache.Put(1, "second")

	got, ok := cache.Get(1)
	if !ok || got != "second" {
		t.Fatalf("ожидали second и true, получили %v и %v", got, ok)
	}
}

func TestMemoryCache_Put_NilValue_KeyExists(t *testing.T) {
	t.Parallel()
	cache := NewMemoryCache()
	cache.Put(1, "value")
	cache.Put(1, nil)

	got, ok := cache.Get(1)
	if !ok {
		t.Fatal("ожидали, что ключ существует после записи nil")
	}
	if got != nil {
		t.Fatalf("ожидали nil, получили %v", got)
	}
}

func TestLogCache_PutThenGet_ReturnsValue(t *testing.T) {
	t.Parallel()
	cache := NewLogCache()
	warehouse := &Warehouse{ID: 5}
	cache.Put(1, warehouse)

	got, ok := cache.Get(1)
	if !ok {
		t.Fatal("ожидали, что ключ существует")
	}
	if got != warehouse {
		t.Fatalf("ожидали %v, получили %v", warehouse, got)
	}
}

func TestLogCache_Get_MissingKey_ReturnsNilFalse(t *testing.T) {
	t.Parallel()
	cache := NewLogCache()

	got, ok := cache.Get(999)
	if ok {
		t.Fatalf("ожидали false для отсутствующего ключа, получили true и %v", got)
	}
	if got != nil {
		t.Fatalf("ожидали nil, получили %v", got)
	}
}

func TestLogCache_Put_WritesKeyToLog(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		puts []int64
		gets []int64
		want []string
	}{
		{name: "без вызовов", want: []string{}},
		{name: "один Put", puts: []int64{7}, want: []string{"put 7"}},
		{name: "несколько Put по порядку", puts: []int64{1, 2, 3}, want: []string{"put 1", "put 2", "put 3"}},
		{name: "Get не пишет в лог", puts: []int64{7}, gets: []int64{7, 9}, want: []string{"put 7"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cache := NewLogCache()
			for _, id := range tt.puts {
				cache.Put(id, "value")
			}
			for _, id := range tt.gets {
				_, _ = cache.Get(id)
			}

			if !slices.Equal(cache.log, tt.want) {
				t.Fatalf("ожидали %v, получили %v", tt.want, cache.log)
			}
		})
	}
}

func TestDescribe(t *testing.T) {
	t.Parallel()

	var nilMemory *MemoryCache
	var nilLog *LogCache

	tests := []struct {
		name string
		in   any
		want string
	}{
		{name: "MemoryCache", in: &MemoryCache{}, want: "MemoryCache"},
		{name: "LogCache", in: NewLogCache(), want: "LogCache"},
		{name: "nil-указатель *MemoryCache", in: nilMemory, want: "MemoryCache"},
		{name: "nil-указатель *LogCache", in: nilLog, want: "LogCache"},
		{name: "nil", in: nil, want: "unknown"},
		{name: "число", in: 42, want: "unknown"},
		{name: "значение MemoryCache без указателя", in: MemoryCache{}, want: "unknown"},
		{name: "другой тип", in: &Warehouse{ID: 1}, want: "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Describe(tt.in); got != tt.want {
				t.Fatalf("ожидали %q, получили %q", tt.want, got)
			}
		})
	}
}
