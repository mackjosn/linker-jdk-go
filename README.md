# linker-jdk-go

Go 语言嵌入式 JDK/JRE 库，通过 `go:embed` 将 Temurin JRE 打入二进制文件，启动时自动释放，无需用户手动安装 Java 运行环境。

## 功能特性

- **零依赖部署**：JRE 嵌入 Go 二进制文件，用户无需安装 Java
- **跨平台**：支持 macOS (arm64/amd64) 和 Windows (amd64)
- **按需提取**：首次调用 `Ensure()` 时自动解压到磁盘，后续调用直接返回
- **幂等安全**：同目录多次提取不会重复写入
- **优雅降级**：当前平台无嵌入式 JRE 时自动回退系统 PATH

## 安装方法

```bash
go get github.com/mackjosn/linker-jdk-go/pkg/jdk
```

## 快速开始

```go
package main

import (
    "fmt"
    "os/exec"

    "github.com/mackjosn/linker-jdk-go/pkg/jdk"
)

func main() {
    // 提取 JRE 到指定目录，返回 java 可执行文件路径
    javaPath, err := jdk.Ensure("./runtime/jdk")
    if err != nil {
        panic(err)
    }

    // 运行 Java 程序
    cmd := exec.Command(javaPath, "-version")
    output, _ := cmd.CombinedOutput()
    fmt.Println(string(output))
}
```

## 支持的平台

| 平台 | JRE 版本 | 压缩体积 | 解压体积 |
|------|---------|---------|---------|
| darwin/arm64 | Temurin 25.0.3+9 | 54MB | 182MB |
| darwin/amd64 | Temurin 25.0.3+9 | 40MB | ~180MB |
| windows/amd64 | Temurin 25.0.3+9 | 56MB | ~180MB |

## API 参考

### jdk.Ensure

```go
func Ensure(targetDir string) (string, error)
```

- `targetDir`：JRE 解压目标目录，为空时使用系统临时目录
- 返回：`java`（或 `java.exe`）可执行文件的绝对路径
- 提取后的目录结构统一为 `targetDir/bin/java`

### 回退机制

当前平台无嵌入式 JRE 时，自动调用 `exec.LookPath("java")` 查找系统安装的 Java。

## 工作原理

1. 每个平台文件（如 `embed_darwin_arm64.go`）通过 `//go:build` 约束编译
2. 压缩的 JRE tarball 通过 `//go:embed` 嵌入为 `[]byte`
3. 运行时调用 `jdk.Ensure(dir)` 解压 tarball（剥离顶层目录）
4. macOS 的 `.app` 包结构（`Contents/Home/`）自动展平到根目录
5. `bin/*` 文件在 Unix 上自动设置可执行权限
6. 同一目标目录的多次调用幂等，只解压一次

## 解压后的目录结构

```
targetDir/
├── bin/
│   ├── java           # Java 启动器
│   ├── keytool
│   └── ...
├── lib/               # JRE 运行库
├── conf/              # JRE 配置
├── legal/             # 第三方许可
└── release            # 版本信息
```

## 自行准备 JRE 包

从 [Adoptium](https://adoptium.net/download/) 下载对应平台的 JRE：

```sh
# macOS arm64
curl -L -o internal/jdk/embed/jre/jre_darwin_arm64.tar.gz \
  "https://api.adoptium.net/v3/binary/latest/25/ga/mac/aarch64/jre/hotspot/normal/eclipse"

# macOS amd64
curl -L -o internal/jdk/embed/jre/jre_darwin_amd64.tar.gz \
  "https://api.adoptium.net/v3/binary/latest/25/ga/mac/x64/jre/hotspot/normal/eclipse"

# Windows amd64
curl -L -o internal/jdk/embed/jre/jre_windows_amd64.tar.gz \
  "https://api.adoptium.net/v3/binary/latest/25/ga/windows/x64/jre/hotspot/normal/eclipse"
```

然后创建或更新对应平台的 `embed_<os>_<arch>.go` 文件。

## 注意事项

1. 嵌入 JRE 会使 Go 二进制增加约 55-60MB 体积
2. 首次解压需要约 180MB 磁盘空间
3. 每次进程重启时默认重新解压（除非目标目录已存在）
4. 建议使用固定的解压目录（如应用配置目录），避免每次启动都重新解压

## 许可证

MIT License
