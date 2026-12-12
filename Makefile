crasho: crash.go
	go build crash.go 

test: example.go 
	./crash example.go
	go test $^ example_test.go
