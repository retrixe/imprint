# imprint

A small, intuitive app to flash ISOs and disk images to external drives e.g. USB drives.

![Screenshot of Imprint](https://f002.backblazeb2.com/file/retrixe-storage-public/imprint/imprint.png)

## Quick Start

1. Download the latest version of Imprint from the [releases page](https://github.com/retrixe/imprint/releases).
2. Run Imprint:
   - ~~On Windows, double-click the `imprint.exe` file.~~\
     Windows is currently not supported. Support is being tracked in [issue #3](https://github.com/retrixe/imprint/issues/3).
   - On macOS, extract the archive and double-click the `imprint` app.
   - On Linux, extract the archive and double-click the `imprint` app.
3. Proceed to flash your drive by following the steps in the app 🎉

## Linux ARM64 builds

For 64-bit ARM Linux, download `imprint-Linux-ARM64` from a successful [Go CI run](https://github.com/retrixe/imprint/actions/workflows/go.yml). On Ubuntu 22.04, install `libwebkit2gtk-4.0-dev`, extract the artifact, run `chmod +x imprint`, then launch `./imprint`.

The current WebView binding looks up `libwebkit2gtk-4.0.so` at runtime. Ubuntu ships this unversioned link in the development package. With only `libwebkit2gtk-4.0-37` installed, `./imprint --version` can succeed while the app opens a blank window.

CI builds natively on Ubuntu 22.04 ARM64 so cgo can link against the host's GTK and WebKit libraries. To reproduce the build on that platform with Go 1.22+, Node.js LTS and Corepack enabled:

```sh
sudo apt-get install build-essential pkg-config libwebkit2gtk-4.0-dev
yarn install --immutable
yarn build
./imprint --version
go test ./...
```

## Supported Images / Hardware

This app is tested with a variety of ISOs from various Linux distributions e.g. Ubuntu, Fedora, openSUSE, Raspbian, etc. It should work with all disk images which can be flashed directly through `dd`.

Hardware regularly tested against include SD cards, USB flash drives, and external USB hard drives.

⚠️ Support for CD/DVD drives is untested. Flashing to a CD/DVD using this tool may result in a non-functional boot media. If you would like to hack on this, please open an issue.

⚠️ Windows ISOs are currently not supported, since they require special handling. Support is being tracked in [issue #2](https://github.com/retrixe/imprint/issues/2).
