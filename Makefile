BIN := bin/glazeminal

.PHONY: ui build test dev clean

ui:
	cd ui && pnpm install --frozen-lockfile && pnpm build

build: ui
	CGO_ENABLED=0 go build -o $(BIN) ./cmd/glazeminal

test:
	go vet ./...
	go test -race ./...
	cd ui && pnpm test --run

dev: build
	./$(BIN) -debug

clean:
	rm -rf bin ui/dist/assets ui/dist/index.html
