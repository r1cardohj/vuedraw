# Release

Build standalone applications and platform installers with the VueDraw CLI.

## Current platform

Build and package the application for the machine running the command:

```bash
npm run release
# equivalent to:
vuedraw release
```

The production build embeds the application bundle in a standalone executable. Artifacts are grouped by target under `dist/release/<os>-<arch>`.

## Cross-platform targets

Pass a comma-separated `--platform` list to cross-compile one or more targets with `CGO_ENABLED=0`:

```bash
npm run release -- --platform darwin/arm64,darwin/amd64,windows/amd64,windows/arm64
```

Supported targets:

- `darwin/arm64`
- `darwin/amd64`
- `windows/amd64`
- `windows/arm64`

Every target contains a standalone executable. Platform-specific packaging follows the available host tools:

- **macOS:** targets produce a `.app` on every host. A compressed `.dmg` with an Applications shortcut is produced only on macOS; other hosts print a note and skip the disk image.
- **Windows:** targets produce an NSIS `-setup.exe` installer on any host with `makensis` on `PATH`. The installer provides Start Menu and desktop shortcuts, an uninstaller, and per-user installation under `LOCALAPPDATA`. If NSIS is unavailable, the executable is kept and the installer is skipped with a note. On macOS, install it with `brew install makensis`; on Windows, install [NSIS](https://nsis.sourceforge.io/).

## Installer metadata

The product name defaults to `window.title`. Override installer metadata in `vuedraw.config.json`:

```json
{
  "release": {
    "name": "My App",
    "identifier": "com.example.my-app",
    "publisher": "Example"
  }
}
```

- `name`: application and installer display name.
- `identifier`: macOS bundle identifier and Windows uninstall registry key.
- `publisher`: publisher shown in Windows installed-program metadata.
