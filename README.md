# linker-jdk-go

Go library that embeds a Temurin JRE via `go:embed` and extracts it at startup.

## Usage

```go
import "github.com/mackjosn/linker-jdk-go/pkg/jdk"

func main() {
    javaPath, err := jdk.Ensure("/path/to/extract")
    if err != nil {
        log.Fatal(err)
    }
    cmd := exec.Command(javaPath, "-jar", "myapp.jar")
    cmd.Run()
}
```

## Supported Platforms

| Platform | Status |
|----------|--------|
| darwin/arm64 | ✅ embedded |
| darwin/amd64 | ⏳ pending |
| windows/amd64 | ⏳ pending |

## Preparing JRE tarballs

Download from [Adoptium](https://adoptium.net/download/):

```sh
# macOS arm64
curl -L -o internal/jdk/embed/jre/jre_darwin_arm64.tar.gz \
  "https://api.adoptium.net/v3/binary/latest/25/ga/mac/aarch64/jre/hotspot/normal/eclipse"

# macOS amd64
curl -L -o internal/jdk/embed/jre/jre_darwin_amd64.tar.gz \
  "https://api.adoptium.net/v3/binary/latest/25/ga/mac/x64/jre/hotspot/normal/eclipse"

# Windows amd64
curl -L -o internal/jdk/embed/jre/jre_windows_amd64.zip \
  "https://api.adoptium.net/v3/binary/latest/25/ga/windows/x64/jre/hotspot/normal/eclipse"
```

## How it works

1. Each platform has a file like `embed_darwin_arm64.go` with `//go:build` constraint
2. The compressed JRE tarball is embedded via `//go:embed`
3. At runtime, `jdk.Ensure(dir)` extracts the tarball (stripping the first path component)
4. On macOS, the `.app` bundle (`Contents/Home/`) is flattened to `dir/`
5. All `bin/*` files get executable permissions
6. Subsequent calls are idempotent — extraction happens only once
