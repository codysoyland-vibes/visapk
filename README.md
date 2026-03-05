# visapk

A terminal UI for browsing Alpine Linux APK repositories and packages.

![three-column browser: packages → files → file contents]

## Usage

```
visapk <repo-url-or-path>
```

**Remote repo:**
```
visapk https://dl-cdn.alpinelinux.org/alpine/edge/main/x86_64
```

**Local repo:**
```
visapk ./my-local-repo
```

## Interface

Three-column layout that reveals progressively as you navigate:

```
Repository: https://dl-cdn.alpinelinux.org/alpine/edge/main/x86_64
┌──────────────────┬────────────────────┬──────────────────────────────────┐
│                  │                    │                                  │
│  7zip-26.00-r0   │  .PKGINFO          │ pkgname = 7zip                   │
│▸ curl-8.12.1-r0  │▸ usr/bin/curl      │ pkgver = 8.12.1-r0               │
│  openssl-3.4.1   │  usr/lib/curl/     │ arch = x86_64                    │
│  zlib-1.3.1-r0   │  usr/share/doc/    │ size = 1245184                   │
│                  │                    │ builddate = 1741564800           │
│  5935/5935       │  4/4               │                                  │
├──────────────────┴────────────────────┴──────────────────────────────────┤
│ List packages: curl -sL https://.../APKINDEX.tar.gz | tar -Oxz APKINDEX  │
│ List files:    curl -sL https://.../curl-8.12.1-r0.apk | tar -tvz        │
│▸View file:     curl -sL https://.../curl-8.12.1-r0.apk | tar -Oxz .PKGINFO│
└───────────────────────────────────────────────────────────────────────────┘
```

Column 1 lists packages from the APKINDEX. Column 2 lists files within a selected APK with file sizes; directories can be entered and exited with `..`. Column 3 renders the selected file with type-aware formatting.

The command bar shows the equivalent shell commands for the current view. Press `enter` to copy a command to clipboard.

## Key Bindings

| Key | Action |
|-----|--------|
| `↑` / `k`, `↓` / `j` | Navigate within focused column |
| `←` / `h`, `→` / `l` | Switch focus between columns |
| `pgup` / `ctrl+u`, `pgdn` / `ctrl+d` | Page up / page down |
| `enter` | Open package / directory / file; copy command to clipboard |
| `esc` | Go back one level |
| `/` | Search/filter packages |
| `tab` | Toggle focus to command bar |
| `m` | Metadata view (auto-detected renderer) |
| `x` | Hexdump view |
| `t` | Raw text view |
| `q` / `ctrl+c` | Quit |

## File Renderers

visapk detects file types and renders them appropriately:

| Type | Detection | Rendering |
|------|-----------|-----------|
| `.PKGINFO` | filename | key = value with human-readable sizes and dates |
| X.509 certificates | `.pem`, `.crt`, PEM header | `openssl x509 -text` style output |
| JSON | `.json`, magic bytes | pretty-printed with indentation |
| Text | content sniff | plain text |
| Binary | fallback | xxd-style hex dump |

Toggle between metadata, hexdump, and raw text views with `m`, `x`, `t`.

## Install

```
go install github.com/codysoyland-vibes/visapk/cmd/visapk@latest
```

Or build from source:

```
git clone https://github.com/codysoyland-vibes/visapk
cd visapk
go build ./cmd/visapk
```

## Inspiration

Heavily inspired by [dag.dev](https://dag.dev), a web-based explorer for OCI registries and APK repositories by [@jonjohnsonjr](https://github.com/jonjohnsonjr).
