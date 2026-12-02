# MyOCR

[English](README.en.md) | 简体中文

MyOCR 是一个离线的图片文字识别（OCR）桌面应用：Go 编写，界面基于 [mygo](https://github.com/egoist/mygo) 原生 UI，识别引擎为 PP-OCR（默认 v6_tiny），通过 `ppocr_capi` 动态库调用，全程无需联网。识别完全在 CPU 上运行，无需 GPU 或 CUDA。

![MyOCR 识别界面](docs/screenshot-zh.png)

<p align="center">
  <img src="docs/screenshot-settings-zh.png" width="49%" alt="设置">
  <img src="docs/screenshot-about-zh.png" width="49%" alt="关于">
</p>

## 功能

- 识别：拖拽、打开、粘贴或截图，单图即时识别
- 批量：一次选择多张图片批量识别
- 布局：多栏/单栏，按段落或逐行输出
- 导出：一键复制，导出 TXT、Markdown、JSON
- 预处理：文档方向、文本行方向、UVDoc 去扭曲等可选模块
- 界面：中文/英文/跟随系统，浅色/深色主题
- HTTP 接口：可选开启本地 HTTP 服务（默认端口 1224），供其他程序调用识别
- 托盘：托盘图标与菜单（显示窗口、设置、检查更新、退出），关闭窗口时保持运行，开机时启动
- 自动更新：基于 GitHub Releases 的签名更新，支持自定义更新源镜像

## 运行环境

- Windows 10/11 x64
- Go 1.27 及以上
- 识别所需的 `ppocr_capi.dll` 与 `v6_tiny` 模型随仓库放在 `resources/native` 与 `resources/models`

## 开发

```sh
go build -o build/MyOCR.exe .
./build/MyOCR.exe
```

也可以直接 `go run .`。普通构建没有打包信息，自动更新处于禁用状态（设置 › 更新 中会提示“此版本未配置自动更新”），窗口版本号显示为 `dev`。

测试：

```sh
go test ./...
```

## HTTP 接口

在 设置 › HTTP 接口 中打开“启用 HTTP 接口”后，应用会在 `127.0.0.1` 上启动仅限本机访问的 HTTP 服务（默认端口 `1224`，修改端口后点“应用”生效）。接口形状与 [Umi-OCR](https://github.com/hiroi-sora/Umi-OCR) 的 HTTP API 一致。

### `POST /api/ocr`

请求体为 JSON：

```json
{
  "base64": "...",
  "options": { "format": "text", "layout": "multi_para" }
}
```

- `base64`：图片的 Base64，可带 `data:image/png;base64,` 前缀；请求体上限 64 MB。
- `format`：`text`（默认，按排版拼接的纯文本）或 `json`（逐行结果）。
- `layout`：省略时使用设置页当前的排版方式，可选值见下方表格。

`format` 为 `json` 时，`data` 是行数组，每行包含：

```json
{ "text": "识别文字", "score": 0.98, "box": [x, y, w, h] }
```

### `GET /api/ocr/get_options`

返回可用的 `format`、`layout` 列表和当前排版（`layout_current`）。

### 返回格式与错误码

所有响应都是 JSON（UTF-8）：

```json
{ "code": 100, "data": "...", "time": 0.123 }
```

`time` 为识别耗时（秒）。除请求方法错误返回 HTTP 405 外，业务错误也返回 HTTP 200，靠 `code` 区分：

| code | 含义 |
| --- | --- |
| 100 | 成功 |
| 800 | 缺少 `base64` |
| 801 | Base64 或图片解码失败 |
| 802 | 识别失败 |
| 803 | 参数错误（请求体不是 JSON、未知 `format`/`layout`、超过 64 MB） |

### 排版取值

| `layout` | 设置页中的名称 |
| --- | --- |
| `multi_para` | 多栏-按自然段换行（默认） |
| `multi_line` | 多栏-按行换行 |
| `multi_none` | 多栏-连续 |
| `single_para` | 单栏-按自然段换行 |
| `single_line` | 单栏-按行换行 |
| `single_none` | 单栏-连续 |
| `single_code` | 单栏-代码 |
| `none` | 不做处理 |

### 示例

```sh
# 纯文本
curl -s http://127.0.0.1:1224/api/ocr \
  -H "Content-Type: application/json" \
  -d "{\"base64\":\"$(base64 -w0 sample.png)\",\"options\":{\"format\":\"text\"}}"

# 逐行 JSON（含置信度与坐标）
curl -s http://127.0.0.1:1224/api/ocr \
  -H "Content-Type: application/json" \
  -d "{\"base64\":\"$(base64 -w0 sample.png)\",\"options\":{\"format\":\"json\",\"layout\":\"multi_line\"}}"

# 查询可用选项
curl -s http://127.0.0.1:1224/api/ocr/get_options
```

PowerShell：

```powershell
$body = @{ base64 = [Convert]::ToBase64String([IO.File]::ReadAllBytes("sample.png")); options = @{ format = "text" } } | ConvertTo-Json
Invoke-RestMethod -Method Post -Uri http://127.0.0.1:1224/api/ocr -ContentType application/json -Body $body
```

## 打包发布

版本号在 `mygo.config.ts` 中维护，用 mygo 工具链打包：

```sh
go tool mygo build -skip-installer
```

产物在 `build/windows-amd64/`（windows 安装包默认还需要 NSIS，`-skip-installer` 可跳过）。

### 签名与自动更新

自动更新由 `mygo.Updater` 完成：发布包用 Ed25519 私钥签名，应用内置对应公钥校验。

1. 首次需要生成签名密钥（只需一次）：

   ```sh
   go tool mygo keygen
   ```

   密钥写在 `%APPDATA%\mygo\update-keys\mygo-update.key`（私钥）和 `mygo-update.pub`（公钥）。公钥已填入 `mygo.config.ts` 的 `updates.publicKey`。私钥务必离线备份，且不要提交到仓库——丢失后已安装的版本将无法再收到更新。

2. 带更新包的构建：

   ```sh
   MYGO_UPDATER_PRIVATE_KEY="$(cat "$APPDATA/mygo/update-keys/mygo-update.key")" \
     go tool mygo build -skip-installer
   ```

   除安装包外还会生成 `myocr-<版本>-windows-amd64.tar.gz` 和 `update-windows-amd64.json`。

3. 把上述更新文件上传到 GitHub Release（仓库 `aguoxing/myocr`）。应用默认从 `releases/latest/download/` 读取更新清单，因此发布新版本后，旧版本会在下次检查时发现它。

4. 如果发布到自己的服务器（例如国内镜像），把同样结构的目录放到一个 HTTPS 地址下，在 设置 › 更新 › 更新源 中填写该地址即可；留空则使用 GitHub Releases。

## 模型

应用自带 `v6_tiny` 模型（约 6 MB），随安装包和自动更新包分发，开箱即用。

体积更大的其他模型配置（`v5_mobile`、`v5_server`、`v6_medium`、`v6_small`）与预处理模型（`opt`：文档方向、去扭曲、文本行方向）不打进安装包和自动更新包，而是单独发布在 [models-v1](https://github.com/aguoxing/myocr/releases/tag/models-v1) Release 中按需下载：

| 包 | 内容 | 大小 |
| --- | --- | --- |
| `myocr-models-v5_mobile.zip` | v5_mobile | 约 21 MB |
| `myocr-models-v5_server.zip` | v5_server | 约 165 MB |
| `myocr-models-v6_medium.zip` | v6_medium | 约 133 MB |
| `myocr-models-v6_small.zip` | v6_small | 约 30 MB |
| `myocr-models-opt.zip` | 预处理模型 | 约 45 MB |

解压到安装目录的 `models\` 下（得到 `models\v5_server\det\...` 这样的结构），然后在 设置 › OCR 引擎 › 模型配置 中选择即可。模型也可以放在任意目录，在 设置 › OCR 引擎 › 模型文件夹 中指向它：安装目录之外的模型在自动更新时不受影响，放在安装目录 `models\` 下的自定义配置也不会被自动更新删除。

模型来自 [PaddleOCR](https://github.com/PaddlePaddle/PaddleOCR)，遵循其 Apache-2.0 许可。

## GPU 加速（可选）

自带的 `ppocr_capi` 是 CPU 版本，识别完全在本机 CPU 上完成，无需 GPU 或 CUDA。如果自行替换为启用了 DirectML 的 GPU 版本（同目录需放置 1.15 或更新的 `DirectML.dll`），可以在 设置 › OCR 引擎 › 计算方式 中选择：

- 自动：有可用的 GPU 时用 GPU，否则回退到 CPU；
- CPU：始终用 CPU；
- GPU：强制用 GPU，不可用时引擎启动失败并显示原因。

设置页会在计算方式下方显示检测到的 GPU 名称，或“没有可用的 GPU”。`v6_tiny` 这类小模型在 GPU 上反而更慢，因此无论选择“自动”还是“GPU”都会固定走 CPU；换成 medium/small 等更大模型才会用到 GPU。预处理模块（文档方向、去扭曲、文本行方向）始终在 CPU 上运行。

## 配置

- `%APPDATA%\MyOCR\settings.json`：语言、外观、识别参数、托盘与更新设置
- `%APPDATA%\MyOCR\window-state.json`：窗口大小与位置

## 目录结构

```
main.go                 入口，嵌入应用图标
mygo.config.ts          mygo 构建配置：版本、更新发布源、公钥
internal/app            窗口、页面、设置、托盘、自动更新
internal/ocr            ppocr_capi 动态绑定与模型管理
internal/api            本地 HTTP 接口
internal/capture        截图
internal/export         TXT / Markdown / JSON 导出
internal/imageio        图片读写
internal/layout         文本排版重组
internal/i18n           中英文文案
resources               图标、native 动态库、模型（默认 v6_tiny）
```

## 许可

[MIT](LICENSE)。随附的 OCR 模型来自 PaddleOCR，遵循 Apache-2.0。
