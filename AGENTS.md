# acli

Test Cobra command registration without executing commands, reading real configuration or contacting the API.

Use the Go versions in go.mod and current stable with GOTOOLCHAIN=local.
Run go test -mod=readonly -count=1 ./... and go build -mod=readonly ./... with -o pointing to a temporary directory.
Review dependency updates manually. Do not publish binaries or deploy from compatibility checks.
