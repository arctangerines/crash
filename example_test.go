package main

import (
	"testing"
)

func TestClampAddition(t *testing.T) {
	cases := []struct {
		name string
		m    int
		x    int
		y    int
		want int
	}{

		{
			name: "Case0",

			m:    2,
			x:    2,
			y:    3,
			want: 2,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if v := ClampAddition(c.x, c.y, c.m); v > c.want {

				t.Errorf("[%v] -> %v | Expected %v", c.name, v, c.want)
			}
		})
	}
}

func FuzzClampAddition0(f *testing.F) {
	name := "FuzzyClampAddition0"

	var m int = 15
	var want int = 15

	f.Add(int(12), int(9))

	f.Fuzz(func(t *testing.T, y int, x int) {
		v := ClampAddition(x, y, m)
		if v > want {
			t.Errorf("[%v] -> %v | Expected %v", name, v, want)
		}
	})
}

func TestClampAdditionOverflow(t *testing.T) {
	cases := []struct {
		name string
		m    int
		x    int
		y    int
		want int
	}{

		{
			name: "CaseLo0",

			m:    -9223372036854775808,
			x:    -9223372036854775808,
			y:    -9223372036854775808,
			want: 127,
		},

		{
			name: "CaseHi0",

			m:    9223372036854775807,
			x:    9223372036854775807,
			y:    9223372036854775807,
			want: 127,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if v := ClampAddition(c.x, c.y, c.m); v > c.want {
				t.Errorf("[%v] -> %v | Expected %v", c.name, v, c.want)
			}
		})
	}
}

func TestStringDamager(t *testing.T) {
	cases := []struct {
		name string
		w    string
		want string
	}{

		{
			name: "Case0",

			w:    "beautiful string",
			want: "beautiful",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if v := StringDamager(c.w); v != c.want {

				t.Errorf("[%v] -> %v | Expected %v", c.name, v, c.want)
			}
		})
	}
}

func TestSQLSantizer(t *testing.T) {
	cases := []struct {
		name string
		w    string
		want string
	}{

		{
			name: "Case0",

			w:    "evil sql text",
			want: "safe sql text",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if v := SQLSantizer(c.w); v != c.want {

				t.Errorf("[%v] -> %v | Expected %v", c.name, v, c.want)
			}
		})
	}
}

func FuzzSQLSantizer0(f *testing.F) {
	name := "FuzzySQLSantizer0"

	var want string = "safe sql text"

	f.Add(string("some text"))

	f.Fuzz(func(t *testing.T, w string) {
		v := SQLSantizer(w)
		if v != want {
			t.Errorf("[%v] -> %v | Expected %v", name, v, want)
		}
	})
}

func TestCatFunction(t *testing.T) {
	var mVar *hello

	cases := []struct {
		name string
		l    int
		want error
	}{

		{
			name: "Case0",

			l:    4,
			want: nil,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if v := mVar.CatFunction(c.l); v != c.want {

				t.Errorf("[%v] -> %v | Expected %v", c.name, v, c.want)
			}
		})
	}
}
