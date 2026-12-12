1. Основы Go + первый проект
   Погружение в синтаксис и инструменты (fmt, linter, тесты).
   Работа с PostgreSQL через PGX.
   Реализация HTTP-сервера на Fiber.
   gRPC и Proto.
   Архитектура: SOLID, KISS, DRY, GRASP.
   Первый проект: сервис для совместных поездок ShareTrip.
2. Прямое преобразование большого int64 в int16 не проверяет диапазон
   Потому что в Go приведение типов (T(x)) — это не проверяемая операция, а низкоуровневое переинтерпретирование битов. Спецификация языка прямо говорит: при преобразовании между целочисленными типами значение усекается до разрядности целевого типа, и никакой ошибки не возникает.
3. Почему value receiver не подходит для Deposit/Withdraw: при вызове value receiver Go делает неявную копию acc в переменную a. Изменение a.Balance затрагивает только эту копию, оригинал остаётся прежним. Метод «отработал без ошибки», но баланс не изменился — тихая логическая ошибка.
4. Почему указатель не делает тип потокобезопасным
   Указатель решает совсем другую задачу — «изменения видны вызывающему». Он не решает задачу «несколько горутин одновременно меняют одно и то же».


go test -run '^$' -bench=. -benchmem -count=5 ./internal/base/
goos: linux
goarch: amd64
pkg: github.com/viktorbeznosov/job4j_go_lang_base/internal/base
cpu: Intel(R) Core(TM) i5-3330 CPU @ 3.00GHz
BenchmarkLocal-4                   	1000000000	         0.4076 ns/op	       0 B/op	       0 allocs/op
BenchmarkLocal-4                   	1000000000	         0.4181 ns/op	       0 B/op	       0 allocs/op
BenchmarkLocal-4                   	1000000000	         0.3922 ns/op	       0 B/op	       0 allocs/op
BenchmarkLocal-4                   	1000000000	         0.4033 ns/op	       0 B/op	       0 allocs/op
BenchmarkLocal-4                   	1000000000	         0.3939 ns/op	       0 B/op	       0 allocs/op
BenchmarkRetained-4                	48332055	        31.98 ns/op	       8 B/op	       1 allocs/op
BenchmarkRetained-4                	54651213	        27.33 ns/op	       8 B/op	       1 allocs/op
BenchmarkRetained-4                	56981536	        30.55 ns/op	       8 B/op	       1 allocs/op
BenchmarkRetained-4                	41849919	        35.14 ns/op	       8 B/op	       1 allocs/op
BenchmarkRetained-4                	35531739	        34.97 ns/op	       8 B/op	       1 allocs/op
BenchmarkBuild_NoReserve_100-4     	  953510	      1279 ns/op	    2040 B/op	       8 allocs/op
BenchmarkBuild_NoReserve_100-4     	  804854	      1246 ns/op	    2040 B/op	       8 allocs/op
BenchmarkBuild_NoReserve_100-4     	 1027287	      1129 ns/op	    2040 B/op	       8 allocs/op
BenchmarkBuild_NoReserve_100-4     	 1000000	      1242 ns/op	    2040 B/op	       8 allocs/op
BenchmarkBuild_NoReserve_100-4     	 1027712	      1319 ns/op	    2040 B/op	       8 allocs/op
BenchmarkBuild_Reserve_100-4       	 2815634	       396.1 ns/op	     896 B/op	       1 allocs/op
BenchmarkBuild_Reserve_100-4       	 4093462	       586.4 ns/op	     896 B/op	       1 allocs/op
BenchmarkBuild_Reserve_100-4       	 2008034	       640.5 ns/op	     896 B/op	       1 allocs/op
BenchmarkBuild_Reserve_100-4       	 3024216	       485.4 ns/op	     896 B/op	       1 allocs/op
BenchmarkBuild_Reserve_100-4       	 2939722	       443.7 ns/op	     896 B/op	       1 allocs/op
BenchmarkBuild_NoReserve_10000-4   	    9474	    131300 ns/op	  357625 B/op	      19 allocs/op
BenchmarkBuild_NoReserve_10000-4   	   10000	    151267 ns/op	  357625 B/op	      19 allocs/op
BenchmarkBuild_NoReserve_10000-4   	    8454	    153023 ns/op	  357625 B/op	      19 allocs/op
BenchmarkBuild_NoReserve_10000-4   	    9630	    137856 ns/op	  357625 B/op	      19 allocs/op
BenchmarkBuild_NoReserve_10000-4   	    7258	    152545 ns/op	  357625 B/op	      19 allocs/op
BenchmarkBuild_Reserve_10000-4     	   33021	     42068 ns/op	   81920 B/op	       1 allocs/op
BenchmarkBuild_Reserve_10000-4     	   41430	     28489 ns/op	   81920 B/op	       1 allocs/op
BenchmarkBuild_Reserve_10000-4     	   45688	     27891 ns/op	   81920 B/op	       1 allocs/op
BenchmarkBuild_Reserve_10000-4     	   41547	     31309 ns/op	   81920 B/op	       1 allocs/op
BenchmarkBuild_Reserve_10000-4     	   35367	     36172 ns/op	   81920 B/op	       1 allocs/op
PASS
ok  	github.com/viktorbeznosov/job4j_go_lang_base/internal/base	48.821s


go test -run '^$' -gcflags="-m" ./internal/base/ 2>&1 | grep 'memory_test.go'
internal/base/memory_test.go:19:6: can inline BenchmarkBuild_NoReserve_100
internal/base/memory_test.go:23:6: can inline BenchmarkBuild_Reserve_100
internal/base/memory_test.go:27:6: can inline BenchmarkBuild_NoReserve_10000
internal/base/memory_test.go:31:6: can inline BenchmarkBuild_Reserve_10000
internal/base/memory_test.go:10:16: inlining call to testing.(*B).ReportAllocs
internal/base/memory_test.go:13:22: inlining call to Build
internal/base/memory_test.go:38:16: inlining call to Build
internal/base/memory_test.go:9:21: b does not escape
internal/base/memory_test.go:13:22: make([]int, 0, n) escapes to heap
internal/base/memory_test.go:13:22: append escapes to heap
internal/base/memory_test.go:19:35: b does not escape
internal/base/memory_test.go:23:33: b does not escape
internal/base/memory_test.go:27:37: b does not escape
internal/base/memory_test.go:31:35: b does not escape
internal/base/memory_test.go:35:24: leaking param: t
internal/base/memory_test.go:36:25: []int{...} does not escape
internal/base/memory_test.go:37:33: []bool{...} does not escape
internal/base/memory_test.go:38:16: make([]int, 0, n) does not escape
internal/base/memory_test.go:38:16: append does not escape
internal/base/memory_test.go:39:16: make([]int, n) does not escape
internal/base/memory_test.go:45:13: ... argument does not escape
internal/base/memory_test.go:45:50: n escapes to heap
internal/base/memory_test.go:45:53: reserve escapes to heap
internal/base/memory_test.go:45:65: len(got) escapes to heap
internal/base/memory_test.go:45:75: len(want) escapes to heap
internal/base/memory_test.go:49:14: ... argument does not escape
internal/base/memory_test.go:49:55: n escapes to heap
internal/base/memory_test.go:49:58: reserve escapes to heap
internal/base/memory_test.go:49:67: i escapes to heap
internal/base/memory_test.go:49:73: got[i] escapes to heap
internal/base/memory_test.go:49:82: want[i] escapes to heap

====================================================================================

memory_test.go:13:22: make([]int, 0, n) escapes to heap — в бенчмарке: потому что результат сохраняется в глобальную buildResult, backing array должен пережить вызов → куча.

memory_test.go:38:16: make([]int, 0, n) does not escape — в тесте: результат в локальной got, backing array не нужен после возврата → стек.
