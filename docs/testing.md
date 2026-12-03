---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` and `staticcheck ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Install Staticcheck with `go install honnef.co/go/tools/cmd/staticcheck@latest` if needed. Format code with `gofmt -w .`.

Tests require ImageMagick 7 on PATH. Text tests use the Go regular font so results do not depend on a system font. Optimizer integration tests use a custom optimizer inside the released Image Optimizer Go chain, so native optimizer binaries are not required to run the suite.
