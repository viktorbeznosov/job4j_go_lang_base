package base

type SetAny[T comparable] map[T]struct{}

func (s *SetAny[T]) Add(t T) bool {
    if *s == nil {
        (*s) = make(SetAny[T])
    }

    (*s)[t] = struct{}{}

    return true
}

func (s SetAny[T]) Contains(t T) bool {
    _, ok := s[t]

    return ok
}

func (s SetAny[T]) Delete(t T) bool {
    if s.Contains(t) {
        delete(s, t)
        return true
    }

    return false
}

func (s SetAny[T]) Len() int {
    return len(s)
}

func (s SetAny[T]) Keys() []T {
    keys := make([]T, 0, len(s))
    for k := range s {
        keys = append(keys, k)
    }
    return keys
}

func Unique[T comparable](t []T) []T {
    set := make(SetAny[T])
    for _, r := range t {
        set.Add(r)
    }

    return set.Keys()
}

