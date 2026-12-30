# spcli

用 Go 调用 Spotify 桌面端自带的命令行程序。需要本机安装包含该程序的 Spotify，查询账号和控制播放时请先打开客户端并登录。spcli 没有自己的 Spotify 业务逻辑，也不携带 Spotify 二进制文件。

## 安装

### macOS

```sh
brew install StreetCornelia/tap/spcli
spcli --help
spcli status --format json
```

也可从 [spcli 0.1.0](https://github.com/StreetCornelia/brew-tools/releases/tag/v0.1.0) 下载 darwin 压缩包。Apple 芯片选 arm64，Intel 选 amd64。解压后运行 `./spcli --help`。

### Windows

从 [spcli 0.1.0](https://github.com/StreetCornelia/brew-tools/releases/tag/v0.1.0) 下载 windows ZIP。Intel 和 AMD 的 64 位电脑选 amd64，Windows on Arm 选 arm64。解压后在该目录打开 PowerShell。

```powershell
.\spcli.exe --help
.\spcli.exe status --format json
```

如需在任意目录使用，把解压目录加入用户 PATH。发布包只包含转发程序，未做 Windows 代码签名或 macOS 公证。本项目由社区维护，与 Spotify 无隶属关系。

## 构建与使用

需要 Go 1.22 或更高版本，无第三方依赖。在仓库的 `spcli/` 目录运行以下命令。Windows 构建时把输出名改为 `bin/spcli.exe`。

```sh
go test ./...
go build -o bin/spcli .
./bin/spcli --help
./bin/spcli status --format json
./bin/spcli search --help
./bin/spcli search "周杰伦" --type track --limit 5 --format json
```

帮助来自 Spotify，示例中的 `spotify_cli` 或完整路径可以替换成 `./bin/spcli`。参数校验和输出格式也由 Spotify 决定。实测部分无效参数会被忽略，脚本如需 JSON 应检查返回内容。

## 定位规则

如设置了 `SPOTIFY_CLI_PATH`，只使用它指向的可执行文件绝对路径。否则依次检查下表位置。路径中的程序会以当前用户身份运行，请只指定可信的文件。

| 系统 | 按顺序检查的路径 |
| --- | --- |
| macOS | `/Applications/Spotify.app/Contents/MacOS/spotify_cli`、`~/Applications/Spotify.app/Contents/MacOS/spotify_cli` |
| Windows | `%APPDATA%\Spotify\spotify_cli.exe`、`%LOCALAPPDATA%\Spotify\spotify_cli.exe`、`%ProgramFiles%\Spotify\spotify_cli.exe` |
| Linux | `/usr/share/spotify/spotify_cli`、`/opt/spotify/spotify_cli`、`/snap/spotify/current/usr/share/spotify/spotify_cli`、`/var/lib/snapd/snap/spotify/current/usr/share/spotify/spotify_cli` |

自定义安装位置示例（PowerShell）：

```powershell
$env:SPOTIFY_CLI_PATH = 'D:\Apps\Spotify\spotify_cli.exe'
.\bin\spcli.exe status --format json
```

- macOS 已用本机桌面版验证。
- Windows 已在 [WinGet 清单](https://github.com/microsoft/winget-pkgs/tree/master/manifests/s/Spotify/Spotify) 对应的 1.3.14.3042 x64 安装包中找到 `spotify_cli.exe`。[已有项目](https://github.com/iwillwill-ALLWILL/spotify-taskbar-plugin) 使用 APPDATA 路径。其余位置仅作候选。未在 Windows 实机运行，也未验证 Microsoft Store 版。
- Linux 路径仅供探测。检查了 [Debian 包](https://repository.spotify.com/pool/non-free/s/spotify-client/) 1.3.12.2781 amd64 和 [Snap](https://snapcraft.io/spotify) amd64 修订版 99、105 的文件清单，均未发现 `spotify_cli`。这些版本无法使用纯转发。未验证 Flatpak。普通 Spotify 图形程序不能代替该文件。

## 进程行为

macOS 和 Linux 用 `syscall.Exec` 替换当前进程。[Go 在 Windows 上不支持此调用](https://go.dev/src/syscall/exec_windows.go)，因此 Windows 用 `os/exec` 等待子进程结束。各平台均转发参数、环境、标准输入、标准输出、标准错误和退出码。定位失败时 spcli 返回 127，启动失败时返回 126。

## 发布新版本

在 `spcli/` 目录运行 `./scripts/package.sh 0.2.0`（以 0.2.0 为例）。脚本执行测试和静态检查，生成 macOS、Windows 各两种架构的压缩包、校验文件和 Homebrew 配方，不会自动上传。

1. 将本页的下载链接更新到新版本。使用标签 `spcli-v0.2.0` 在 [brew-tools](https://github.com/StreetCornelia/brew-tools/releases) 发布 `dist/spcli-v0.2.0/` 下的四个压缩包和 `SHA256SUMS`。
2. 下载并核对发布文件后，用同一目录的 `spcli.rb` 更新 [Tap 配方](https://github.com/StreetCornelia/homebrew-tap/blob/main/Formula/spcli.rb)。

最早发布的 0.1.0 保留原标签 `v0.1.0` 和原始压缩包。
