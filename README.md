# amphetamine

Keep your Mac awake by nudging the mouse cursor at a configurable interval.

## Requirements

`amphetamine` is a macOS-only tool: there is no Linux or Windows build, and
the code relies on Apple's `ApplicationServices` framework.

- macOS (the code uses `ApplicationServices` through CGO)
- Accessibility permission for the process that launches the daemon (macOS
  prompts for it on first use)

## Install

Download the universal binary from the
[latest release](https://github.com/mauserkar/amphetamine/releases/latest):

```sh
curl -L -o amphetamine \
  https://github.com/mauserkar/amphetamine/releases/latest/download/amphetamine
chmod +x amphetamine
xattr -d com.apple.quarantine amphetamine 2>/dev/null || true
sudo mv amphetamine /usr/local/bin/
```

To download a specific version, use the tag name in the URL:

```sh
curl -L -o amphetamine \
  https://github.com/mauserkar/amphetamine/releases/download/1.1.3/amphetamine
```

## Usage

```sh
amphetamine          # start with the default interval (360s)
amphetamine 60       # start, moving the cursor every 60 seconds
amphetamine 2m       # start, moving the cursor every 2 minutes
amphetamine          # run again to stop it
amphetamine status   # show whether it is running
amphetamine --version # show the version
amphetamine --help   # full help
```

Intervals accept plain seconds (`90`) or Go durations (`90s`, `2m`, `1m30s`),
with a minimum of `1s`. The interval is only used when starting.

When started, the daemon is copied to the system temporary directory as
`amtop` so it shows up under that name in Activity Monitor. Its PID is stored
next to it in `amphetamine.pid`. Both files are removed when the daemon stops.

## Build from source

The project requires CGO and only builds on macOS:

```sh
git clone https://github.com/mauserkar/amphetamine.git
cd amphetamine

# Build for the current architecture into ./bin/amphetamine
make build

# Or build the universal (arm64 + amd64) binary plus the per-arch ones
make universal
```

Without `make`:

```sh
CGO_ENABLED=1 go build -trimpath \
  -ldflags="-s -w -X main.version=$(cat VERSION)" \
  -o bin/amphetamine ./cmd/amphetamine
```

Install it into `/usr/local/bin` with `make install` (may require `sudo`).

## Releases

The [`Release`](.github/workflows/release.yml) workflow builds the binaries
on every push and pull request. Pushing a tag like `1.0.0` publishes a

- `amphetamine` — universal binary (arm64 + amd64)
- `amphetamine-darwin-arm64` — Apple Silicon
- `amphetamine-darwin-amd64` — Intel
- `amphetamine_sha256.txt` — SHA-256 checksums
