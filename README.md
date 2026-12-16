# stave-tui

Practice reading piano music in your terminal. Start with treble or bass clef,
then try the grand staff, ledger lines and accidentals. Scale exercises cover
major, natural minor, harmonic minor, melodic minor and key signatures.

Practice is untimed by default. Read the feedback and press Enter when ready.
Missed questions stay in Review until you answer them correctly.

在终端里练习钢琴识谱。从高音谱表或低音谱表开始，再挑战大谱表、加线和临时变音记号。
音阶练习涵盖大调、自然小调、和声小调、旋律小调和调号。

默认不限时，读完反馈后按 Enter 继续。错题会保留在「复习」中，直到答对。
随时按 Ctrl+L 切换中英文。

## Download / 下载

Choose a binary from [GitHub Releases](https://github.com/nirier/stave-tui/releases)
for your OS and CPU. Each release includes SHA256SUMS for verification.

按系统和处理器选择文件。Intel 和 AMD 64 位处理器选 amd64，Apple 芯片选 arm64。
可用 SHA256SUMS 校验下载文件。

| System / 系统 | amd64 | arm64 |
| --- | --- | --- |
| Linux | stave-tui-linux-amd64 | stave-tui-linux-arm64 |
| Linux static / 静态版 | stave-tui-linux-amd64-static | stave-tui-linux-arm64-static |
| macOS | stave-tui-darwin-amd64 | stave-tui-darwin-arm64 |
| Windows | stave-tui-windows-amd64.exe | stave-tui-windows-arm64.exe |

On Linux and macOS, make the download executable before starting it.
在 Linux 和 macOS 上先添加执行权限。以 Linux amd64 静态版为例：

```sh
chmod +x stave-tui-linux-amd64-static
./stave-tui-linux-amd64-static
```

On Windows, run the downloaded .exe in a terminal.
在 Windows 终端中运行下载的 .exe 文件。

## Controls / 按键

| Key | Action | 操作 |
| --- | --- | --- |
| Arrow keys / 方向键 | Navigate | 移动选择 |
| A–G | Answer a letter-only question immediately | 音名字母题直接作答 |
| + / - / n | Sharp, flat or natural in spelling questions | 升号、降号或还原号 |
| Enter | Confirm or advance | 确认或继续 |
| Ctrl+L | Switch language | 切换语言 |
| ? / Esc / q | Help, back or quit | 帮助、返回或退出 |

## Development / 开发

Run from the repository root with Go 1.27.3 or later.
在仓库根目录使用 Go 1.27.3 或更高版本运行。

```sh
go run ./cmd/stave-tui
```

With [just](https://just.systems/), run checks and build locally.
安装 just 后可执行检查和本地构建。

```sh
just check
just build
just release darwin arm64
just static linux amd64
```

Pushing a `v*` tag runs the [release workflow](.github/workflows/release.yml).
It runs checks, builds all eight binaries, verifies static linking on Linux
and publishes the files with checksums and generated release notes.

推送 `v*` 标签会触发发布流程。检查通过后，工作流构建上述八个文件，
验证 Linux 静态链接，并发布二进制文件、校验和及自动生成的发布说明。
