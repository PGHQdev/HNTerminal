.PHONY: test test-embed embed-model tag-prototypes vet web-build extension-verify build verify compose-config compose-build smoke

test:
	cd backend && go test ./...

embed-model:
	cd backend && ./scripts/fetch-embed-model.sh

test-embed: embed-model
	cd backend && go test -tags embedmodel ./...

tag-prototypes: embed-model
	cd backend && go run ./scripts/gen_tag_prototypes

vet:
	cd backend && go vet ./...

web-build:
	cd web && bun install --frozen-lockfile && bun run build

extension-verify:
	cd extension && bun install --frozen-lockfile && bun test && bun run build

build:
	mkdir -p build
	cd backend && CGO_ENABLED=0 go build -o ../build/hnterminal .

compose-config:
	docker compose -f docker-compose.yml config --quiet

compose-build:
	docker compose -f docker-compose.yml build

verify: test vet web-build extension-verify build compose-config
	cd backend && go mod verify

smoke:
	./scripts/smoke.sh
