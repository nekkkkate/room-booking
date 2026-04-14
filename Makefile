.PHONY: up down build test test-unit test-e2e coverage seed lint load-test-go load-test-smoke load-test load-test-stress load-test-soak

up:
	docker compose up --build

down:
	docker compose down

test:
	go test -v ./... -count=1 -timeout 180s

test-unit:
	go test -v ./tests/unit/... -count=1

test-e2e:
	go test -v ./tests/e2e/... -count=1 -timeout 180s

seed:
	@echo "Seeding database..."
	@ADMIN_TOKEN=$$(curl -s -X POST http://localhost:8080/dummyLogin \
		-H 'Content-Type: application/json' \
		-d '{"role":"admin"}' | grep -o '"token":"[^"]*"' | cut -d'"' -f4); \
	ROOM_ID=$$(curl -s -X POST http://localhost:8080/rooms/create \
		-H "Authorization: Bearer $$ADMIN_TOKEN" \
		-H 'Content-Type: application/json' \
		-d '{"name":"Main Room","description":"Main conference room","capacity":10}' \
		| grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4); \
	echo "Created room: $$ROOM_ID"; \
	curl -s -X POST http://localhost:8080/rooms/$$ROOM_ID/schedule/create \
		-H "Authorization: Bearer $$ADMIN_TOKEN" \
		-H 'Content-Type: application/json' \
		-d '{"daysOfWeek":[1,2,3,4,5],"startTime":"09:00","endTime":"18:00"}'; \
	echo ""; \
	echo "Seed complete."

load-test-go:
	go test -v -run TestLoad ./tests/load/... -timeout 300s

swagger:
	swag init -g cmd/server/main.go -o docs --parseDependency --parseInternal

lint:
	golangci-lint run ./...
