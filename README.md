# Go compiled as an APE

## Installation

```sh
rm -rf /usr/local/go
curl -fLO https://github.com/jcbhmr/go-ape/releases/download/v1.26.5/go.zip
unzip go.zip -d /usr/local/go
```

### Support platforms

- Windows x64 & ARM64
- Linux x64 & ARM64
- macOS x64 & ARM64
- OpenBSD x64 & ARM64
- FreeBSD x64 & ARM64
- NetBSD x64 & ARM64

## Usage

Use it like you would a normal Go installation.

## Development

```sh
go run ./internal/cmd/build [-reload]
```

```sh
./.out/go/bin/go[.exe] [...]
```