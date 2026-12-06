build:
	go build -o bin/server ./cmd/server
	go build -o bin/synthgen ./cmd/synthgen

test:
	go test ./internal/... -v

docker:
	docker build -t go-iot-analytics:local .

deploy:
	kubectl apply -f deploy/

synth:
	./bin/synthgen --out synthetic_metrics.jsonl --count 10000
