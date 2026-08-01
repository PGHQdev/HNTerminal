.PHONY: test vet web-build build verify compose-config compose-build smoke

test:
	cd backend && go test ./...

vet:
	cd backend && go vet ./...

web-build:
	cd web && bun install --frozen-lockfile && bun run build

build:
	mkdir -p build
	cd backend && CGO_ENABLED=0 go build -o ../build/hnterminal .

compose-config:
	docker compose -f docker-compose.yml config --quiet

compose-build:
	docker compose -f docker-compose.yml build

verify: test vet web-build build compose-config
	cd backend && go mod verify

smoke:
	./scripts/smoke.sh
