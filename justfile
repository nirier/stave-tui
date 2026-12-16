entry := "./cmd/stave-tui"

# Build a development binary in bin/
build:
    go build -o bin/ {{entry}}

# Build a stripped binary for a Go target in dist/
release $GOOS=`go env GOOS` $GOARCH=`go env GOARCH`:
    go build -trimpath -ldflags="-s -w -X main.version=${STAVE_VERSION:-dev}" -o "dist/stave-tui-${GOOS}-${GOARCH}{{if GOOS == 'windows' { '.exe' } else { '' }}}" {{entry}}

# Build without cgo (static on Linux; other platforms may require system libraries)
static $GOOS=`go env GOOS` $GOARCH=`go env GOARCH`:
    CGO_ENABLED=0 go build -buildmode=exe -trimpath -ldflags="-s -w -X main.version=${STAVE_VERSION:-dev}" -o "dist/stave-tui-${GOOS}-${GOARCH}-static{{if GOOS == 'windows' { '.exe' } else { '' }}}" {{entry}}

# Run static checks and tests
check:
    go vet ./...
    go test ./...

# Toggle GitHub visibility for origin / 切换 origin 仓库的公开与私有状态
toggle-visibility:
    #!/bin/sh
    set -eu
    repo=$(git remote get-url origin)
    current=$(gh repo view "$repo" --json visibility --jq .visibility)
    case "$current" in
        PUBLIC) target=private ;;
        PRIVATE) target=public ;;
        *) echo "Unsupported visibility / 不支持的可见性 $current" >&2; exit 1 ;;
    esac
    printf '%s %s -> %s. Continue? / 确认切换？ [y/N] ' "$repo" "$current" "$target"
    read -r answer
    case "$answer" in
        y|Y|yes|YES) gh repo edit "$repo" --visibility "$target" --accept-visibility-change-consequences ;;
    esac
