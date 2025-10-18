build:
	go build -o task-cli

run: build
	./task-cli help