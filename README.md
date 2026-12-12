# Crash
Crash is a test generator through annotations. 

# Compile
Simply run `make`, this assumes you're using the standard go compiler.

## Running
Suppose a file hello.go with the following contents exists:
```go
// @test: o->2, m->4, p->2, hi->"testa" where return eq 2
// @test: o->3, m->6, p->8, hi->"testb" where return eq 8
func EvilClampAddition(o int, m int, p int, hi string) int {
...
}
```
Run Crash on this file like this:
```
crash hello.go
```

this will generate a file called hello_test.go,
which you can test this way:
```
go test hello.go hello_test.go
```

This does assume the file being passed is part of main package in go.

## Example
You can run the example file by doing `make test`. 
It is highly recommended you inspect the `example.go` file before running the example.
