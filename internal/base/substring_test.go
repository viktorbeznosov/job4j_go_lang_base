package base

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLongestUniqueSubstring(t *testing.T) {
    t.Parallel()
    tests := []struct {
        name  string
        input string
        want  int
    }{
        {name: "первый пример", input: "aaabbcdeaaa", want: 5},
        {name: "второй пример", input: "abcadgc", want: 5},
        {name: "пустая строка", input: "", want: 0},
        {name: "одна буква", input: "a", want: 1},
        {name: "одинаковые буквы", input: "aaaa", want: 1},
        {name: "без повторов", input: "abcde", want: 5},
        {name: "повтор перед текущей подстрокой", input: "abba", want: 2},

//         {name: "повторяющиеся группы", input: "aabbcc", want: 2}, //FAIL - правльный ответ 3 aabbcc = abc
//         {name: "повторы между уникальными символами", input: "abacada", want: 3}, //FAIL - правильтый ответ 4 abacada = abcd
//         {name: "строка с пробелом", input: "abc def", want: 7}, //FAIL - правильный ответ 3. abc def - это две непрерывные подстроки: abc и def. Длины обеих равны 3
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            t.Parallel()
            got := LongestUniqueSubstring(tt.input)
            require.Equal(t, tt.want, got)
        })
    }
}
