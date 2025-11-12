Packaged StudCase backend

To build/run:
cd studcase_backend_pkg
go mod tidy
go run ./cmd/studcase

Or build binary:
go build -o studcase ./cmd/studcase
./studcase

Env: APP_JWT_SECRET, DB_PATH, WEBHOOK_SECRET, PORT
Superadmin: admin@local / adminpass
