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

1. Download the official Go distributions for all the supported platforms.
2. Choose one distribution tree (Linux x64) as the destination distribution
   tree.
3. Move all `pkg/tool/$GOOS_$GOARCH/` directories from each of the supported
   platforms' Go distributions to the destination distribution's `pkg/tool/`
   directory.
4. Rename all `bin/*` binaries from each of the supported platforms' Go
   distributions to `bin/__*.$GOOS-$GOARCH` in the destination distribution. Move
   the `.exe` suffix to the end of name for the Windows binaries.
5. Compile the wrapper `go` and `gofmt` binaries to `bin/` in the destination
   distribution. These are jumpers that will execute the appropriate
   platform-specific sibling binary.
6. Add the `.exe` extension to the `bin/go` and `bin/gofmt` binaries.
7. Create the symlinks `bin/go` and `bin/gofmt` which point (relatively) to the `.exe`-appended real binaries. Windows' default ZIP extractor doesn't extract symlinks properly; it just creates text files.
