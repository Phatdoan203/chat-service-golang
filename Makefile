run:
	go run cmd/main.go

build:
	go build -o bin/app cmd/main.go

tidy:
	go mod tidy