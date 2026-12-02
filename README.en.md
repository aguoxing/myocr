# MyOCR

English | [简体中文](README.md)

MyOCR is an offline OCR desktop app for images, written in Go. The UI is built with the native [mygo](https://github.com/egoist/mygo) toolkit, and recognition runs on PP-OCR (v6_tiny by default) through the `ppocr_capi` dynamic library — no network required. Recognition is CPU-only: no GPU or CUDA needed.

![MyOCR recognition window](docs/screenshot-en.png)

<p align="center">
  <img src="docs/screenshot-settings-en.png" width="49%" alt="Settings">
  <img src="docs/screenshot-about-en.png" width="49%" alt="About">
</p>

## Features

- Recognize: drag & drop, open, paste or capture a screenshot; a single image is recognized right away
- Batch: recognize several images in one go
- Layout: multi-column or single-column, paragraph or line output
- Export: copy with one click, or export TXT, Markdown and JSON
- Preprocessing: optional document orientation, text line orientation and UVDoc unwarping
- Interface: Chinese / English / follow system, light and dark themes
- HTTP API: optional local HTTP server (port 1224 by default) for other programs to call
- Tray: tray icon and menu (show window, settings, check for updates, quit); keeps running when the window is closed; start at login
- Auto-update: signed updates over GitHub Releases, with support for a custom update mirror

## Requirements

- Windows 10/11 x64
- Go 1.27 or newer
- The `ppocr_capi.dll` and `v6_tiny` model needed for recognition ship with the repository under `resources/native` and `resources/models`

## Development

```sh
go build -o build/MyOCR.exe .
./build/MyOCR.exe
```

Or simply `go run .`. A plain build carries no packaging information, so auto-update is disabled (Settings › Updates shows "This build is not configured for updates") and the window version reads `dev`.

Tests:

```sh
go test ./...
```

## HTTP API

Turn on **Serve the HTTP API** in Settings › HTTP API and the app serves OCR on `127.0.0.1` only (port `1224` by default; change the port and click **Apply**). The endpoints follow [Umi-OCR](https://github.com/hiroi-sora/Umi-OCR)'s HTTP API.

### `POST /api/ocr`

The request body is JSON:

```json
{
  "base64": "...",
  "options": { "format": "text", "layout": "multi_para" }
}
```

- `base64`: the image, optionally with a `data:image/png;base64,` prefix. The body is capped at 64 MB.
- `format`: `text` (default; plain text joined by the layout) or `json` (per-line results).
- `layout`: omit it to use the layout chosen in Settings; see the table below.

With `format: "json"`, `data` is an array of lines:

```json
{ "text": "recognized text", "score": 0.98, "box": [x, y, w, h] }
```

### `GET /api/ocr/get_options`

Returns the available `format` and `layout` values plus the current one (`layout_current`).

### Responses and error codes

Every response is JSON (UTF-8):

```json
{ "code": 100, "data": "...", "time": 0.123 }
```

`time` is the recognition time in seconds. Except for a wrong HTTP method (405), errors also return HTTP 200 and are told apart by `code`:

| code | Meaning |
| --- | --- |
| 100 | Success |
| 800 | `base64` is missing |
| 801 | Base64 or image decoding failed |
| 802 | Recognition failed |
| 803 | Bad request (body is not JSON, unknown `format`/`layout`, or over 64 MB) |

### Layout values

| `layout` | Name in Settings |
| --- | --- |
| `multi_para` | Multi-column, paragraphs (default) |
| `multi_line` | Multi-column, lines |
| `multi_none` | Multi-column, continuous |
| `single_para` | Single column, paragraphs |
| `single_line` | Single column, lines |
| `single_none` | Single column, continuous |
| `single_code` | Single column, code |
| `none` | No layout |

### Examples

```sh
# Plain text
curl -s http://127.0.0.1:1224/api/ocr \
  -H "Content-Type: application/json" \
  -d "{\"base64\":\"$(base64 -w0 sample.png)\",\"options\":{\"format\":\"text\"}}"

# Per-line JSON with scores and boxes
curl -s http://127.0.0.1:1224/api/ocr \
  -H "Content-Type: application/json" \
  -d "{\"base64\":\"$(base64 -w0 sample.png)\",\"options\":{\"format\":\"json\",\"layout\":\"multi_line\"}}"

# What the server accepts
curl -s http://127.0.0.1:1224/api/ocr/get_options
```

PowerShell:

```powershell
$body = @{ base64 = [Convert]::ToBase64String([IO.File]::ReadAllBytes("sample.png")); options = @{ format = "text" } } | ConvertTo-Json
Invoke-RestMethod -Method Post -Uri http://127.0.0.1:1224/api/ocr -ContentType application/json -Body $body
```

## Building a release

The version lives in `mygo.config.ts`; package with the mygo toolchain:

```sh
go tool mygo build -skip-installer
```

Artifacts go to `build/windows-amd64/` (a Windows installer would need NSIS; `-skip-installer` skips it).

### Signing and auto-update

Auto-update is handled by `mygo.Updater`: release packages are signed with an Ed25519 key and verified with the public key built into the app.

1. Generate the signing key once:

   ```sh
   go tool mygo keygen
   ```

   The key is written to `%APPDATA%\mygo\update-keys\mygo-update.key` (private) and `mygo-update.pub` (public). The public key is already set in `mygo.config.ts` (`updates.publicKey`). Back up the private key offline and never commit it — without it, installed copies can no longer receive updates.

2. Build with update packages:

   ```sh
   MYGO_UPDATER_PRIVATE_KEY="$(cat "$APPDATA/mygo/update-keys/mygo-update.key")" \
     go tool mygo build -skip-installer
   ```

   Besides the installer, this writes `myocr-<version>-windows-amd64.tar.gz` and `update-windows-amd64.json`.

3. Upload the update files to the GitHub Release (`aguoxing/myocr`). The app reads the manifest from `releases/latest/download/` by default, so installed copies find the new version on their next check.

4. To publish elsewhere (for example a mirror in mainland China), host the same directory layout over HTTPS and set the address in Settings › Updates › Update source; leave it empty to use GitHub Releases.

## Models

The app bundles the `v6_tiny` model (~6 MB) in the installer and the auto-update payload, so it works out of the box.

Larger profiles (`v5_mobile`, `v5_server`, `v6_medium`, `v6_small`) and the preprocessing models (`opt`: document orientation, unwarping, text line orientation) are not bundled; they are published on demand in the [models-v1](https://github.com/aguoxing/myocr/releases/tag/models-v1) Release:

| Package | Contents | Size |
| --- | --- | --- |
| `myocr-models-v5_mobile.zip` | v5_mobile | ~21 MB |
| `myocr-models-v5_server.zip` | v5_server | ~165 MB |
| `myocr-models-v6_medium.zip` | v6_medium | ~133 MB |
| `myocr-models-v6_small.zip` | v6_small | ~30 MB |
| `myocr-models-opt.zip` | preprocessing models | ~45 MB |

Unzip into the install directory's `models\` folder (giving `models\v5_server\det\...` and so on), then pick it in Settings › OCR Engine › Model profile. Models can also live anywhere: point Settings › OCR Engine › Model folder at them. Models outside the install directory are untouched by updates, and custom profiles under the install directory's `models\` are preserved too.

Models come from [PaddleOCR](https://github.com/PaddlePaddle/PaddleOCR) and are used under its Apache-2.0 license.

## Configuration

- `%APPDATA%\MyOCR\settings.json`: language, appearance, recognition options, tray and update settings
- `%APPDATA%\MyOCR\window-state.json`: window size and position

## Project layout

```
main.go                 entry point, embeds the app icon
mygo.config.ts          mygo build config: version, update source, public key
internal/app            window, pages, settings, tray, auto-update
internal/ocr            ppocr_capi dynamic binding and model management
internal/api            local HTTP API
internal/capture        screenshots
internal/export         TXT / Markdown / JSON export
internal/imageio        image reading
internal/layout         text layout reconstruction
internal/i18n           Chinese and English strings
resources               icons, native library, models (default v6_tiny)
```

## License

[MIT](LICENSE). The bundled OCR models are from PaddleOCR and remain under Apache-2.0.