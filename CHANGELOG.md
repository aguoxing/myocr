# Changelog

All notable changes to MyOCR are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project adheres to [Semantic Versioning](https://semver.org/).

The English text is the release body and the update manifest's notes. Chinese translations live in `<!--zh-->…<!--/zh-->` blocks inside each version's section; the app's update dialog shows them to Chinese users and ignores them otherwise.

## [0.1.3] - 2026-12-01

### Changed

- Refreshed the bundled `ppocr_capi` engine. Its C exports are now guarded against C++ exceptions, so an allocation failure reports an error (`-7`/`-8`) instead of terminating the app; ONNX Runtime warnings stay off stderr; and the recognition dictionary can be read from the model's `character` metadata.

<!--zh-->
### 变更

- 更新随附的 `ppocr_capi` 引擎。其 C 接口新增异常保护：内存分配失败时返回错误码（`-7`/`-8`），不再直接终止应用；ONNX Runtime 的警告不再输出到 stderr；并支持从模型的 `character` 元数据读取识别字典。
<!--/zh-->

## [0.1.2] - 2026-11-28

### Added

- The image preview is now centered in its pane and can be zoomed: a floating zoom pill (zoom out / percentage / zoom in), drag to pan when zoomed in, and double-click to toggle between fit and actual size.
- Recognition time is shown in seconds once it passes one second (previously always in ms).

### Fixed

- A left click on the tray icon now restores the main window; before, it did nothing after the window had been closed to the tray.

<!--zh-->
### 新增

- 图片预览居中显示并支持缩放：悬浮缩放条（缩小 / 百分比 / 放大），放大后可拖动平移，双击在适应窗口与实际大小之间切换。
- 识别耗时超过一秒后改用秒显示（此前始终显示毫秒）。

### 修复

- 托盘图标左键单击现在可以恢复主窗口；此前窗口关闭到托盘后单击无反应。
<!--/zh-->

## [0.1.1] - 2026-11-28

### Added

- The bundled `ppocr_capi.dll` now carries a version resource.
- Larger model profiles and preprocessing models are published separately on the [models-v1](https://github.com/aguoxing/myocr/releases/tag/models-v1) release, keeping app updates small.

### Fixed

- The engine status no longer stays at "Loading models…" after switching to another profile.

<!--zh-->
### 新增

- 随附的 `ppocr_capi.dll` 现在带有版本信息。
- 更大的模型配置与预处理模型改为发布在单独的 [models-v1](https://github.com/aguoxing/myocr/releases/tag/models-v1) Release，保持更新包小巧。

### 修复

- 切换 OCR 模型配置后，引擎状态不再停留在“正在加载模型…”。
<!--/zh-->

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

<!--zh-->
### 新增

- 首个版本：基于 PP-OCR 的离线单图与批量识别
- 支持拖拽、打开、粘贴与截图输入
- 段落 / 逐行排版模式；复制与 TXT / Markdown / JSON 导出
- 可选的文档方向、文本行方向与 UVDoc 去扭曲模块
- 中英文界面，浅色 / 深色主题
- 托盘图标，支持关闭到托盘与开机启动
- 可选本地 HTTP 接口
- 基于 GitHub Releases 的签名自动更新，支持自定义镜像
<!--/zh-->