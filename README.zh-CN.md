# stave-tui

[English](README.md) | **简体中文**

在终端里练习钢琴识谱。从高音谱表或低音谱表开始，再挑战大谱表、加线和临时变音记号。
音阶练习涵盖大调、自然小调、和声小调、旋律小调和调号。

默认自由模式只显示每题用时。按 **s** 打开设置，按 **t** 切换倒计时，用 **-** / **+** 调整每题时限（1–600 秒，默认 10 秒）。按 **Enter** 应用，从下一题生效。打开帮助、设置或窗口过小时暂停计时。超时算错，读完反馈后按 Enter 继续。错题会保留在「复习」中，直到答对。

菜单按 **d** 查看各项练习的预计回忆率、学习覆盖率、到期题和错题数。再按 **d** 刷新，按 **Enter** 练习选中项。FSRS 用遗忘曲线估计记忆随时间的衰减，并安排复习间隔。到期题中优先复习预计回忆率最低的题。参考 Jost 定律，回忆率取整后相同时优先复习更早学过的题。旧进度以最早可用的复习时间近似首次学习时间。

先主动回忆并提交答案，再查看反馈。FSRS 默认目标记忆保持率为 90%，答错记为 Again，答对记为 Good。每个练习先出到期复习题，再出未学题。两者都完成后，菜单显示下次复习的本地时间。出现提示时按 **y** 可提前复习，直到退出当前题组。错题本同样支持提前复习。提前复习从最早将到期的题目开始，计入复习成绩并更新 FSRS 排期。
随时按 Ctrl+L 切换中英文。

## 下载

从 [GitHub 发布页](https://github.com/nirier/stave-tui/releases) 下载适合你系统和处理器的文件。
Intel 和 AMD 64 位处理器选 amd64，Apple 芯片选 arm64。
可用 SHA256SUMS 校验下载文件。

| 系统 | amd64 | arm64 |
| --- | --- | --- |
| Linux | stave-tui-linux-amd64 | stave-tui-linux-arm64 |
| Linux 静态版 | stave-tui-linux-amd64-static | stave-tui-linux-arm64-static |
| macOS | stave-tui-darwin-amd64 | stave-tui-darwin-arm64 |
| Windows | stave-tui-windows-amd64.exe | stave-tui-windows-arm64.exe |

在 Linux 和 macOS 上，运行前需先添加执行权限。以下示例使用 Linux amd64 静态版。

```sh
chmod +x stave-tui-linux-amd64-static
./stave-tui-linux-amd64-static
```

在 Windows 终端中运行下载的 .exe 文件。

## 命令行

运行 `stave-tui` 开始练习。使用 `-h` 或 `--help` 查看帮助，使用 `-v` 或
`--version` 查看发布标签（开发构建显示 `dev`）。

## 按键

| 按键 | 操作 |
| --- | --- |
| 方向键 | 移动选择 |
| A–G | 音名字母题直接作答 |
| + / - / n | 升号、降号或还原号 |
| Enter | 确认或继续 |
| Ctrl+L | 切换语言 |
| ? / Esc / q | 帮助、返回或退出 |

## 开发

在仓库根目录使用 Go 1.27.3 或更高版本运行。

```sh
go run ./cmd/stave-tui
```

安装 [just](https://just.systems/) 后可执行检查和本地构建。

```sh
just check
just build
just release darwin arm64
just static linux amd64
```

推送 `v*` 标签会触发[发布流程](.github/workflows/release.yml)。检查通过后，工作流构建上述八个文件，
验证 Linux 静态链接，并发布二进制文件、校验和及自动生成的发布说明。
