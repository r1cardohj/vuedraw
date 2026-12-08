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
- **Windows:** targets produce an NSIS `-setup.exe` installer on any host with `makensis` on `PATH`. The installer provides Start Menu and desktop shortcuts, an uninstaller, and per-user installation under `LOCALAPPDATA`. If NSIS is unavailable, the executable is kept and the installer is skipped with a note. On macOS, install NSIS with `brew install makensis`.

::: tip Missing NSIS on Windows?
If the release output says that the Windows installer was skipped because `makensis` is unavailable, rerun the release with automatic NSIS installation:

```bash
npm run release -- --install-nsis
```

This downloads a pinned, checksum-verified NSIS distribution into the application's `node_modules/.vuedraw/tools` cache when `makensis` is missing, then creates the Windows installer. Subsequent releases reuse the cached tool automatically, even without `--install-nsis`. Automatic download is available only on Windows hosts and does not change the system `PATH`.
:::

## Application configuration

Configure the released application's identity in `vuedraw.config.json`:

```json
{
  "window": {
    "title": "My App"
  },
  "release": {
    "name": "My App",
    "identifier": "com.example.my-app",
    "publisher": "Example",
    "version": "1.2.3",
    "copyright": "Copyright © Example",
    "icon": {
      "darwin": "build/icon.icns",
      "windows": "build/icon.ico"
    }
  }
}
```

- `name`: application and installer display name. Defaults to `window.title`, then the package name.
- `identifier`: macOS bundle identifier and Windows uninstall registry key. Defaults to an identifier derived from the package name.
- `publisher`: publisher shown in Windows installed-program metadata. Defaults to `name`.
- `version`: release version embedded in the macOS bundle and Windows installer and used in artifact filenames. Defaults to `version` from `package.json`.
- `copyright`: optional copyright notice for the macOS bundle and Windows installer.
- `icon.darwin`: path to a macOS `.icns` icon.
- `icon.windows`: path to a Windows `.ico` icon. It is embedded in executables produced by both `vuedraw build` and `vuedraw release`, and is also used by the window title bar, taskbar, installer, shortcuts, and installed-program entry. An application-provided `.syso` file in the main package takes precedence over generated executable resources.

Icon paths are resolved from the application directory. Applications use the VueDraw logo by default, so custom icons are optional. Icon files are packaged as provided; use the native formats shown above rather than PNG files.

The window title remains independent from the installer display name. New applications include a default `release.name` and `release.identifier` that can be changed before publishing.

### Override the version

Pass `--version` to set the version for one release without editing a file:

```bash
npm run release -- --version 1.2.3
# or combine it with cross-platform targets:
vuedraw release --platform darwin/arm64,windows/amd64 --version 1.2.3
```

The version precedence is `--version`, then `release.version`, then `package.json` `version`. For a Git tag such as `v1.2.3`, pass the version explicitly as `1.2.3`.
