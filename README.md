<div align="center" style="margin-bottom: 15px;">
  <a href="https://github.com/KamishiroIyamoto/mtproxy-checker"><img src="./assets/icon-256.png" width="256" height="auto"></a>
</div>

# MTProxy Checker CLI

[![Clones](https://img.shields.io/badge/dynamic/json?url=https://raw.githubusercontent.com/KamishiroIyamoto/mtproxy-checker/badges/clones.json&query=$.total_short&label=Clones&logo=github&logoColor=white)](https://github.com/KamishiroIyamoto/mtproxy-checker)
[![Views](https://img.shields.io/badge/dynamic/json?url=https://raw.githubusercontent.com/KamishiroIyamoto/mtproxy-checker/badges/views.json&query=$.total_short&label=Views&logo=github&logoColor=white)](https://github.com/KamishiroIyamoto/mtproxy-checker)
[![Build Status](https://img.shields.io/github/actions/workflow/status/KamishiroIyamoto/mtproxy-checker/release.yml?label=build&logo=github&logoColor=white&color=blue)](https://github.com/KamishiroIyamoto/mtproxy-checker/actions/workflows/release.yml)
[![Latest Release](https://img.shields.io/github/v/release/KamishiroIyamoto/mtproxy-checker?logo=github&logoColor=white&color=blue&label=Release)](https://github.com/KamishiroIyamoto/mtproxy-checker/releases)
[![License](https://img.shields.io/github/license/KamishiroIyamoto/mtproxy-checker?logo=github&logoColor=white&color=blue&label=License)](https://github.com/KamishiroIyamoto/mtproxy-checker/blob/main/LICENSE)

A small Go utility that checks which MTProto proxies in a list actually work. It performs a real MTProto handshake through each proxy using [gotd/td](https://github.com/gotd/td), so a proxy is reported as working only if it can relay a real Telegram request.

---

## Features

- Works on **Linux**, **macOS**, and **Windows**
- Real MTProto handshake, not just a TCP port check
- Three input modes: the auto-downloaded public list, a **local file**, or a **single proxy URL**
- Accepts proxy URLs in `t.me/proxy`, `tg://proxy`, `mtproxy://`, and bare query-string form
- Two-stage pipeline: fast TCP pre-check (128 parallel) feeds a full MTProto check (64 parallel)
- Fail-fast: a proxy that drops the connection is rejected immediately instead of waiting for the timeout
- Duplicate proxies are detected and checked only once
- Working proxies are sorted by handshake latency, fastest first
- Ctrl+C stops the run and still saves everything found so far
- Tells you when a new version is available and can update itself (see [Updating](#updating))

---

## Installation

Grab the latest version from the [**Releases**](https://github.com/KamishiroIyamoto/mtproxy-checker/releases) page, or use Homebrew on macOS.

In the commands below, replace `X.Y.Z` with the version number (without the leading `v`) and pick `amd64` (Intel/AMD) or `arm64` (ARM) to match your machine.

Each release ships one checksum file per architecture: `checksums_amd64.txt` and `checksums_arm64.txt`. To verify downloaded files, put the files and the checksum file in one folder and run:

```bash
sha256sum -c checksums_amd64.txt --ignore-missing
```

| Platform / format | Release file |
|---|---|
| Homebrew (macOS) | - (installed from a tap) |
| macOS archive | `mtproxy-checker_X.Y.Z_darwin_amd64.tar.gz` / `..._darwin_arm64.tar.gz` |
| Linux archive | `mtproxy-checker_X.Y.Z_linux_<arch>.tar.gz` |
| Debian / Ubuntu | `mtproxy-checker_X.Y.Z_linux_<arch>.deb` |
| Alpine | `mtproxy-checker_X.Y.Z_linux_<arch>.apk` |
| Fedora / RHEL / openSUSE | `mtproxy-checker_X.Y.Z_linux_<arch>.rpm` |
| Arch Linux | `mtproxy-checker_X.Y.Z_linux_<arch>.pkg.tar.zst` |
| OpenWrt | `mtproxy-checker_X.Y.Z_linux_<arch>.ipk` |
| Flatpak | `mtproxy-checker_X.Y.Z_linux_<arch>.flatpak` |
| AppImage | `mtproxy-checker_X.Y.Z_linux_<arch>.AppImage` |
| Termux (Android) | `mtproxy-checker_X.Y.Z_android_arm64.termux.deb` |
| Android archive | `mtproxy-checker_X.Y.Z_android_arm64.tar.gz` |
| Windows MSIX | `mtproxy-checker_X.Y.Z_windows_<arch>.msix` |
| Windows archive | `mtproxy-checker_X.Y.Z_windows_<arch>.zip` |

None of the builds are code-signed. See the notes in the macOS and Windows sections.

### macOS

#### Homebrew (recommended)

```bash
brew trust --cask KamishiroIyamoto/tap/mtproxy-checker
brew install --cask KamishiroIyamoto/tap/mtproxy-checker
```

The cask is not signed or notarized by Apple. It removes the quarantine flag on install, so Gatekeeper does not block the binary.

#### Archive (`.tar.gz`)

Download the archive matching your Mac:

- `darwin_amd64` - Intel Macs
- `darwin_arm64` - Apple Silicon (M1/M2/M3 and newer)

```bash
tar -xzf mtproxy-checker_X.Y.Z_darwin_arm64.tar.gz
sudo install -m 755 mtproxy-checker /usr/local/bin/
```

macOS may refuse to run a binary downloaded through a browser (Gatekeeper). If that happens, clear the quarantine flag:

```bash
sudo xattr -d com.apple.quarantine /usr/local/bin/mtproxy-checker
```

### Linux

#### Generic archive (`.tar.gz`) - any distribution

```bash
tar -xzf mtproxy-checker_X.Y.Z_linux_amd64.tar.gz
sudo install -m 755 mtproxy-checker /usr/local/bin/
```

#### Debian / Ubuntu / Linux Mint / Pop!_OS (`.deb`)

```bash
sudo apt install ./mtproxy-checker_X.Y.Z_linux_amd64.deb
```

#### Alpine Linux (`.apk`)

```bash
sudo apk add --allow-untrusted ./mtproxy-checker_X.Y.Z_linux_amd64.apk
```

`--allow-untrusted` is required because the package is not signed by an Alpine repository key.

#### Fedora / RHEL / CentOS Stream / Rocky / AlmaLinux (`.rpm`)

```bash
sudo dnf install ./mtproxy-checker_X.Y.Z_linux_amd64.rpm
```

#### openSUSE (`.rpm`)

```bash
sudo zypper --no-gpg-checks install ./mtproxy-checker_X.Y.Z_linux_amd64.rpm
```

`--no-gpg-checks` is required because the package is not signed.

#### Arch Linux / Manjaro / EndeavourOS (`.pkg.tar.zst`)

```bash
sudo pacman -U ./mtproxy-checker_X.Y.Z_linux_amd64.pkg.tar.zst
```

#### OpenWrt (`.ipk`)

```bash
opkg install ./mtproxy-checker_X.Y.Z_linux_amd64.ipk
```

#### Flatpak (any Linux desktop)

```bash
# User installation (recommended)
flatpak install --user ./mtproxy-checker_X.Y.Z_linux_amd64.flatpak

# Or system-wide
sudo flatpak install ./mtproxy-checker_X.Y.Z_linux_amd64.flatpak
```

Run it with:

```bash
flatpak run io.github.KamishiroIyamoto.mtproxy-checker
```

#### AppImage (portable `.AppImage`)

```bash
chmod +x mtproxy-checker_X.Y.Z_linux_amd64.AppImage
./mtproxy-checker_X.Y.Z_linux_amd64.AppImage
```

#### Termux (Android)

Download the `android_arm64` Termux package from the Releases page in your browser, then in Termux run:

```bash
termux-setup-storage
apt install ~/storage/downloads/mtproxy-checker_*_android_arm64*.deb
```

Alternatively, use the plain archive:

```bash
tar -xzf ~/storage/downloads/mtproxy-checker_X.Y.Z_android_arm64.tar.gz
install -m 755 mtproxy-checker "$PREFIX/bin/"
```

### Windows

You have two options: a plain `.zip` archive (works everywhere) or an MSIX package.

#### ZIP archive (recommended)

Download the `.zip` for your architecture (`windows_amd64` for most PCs, `windows_arm64` for ARM devices). Move the `mtproxy-checker.exe` file to any convenient location and run it as a regular program.

Or run a small code snippet in PowerShell:

```powershell
# 1. Create a folder for your binaries (one-time)
New-Item -ItemType Directory -Force -Path "$env:USERPROFILE\bin" | Out-Null

# 2. Unzip the release into it
Expand-Archive -Path .\mtproxy-checker_X.Y.Z_windows_amd64.zip -DestinationPath "$env:USERPROFILE\bin" -Force

# 3. Add that folder to your user PATH (one-time)
$p = [Environment]::GetEnvironmentVariable("Path", "User")
if ($p -notlike "*$env:USERPROFILE\bin*") {
    [Environment]::SetEnvironmentVariable("Path", "$p;$env:USERPROFILE\bin", "User")
}
```

Restart your terminal afterwards, then just type `mtproxy-checker`.

#### MSIX package

```powershell
Add-AppxPackage .\mtproxy-checker_X.Y.Z_windows_amd64.msix
```

The package is not signed, so Windows may refuse to install it unless you enable developer mode or trust the publisher certificate. If the installation fails, or `mtproxy-checker` isn't available in your terminal afterwards, use the ZIP archive instead.

---

## Usage

```
mtproxy-checker
```

Press **Ctrl+C** at any time to stop - proxies confirmed so far are still saved. Press it a second time to quit immediately.

Options:

```
mtproxy-checker                        # download a fresh public list and check everything in it
mtproxy-checker --file PATH            # check proxies from a local file instead of downloading
mtproxy-checker --proxy URL            # check a single proxy URL
mtproxy-checker --lightweight          # less stringent check: single round via help.getNearestDC
mtproxy-checker --update               # update to the latest version
mtproxy-checker --clean                # delete the downloaded and generated proxy lists
mtproxy-checker --help                 # show help, including where the files are stored
```

Single-dash forms (`-lightweight`, `-update`, `-clean`, `-file`, `-proxy`) work too.

`--file` and `--proxy` are mutually exclusive and cannot be combined with `--update` or `--clean`.

### Supported proxy URL formats

Every proxy is accepted in any of these forms (used by both `--proxy` and `--file`):

```
https://t.me/proxy?server=1.2.3.4&port=443&secret=...
tg://proxy?server=1.2.3.4&port=443&secret=...
mtproxy://server=1.2.3.4&port=443&secret=...
server=1.2.3.4&port=443&secret=...
```

The `secret` value may be hex, URL-safe base64 with padding, or URL-safe base64 without padding.

`--file` expects one proxy per line; empty lines and lines starting with `#` are ignored.

Save only the list to a file:

```bash
mtproxy-checker > working.txt
```

Hide all messages and progress:

```bash
mtproxy-checker 2>/dev/null
```

Environment:

```
MTPROXY_CHECKER_EMOJI=0|1   force plain-text (0) or emoji (1) output
```

Messages and progress go to `stderr`; `stdout` contains **only** the proxy URLs.

<div align="center" style="margin-bottom: 15px;">
  <img src="./assets/screenshot.png" width="720" height="auto">
</div>

What happens depends on the mode you pick.

### Default mode (no flags)

1. In the background, the program checks whether a newer version exists.
2. It downloads a fresh proxy list from [SoliSpirit/mtproto](https://github.com/SoliSpirit/mtproto) into your **Downloads** folder as `all_proxies.txt`. If the download fails but a previous copy exists, that copy is used and you're told how old it is.
3. Duplicates are removed.
4. Every proxy gets a quick TCP check; reachable ones are immediately passed on to the full MTProto check across all data centers, so both stages run concurrently.
5. Working proxies are sorted by latency and written to `working_proxies.txt` in the same folder.
6. The sorted list is printed to `stdout`.
7. If a newer version was found, a notice is printed at the very end.

### Local file mode (`--file PATH`)

Same as above, except step 2 is skipped: proxies are read from the given file. The sorted results are still written to `working_proxies.txt` and printed to `stdout`.

### Single proxy mode (`--proxy URL`)

Only one proxy is checked. The program prints whether it works and, if it does, the proxy URL to `stdout`. Nothing is saved and no files are written.

---

## Updating

MTProxy Checker checks GitHub for a newer release. If one exists, you'll see a message at the end of the run:

```text
💡 A new version is available: 1.2.3 (you have 1.2.2). Run `mtproxy-checker --update` to update.
```

Run `mtproxy-checker --update` to update. What it does depends on how the program was installed (it detects this automatically):

| Installed from | What `--update` does | Command you run yourself |
|---|---|---|
| Archive (`.tar.gz` / `.zip`), including macOS and Linux manual installs | Replaces the binary in place. If it lives in a protected folder such as `/usr/local/bin`, run `sudo mtproxy-checker --update` | - |
| Homebrew | Prints the command, downloads nothing | `brew update && brew upgrade --cask mtproxy-checker` |
| `.deb` | Downloads the package into your **Downloads** folder and prints the command | `sudo apt install <path>` |
| `.apk` | Same | `sudo apk add --allow-untrusted --upgrade <path>` |
| `.rpm` | Same | `sudo dnf install <path>` (or `zypper --no-gpg-checks install`, `yum install`, `rpm -U`, whichever your system has) |
| `.pkg.tar.zst` | Same | `sudo pacman -U <path>` |
| `.ipk` | Same | `opkg install <path>` |
| Flatpak | Same | `flatpak install --user --reinstall <path>` |
| `.AppImage` | Replaces the `.AppImage` file in place | - |
| Termux package | Downloads the package (into `~/storage/downloads` if storage access is set up) and prints the command | `apt install <path>` |
| MSIX | Same. Run the printed command in PowerShell | `Add-AppxPackage -Path <path> -ForceApplicationShutdown` |

`<path>` is the full path of the downloaded file, which the program prints for you. If anything goes wrong (for example, no suitable package is found in the release), the program prints an error and a link to the [Releases](https://github.com/KamishiroIyamoto/mtproxy-checker/releases) page, so you can download the update manually.

---

## Configuration

The checking logic lives in a separate module, [**mtproxy-checker-core**](https://github.com/KamishiroIyamoto/mtproxy-checker-core). Its tunables are in `core/config.go`:

- `DefaultTCPWorkers` — number of parallel TCP pre-checks (128)
- `DefaultTCPTimeout` — per-connection TCP timeout (3 s)
- `DefaultMTWorkers` — number of parallel MTProto checks (64)
- `DefaultMTTimeout` — per-proxy MTProto timeout (10 s)
- `DefaultMTAttempts` — MTProto reconnect attempts before a proxy is rejected (1)
- `DefaultDeepRounds`, `DefaultDeepPings`, `DefaultDeepNumberOfDC`, ... — deep-check parameters

CLI-specific settings — file names, the default folder, GitHub metadata — stay in this repository's `config.go`.

Changing any of these requires building from source.

> **File descriptor limits.** At peak the checker holds about `tcpWorkers + mtprotoWorkers` sockets. The defaults (~200) fit under macOS's default soft limit of 256. If you raise them on macOS, also raise the limit first: `ulimit -n 4096`.

If your network is flaky and you see fewer working proxies than expected, try `DefaultMTAttempts = 2` or a longer `DefaultTCPTimeout` in the core package.

---

## Uninstall

First, clean up the proxy lists the program downloaded and generated (optional):

```bash
mtproxy-checker --clean
```

Then remove the program the same way you installed it:

| Installed from | Remove with |
|---|---|
| Homebrew | `brew uninstall --cask mtproxy-checker` |
| Archive on Linux / macOS | `sudo rm /usr/local/bin/mtproxy-checker` |
| Archive on Windows (ZIP) | `Remove-Item "$env:USERPROFILE\bin\mtproxy-checker.exe"` |
| `.deb` | `sudo apt remove mtproxy-checker` |
| `.apk` | `sudo apk del mtproxy-checker` |
| `.rpm` (Fedora, RHEL, ...) | `sudo dnf remove mtproxy-checker` |
| `.rpm` (openSUSE) | `sudo zypper remove mtproxy-checker` |
| `.pkg.tar.zst` | `sudo pacman -R mtproxy-checker` |
| `.ipk` | `opkg remove mtproxy-checker` |
| Flatpak | `flatpak uninstall io.github.KamishiroIyamoto.mtproxy-checker` |
| `.AppImage` | `rm mtproxy-checker_X.Y.Z_linux_<arch>.AppImage` |
| Termux package | `apt remove mtproxy-checker` |
| Archive in Termux | `rm "$PREFIX/bin/mtproxy-checker"` |
| MSIX | `Get-AppxPackage *mtproxy-checker* \| Remove-AppxPackage` |

Packages downloaded by `--update` stay in your Downloads folder (for example `mtproxy-checker_X.Y.Z_linux_amd64.deb`); delete them manually if you don't need them.

If you added a custom `PATH` entry just for `mtproxy-checker` (for example `%USERPROFILE%\bin` on Windows), remove it manually via your system settings.

---

## License

MIT