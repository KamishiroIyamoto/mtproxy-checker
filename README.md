<div align="center" style="margin-bottom: 15px;">
  <img src="./assets/mtproxy-checker-logo.png" width="618" height="auto">
</div>

# mtproxy-checker

A small Go utility that checks which MTProto proxies in a list actually work. It performs a real MTProto handshake (`help.getNearestDC`) through each proxy using [gotd/td](https://github.com/gotd/td), so a proxy is reported as working only if it can relay a real Telegram request.

---

## Features

- Works on **Linux**, **macOS**, and **Windows**
- Real MTProto handshake, not just a TCP port check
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

Each release ships one checksum file per architecture: `checksums_amd64.txt` and `checksums_arm64.txt`. To verify downloaded files (optional but recommended), put the files and the checksum file in one folder and run:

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
| Termux (Android) | `mtproxy-checker_X.Y.Z_android_arm64.termux.deb` |
| Android archive | `mtproxy-checker_X.Y.Z_android_arm64.tar.gz` |
| Windows MSIX | `mtproxy-checker_X.Y.Z_windows_<arch>.msix` |
| Windows archive | `mtproxy-checker_X.Y.Z_windows_<arch>.zip` |

None of the builds are code-signed. See the notes in the macOS and Windows sections.

### macOS

#### Homebrew (recommended)

```bash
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
flatpak run com.KamishiroIyamoto.mtproxy-checker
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

Download the `.zip` for your architecture (`windows_amd64` for most PCs, `windows_arm64` for ARM devices). The simplest setup is a small PowerShell snippet:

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

What happens:

1. In the background, the program checks whether a newer version exists.
2. It downloads a fresh proxy list from [SoliSpirit/mtproto](https://github.com/SoliSpirit/mtproto) into your **Downloads** folder as `all_proxies.txt`. If the download fails but a previous copy exists, that copy is used and you're told how old it is.
3. Duplicates are removed.
4. Every proxy gets a quick TCP check; reachable ones are immediately passed on to the full MTProto check, so both stages run concurrently.
5. Working proxies are sorted by latency and written to `working_proxies.txt` in the same folder.
6. The sorted list is printed to `stdout`.
7. If a newer version was found, a notice is printed at the very end.

Press **Ctrl+C** at any time to stop - proxies confirmed so far are still saved. Press it a second time to quit immediately.

Options:

```
mtproxy-checker --update   # update to the latest version
mtproxy-checker --clean    # delete the downloaded and generated proxy lists
mtproxy-checker --help     # show help, including where the files are stored
```

Single-dash forms (`-update`, `-clean`) work too.

Environment:

```
MTPROXY_CHECKER_EMOJI=0|1   force plain-text (0) or emoji (1) output
```

---

## Updating

mtproxy-checker checks GitHub for a newer release. If one exists, you'll see a message at the end of the run:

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
| Flatpak | Same. Run the printed command from a regular terminal, outside the Flatpak sandbox | `flatpak install --user --reinstall <path>` |
| Termux package | Downloads the package (into `~/storage/downloads` if storage access is set up) and prints the command | `apt install <path>` |
| MSIX | Same. Run the printed command in PowerShell | `Add-AppxPackage -Path <path> -ForceApplicationShutdown` |

`<path>` is the full path of the downloaded file, which the program prints for you. If anything goes wrong (for example, no suitable package is found in the release), the program prints an error and a link to the [Releases](https://github.com/KamishiroIyamoto/mtproxy-checker/releases) page, so you can download the update manually.

---

## Output

Messages and progress go to `stderr`; `stdout` contains **only** the proxy URLs.

```text
📥 Downloading a fresh proxy list...
📋 Got 389 proxies to check (skipped 11 duplicates)
🔎 Checking them now - this usually takes under a minute. Press Ctrl+C to stop early.
⠼ Reachable: 312/389 (98 open) | Handshake: 71/98 | Working: 12 | 9s
🎉 Done in 17.4s: 15 working proxies out of 389!
⚡ Fastest one answered in 182ms
💾 Saved to /home/user/Downloads/working_proxies.txt

✅ Working proxies, fastest first:
https://t.me/proxy?server=...&port=...&secret=...
...
```

Save only the list to a file:

```bash
mtproxy-checker > working.txt
```

Hide all messages and progress:

```bash
mtproxy-checker 2>/dev/null
```

---

## Configuration

All settings live in `config.go`. Changing any of these requires building from source.

> **File descriptor limits.** At peak the checker holds about `tcpWorkers + mtprotoWorkers` sockets. The defaults (~200) fit under macOS's default soft limit of 256. If you raise them on macOS, also raise the limit first: `ulimit -n 4096`.

If your network is flaky and you see fewer working proxies than expected, try `mtprotoAttempts = 2` or a longer `tcpTimeout`.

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
| Flatpak | `flatpak uninstall com.KamishiroIyamoto.mtproxy-checker` |
| Termux package | `apt remove mtproxy-checker` |
| Archive in Termux | `rm "$PREFIX/bin/mtproxy-checker"` |
| MSIX | `Get-AppxPackage *mtproxy-checker* \| Remove-AppxPackage` |

Packages downloaded by `--update` stay in your Downloads folder (for example `mtproxy-checker_X.Y.Z_linux_amd64.deb`); delete them manually if you don't need them.

If you added a custom `PATH` entry just for `mtproxy-checker` (for example `%USERPROFILE%\bin` on Windows), remove it manually via your system settings.

---

## How it works

1. **Parsing.** `server`, `port`, and `secret` are extracted from each `t.me/proxy` URL (hex, base64url, and base64 secrets are supported). Entries with the same `host:port` and secret are checked once.
2. **Stage 1 - TCP.** A plain TCP connect with a short timeout. Closed ports fail instantly, dead hosts within `tcpTimeout`. Most of a typical list is filtered out here, cheaply.
3. **Stage 2 - MTProto.** For each reachable proxy, an MTProxy resolver is built via `dcs.MTProxy`, and `gotd/td` connects with the public test credentials (`telegram.TestAppID` / `telegram.TestAppHash`) and calls `help.getNearestDC`. This method does **not** require authorization, but it does require a fully working MTProto tunnel.
4. **Fail-fast.** gotd normally reconnects with backoff after a failure, which would burn the whole timeout on a broken proxy. A thin resolver wrapper counts connection attempts and aborts the check as soon as a reconnect is attempted.
5. **Ranking.** Time to a successful `help.getNearestDC` is recorded, and results are sorted fastest first.

Any failure - timeout, invalid secret, connection refused, RPC error - counts as "not working".

---

## License

MIT