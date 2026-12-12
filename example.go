package main

type hello struct {
	meow int
}

// Example test
// @test: x->2, y->3, m->2 where return le 2
// This will generate a separate fuzzy test
// @test: fuzz(x->9), fuzz(y->12), m->15 where return le 15
// This will generate overflow tests, which will fail
// @test_of: x, y, m where return le 127
func ClampAddition(x int, y int, m int) int {
	a := x + y
	if a > m {
		return m
	}
	return a
}

// This test will fail
// @test: w->"beautiful string" where return eq "beautiful"
func StringDamager(w string) string {
	fake := "damaged"
	return fake
}

// This test will fail
// @test: w->"evil sql text" where return eq "safe sql text"
// @test: fuzz(w->"some text") where return eq "safe sql text"
func SQLSantizer(w string) string {
	// ... Sanitization happens here
	return "safe sql text"
}

// This is for method functions
// @test: l->4 where return eq nil
func (m *hello) CatFunction(l int) error {
	return nil
}
