entry := "./cmd/stave-tui"

# Build a development binary in bin/
build:
    go build -o bin/ {{entry}}

# Build a stripped binary for a Go target in dist/
release $GOOS=`go env GOOS` $GOARCH=`go env GOARCH`:
    go build -trimpath -ldflags="-s -w" -o "dist/stave-tui-${GOOS}-${GOARCH}{{if GOOS == 'windows' { '.exe' } else { '' }}}" {{entry}}

# Build without cgo (static on Linux; other platforms may require system libraries)
static $GOOS=`go env GOOS` $GOARCH=`go env GOARCH`:
    CGO_ENABLED=0 go build -buildmode=exe -trimpath -ldflags="-s -w" -o "dist/stave-tui-${GOOS}-${GOARCH}-static{{if GOOS == 'windows' { '.exe' } else { '' }}}" {{entry}}

# Run static checks and tests
check:
    go vet ./...
    go test ./...
