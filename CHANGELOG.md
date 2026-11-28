# Changelog

All notable changes to MyOCR are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project adheres to [Semantic Versioning](https://semver.org/).

## [0.1.2] - 2026-11-28

### Added

- The image preview is now centered in its pane and can be zoomed: a floating zoom pill (zoom out / percentage / zoom in), drag to pan when zoomed in, and double-click to toggle between fit and actual size.
- Recognition time is shown in seconds once it passes one second (previously always in ms).

### Fixed

- A left click on the tray icon now restores the main window; before, it did nothing after the window had been closed to the tray.

## [0.1.1] - 2026-11-28

### Added

- The bundled `ppocr_capi.dll` now carries a version resource.
- Larger model profiles and preprocessing models are published separately on the [models-v1](https://github.com/aguoxing/myocr/releases/tag/models-v1) release, keeping app updates small.

### Fixed

- The engine status no longer stays at "Loading models…" after switching to another profile.

## [0.1.0] - 2026-11-28

### Added

- Initial release: offline single-image and batch OCR with PP-OCR models
- Drag & drop, open, paste and screenshot input
- Paragraph/line layout modes; copy and TXT / Markdown / JSON export
- Optional document orientation, text line orientation and UVDoc unwarping modules
- Chinese/English UI, light/dark themes
- Tray icon with close-to-tray and start-at-login
- Optional local HTTP API
- Signed auto-update over GitHub Releases with custom mirror support