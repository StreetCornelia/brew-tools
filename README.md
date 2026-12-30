# brew-tools

这里集中维护 Dash 的命令行工具源码。每个工具独立发布，在 [Homebrew Tap](https://github.com/StreetCornelia/homebrew-tap) 中有各自的配方，可以单独安装、升级和卸载。

| 工具 | 用途 | 安装 |
| --- | --- | --- |
| [spcli](spcli/) | 从命令行控制 Spotify 桌面端 | `brew install StreetCornelia/tap/spcli` · [Windows 下载](spcli/README.md#windows) |

## 开发与发布

进入对应工具的目录，按其中的 README 构建和测试。每个工具单独发布，Git 标签采用 `工具名-v版本号`，例如 `spcli-v0.2.0`。首次发布的 [spcli 0.1.0](https://github.com/StreetCornelia/brew-tools/releases/tag/v0.1.0) 沿用原标签 `v0.1.0`。
