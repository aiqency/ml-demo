.PHONY: train run test build image compose-up compose-down
train:
	python3 -m pip install -r model/training/requirements.txt
	python3 model/training/train.py
run:
	go run ./cmd/server
test:
	go test ./...
build:
	mkdir -p bin
	go build -o bin/server ./cmd/server
image:
	docker build -t fraud-api:local .
compose-up:
	docker compose up --build
compose-down:
	docker compose down
