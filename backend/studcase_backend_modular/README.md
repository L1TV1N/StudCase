Studcase backend (complete, fixed)

Run locally:
go mod tidy
go run ./cmd/studcase

Default admin: admin@local / admin123
Uploads served at /uploads/

Docker: create simple Dockerfile if required.

This build focuses on correctness and compileability. It provides the endpoints your frontend expects:
- /api/auth/register, /api/auth/login
- /api/profile (GET, PUT), /api/profile/avatar (POST, multipart)
- /api/requests (GET, POST), /api/requests/{id}/messages, /api/requests/{id}/files, /api/requests/{id}/pdf
- /api/templates
- /api/admin/*
- /webhook
- /api/stream SSE (broker in-memory)
