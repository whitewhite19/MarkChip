<div align="center">

# MarkChip · AI图坊

**零依赖单文件 · 100% 本地离线 · 专为 AI 对话与技术文档打造的高清手机长图 / 卡片生成器**

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Live Demo](https://img.shields.io/badge/Live%20Demo-在线体验-f59e0b.svg)](https://whitewhite19.github.io/MarkChip/)
[![Release](https://img.shields.io/github/v/release/whitewhite19/MarkChip?label=Download%20%2F%20APK%20%2F%20EXE&color=2563eb)](https://github.com/whitewhite19/MarkChip/releases/latest)
[![Zero Dependencies](https://img.shields.io/badge/Dependencies-0%20(Single%20HTML)-10b981.svg)](index.html)
[![Offline First](https://img.shields.io/badge/Privacy-100%25%20Offline-6366f1.svg)](#)
[![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Android%20%7C%20macOS%20%7C%20Web%20PWA-slate.svg)](#快速开始)

[🌐 在线体验 / PWA 安装](https://whitewhite19.github.io/MarkChip/) · [⬇️ 下载 Windows EXE / Android APK](https://github.com/whitewhite19/MarkChip/releases/latest) · [中文文档](README.md) · [English](README_EN.md)

</div>

---

### 为什么做 MarkChip？

日常把 **ChatGPT / Claude / DeepSeek / Gemini / Cursor** 等各类 AI 对话或编程助手的长篇回复发给同事或存手机看时，经常遇到一堆糟心事：
- 直接复制带满屏 `**`、`#`、`---` 和一堆 `Executed / Analyzed / Edited` 英文工具执行日志；
- 普通 Markdown 转图工具要么依赖 Node / Playwright / CDN（内网用不了、有隐私风险），要么遇到**代码文件链接、数学公式、Mermaid 流程图、ASCII 框图、宽表格**直接排版崩坏或发微信被压缩变糊。

**MarkChip** 把整套引擎塞进了 **1 个 ~160KB 的纯 HTML 文件**里：不装 Node、不装 Python、不连任何外网 CDN，双击打开就能把 AI 回复秒变带 **Mermaid 矢量流程图/时序图、ASCII 框图/目录树、IDE 风格彩色文件芯片、矢量数学公式、Diff 变更对比、自适应卡片表格** 的高清手机长图，按 `Ctrl + Enter` 直接粘贴发微信 / 飞书。

---

### 效果预览

#### 1. 所见即所得桌面双栏（左侧贴入含日志的 AI 原文 → 右侧 0 延迟成图）

<p align="center">
  <img src="docs/assets/preview-ui.png" alt="MarkChip 桌面双栏实时预览" width="92%" />
</p>

#### 2. 手机高清长图实拍（纯净白纸 & 极客暗夜）

<table>
  <tr>
    <td align="center" width="50%">
      <strong>纯净白纸（默认推荐）</strong><br /><br />
      <img src="docs/assets/preview-mobile.png" alt="MarkChip 纯净白纸手机长图" width="340" />
    </td>
    <td align="center" width="50%">
      <strong>极客暗夜（深色护眼风）</strong><br /><br />
      <img src="docs/assets/preview-dark.png" alt="MarkChip 极客暗夜手机长图" width="340" />
    </td>
  </tr>
</table>

---

### 核心亮点

- **零依赖单文件 & 100% 离线隐私**：不引入任何第三方 JS/CSS/字体 CDN，单个 [`index.html`](index.html) 即可在任意现代浏览器（包括公司内网/涉密研发环境）离线运行，发给同事即可直接打开。
- **自动过滤 AI 工具执行日志**：一键清除从各类 AI 助手复制时夹带的 `Analyzed / Edited / Created / Executed / Exited with code` 等英文执行记录与 diff 行，并自动提取正文标题作为文件名。
- **IDE 风格彩色文件芯片与状态胶囊**：
  - 自动识别 **代码文件**（`.py` / `.js` / `.ts` / `.c` / `.go` / `.rs` / `.java`）、**硬件 RTL**（`.v` / `.sv` / `.vhd` / `.xdc`）、**系统二进制与证书**（`.dll` / `.sys` / `.cat` / `.cer`）、**配置文件**（`.json` / `.yaml` / `.toml` / `.inf`）、**办公与 PDF 文档**（`.docx` / `.xlsx` / `.pptx` / `.pdf` / `.md`）、**终端脚本**（`.sh` / `.bat` / `.ps1`）、**文件夹路径**、**CLI 命令** 与 **行号定位**（`L42-L98`），注入对应矢量 SVG 图标与语义色；
  - 括号平衡链接解析器，完美兼容带括号与空格的本地路径（如 `file:///.../demo%20(v2)/main.py#L10`），零路径泄露；
  - 表格中 `PASS` / `已通过` / `已达标` / `FAIL` 自动渲染为柔和绿/红状态胶囊。
- **纯原生离线 LaTeX → MathML 公式引擎**：
  - 支持行内公式 `$...$` / `\(...\)`、独立块级及**列表内/冒号后** `$$...$$` / `\[...\]`；
  - 支持分式、求和/积分上下标、`\left\lfloor ... \right\rfloor` 伸缩括号、`\begin{cases}` 分段函数与矩阵、`\mathbf` 递归加粗，以及手机端超宽公式自动等比防溢出；
  - 智能区分金额（如 `$100 到 $200`），绝不误判为公式。
- **专为手机阅读 & 微信防压糊优化**：
  - 内置 **8 套精选主题**（纯净白纸、温暖米纸、极客暗夜、极光紫蓝、落日暖橘、莫兰迪绿、深海午夜、极简印刷）；
  - 内置 **手机长图 (480px)**、**手机微信防糊分页**、**小红书 3:4**、**朋友圈 4:5**、**方形 1:1**、**平板/宽版长图**；
  - 手机窄屏下 4 列及以上或密集 3 列表格**自动转为结构化行卡片**，分页模式下超长表格保留表头拆页、超长有序列表延续编号拆页；
  - 超长图自动提示一键切换「微信防糊分页」。
- **内置纯原生离线 Mermaid 矢量图表引擎**：零外部依赖直接将 ` ```mermaid ` 渲染为高清矢量 SVG（支持 **流程图 `flowchart / graph` TD & LR** 含菱形/圆柱/子图与自动避障外绕连线、**时序图 `sequenceDiagram`**、**状态机图 `stateDiagram-v2`**、**饼图 `pie`**），明暗 8 套主题自动适配。
- **ASCII 架构画框 & 项目目录树专属保护**：自动识别 `┌─┐│└┘` / `+---+` 架构框图与 `├── └──` 目录树，禁止手机窄屏折行导致框线散架，超宽自动等比微缩并柔和着色框线。
- **全套 AI 进阶 Markdown 格式无损渲染**：
  - **Diff 代码变更对比块（` ```diff `）**：GitHub 风格红删绿增行着色 + `@@` 变更位置头；
  - **折叠详情块（`<details><summary>`）**：静态长图下自动展开为带三角标题栏的结构化卡片；
  - **脚注系统（`[^1]` / `[^1]: ...`）**：正文蓝色上标角标 + 文末自动归拢「参考注释」区；
  - **富文本微件**：支持 `==荧光高亮==`、`<kbd>Ctrl</kbd>` 立体键帽、表格内 `<br>` 真正换行、多级嵌套列表与任务清单；
  - **语法高亮与提示卡片**：支持 Python / JS / TS / C / C++ / Java / Go / Rust / JSON / YAML / Bash / SQL 及 Verilog / SystemVerilog / VHDL 等多语言高亮；自动识别 GitHub Alerts（`[!TIP]` / `[!WARNING]` 等）与中文「注意事项：」「小技巧：」引用块。

---

### 快速开始（全平台支持）

#### 方式一：直接下载安装包 / 手机 App（最省事，免装 Python）

前往右侧 [**Releases 最新版本**](https://github.com/whitewhite19/MarkChip/releases/latest) 按设备下载：
- **Windows 安装版**：`MarkChip-v*-win64-Setup.exe`（免管理员权限，自动创建桌面快捷方式与卸载入口）
- **Windows 绿色单文件**：`MarkChip-v*-win64.exe`（免安装、免 Python，双击秒开独立窗口，自动直存 `output/` 目录与剪贴板感应）
- **Android 手机离线 App**：`MarkChip-v*-android.apk`（**零联网权限** 100% 本地离线，支持一键存相册 `Pictures/MarkChip`、一键分享到微信/飞书，并支持在 DeepSeek / ChatGPT / Kimi 中把文字直接「分享到 MarkChip」出图）
- **跨平台便携包**：`MarkChip-v*-Portable.zip`（含单文件 `index.html` 与桌面脚本）

#### 方式二：在线网页版 / PWA 一键安装（Windows / macOS / iOS / Android 通用）

直接打开 [https://whitewhite19.github.io/MarkChip/](https://whitewhite19.github.io/MarkChip/)：
- 手机端自动切换为**编辑 / 预览全屏双标签界面**；
- 在 Chrome / Edge 中点击顶部 **「📲 安装应用」**（或 iOS Safari「添加到主屏幕」），即可离线装到桌面使用。

#### 方式三：源码单文件 / Python 桌面伴侣（macOS / Linux / 内网环境）

1. 只下载根目录的 [`index.html`](index.html)，用 **Edge / Chrome** 双击即可 100% 离线运行；
2. 如需本地直存 `output/` 与剪贴板变动感应，可运行内置纯标准库桌面服务（零 `pip` 依赖）：
   - **Windows**：双击 [`desktop/start_desktop.vbs`](desktop/start_desktop.vbs)（免 Python 独立窗口也可用 [`desktop/start_portable.vbs`](desktop/start_portable.vbs)）
   - **macOS / Linux**：
     ```bash
     python3 desktop/server.py
     ```

---

### 快捷键一览

| 快捷键 | 功能 |
| :--- | :--- |
| `Ctrl + Enter`（Mac `Cmd + Enter`） | 毫秒级复制高清 PNG 到剪贴板（直接 `Ctrl + V` 发微信 / 飞书） |
| `Ctrl + S`（Mac `Cmd + S`） | 保存高清长图或全套分页卡片（支持 PNG 无损 2x/3x、WebP 2x 高清压缩 / 1.5x 极小体积、JPG 及高级栏自定义画质） |
| 拖拽 `.md` / `.txt` 文件到左侧 | 自动导入文件内容并填入文件名 |

---

### 目录结构

```text
MarkChip/
├── index.html                  # 单文件核心应用（纯原生 HTML/CSS/JS，100% 离线，移动端自适应，也是 GitHub Pages 入口）
├── manifest.webmanifest        # PWA 离线安装清单
├── sw.js                       # PWA 离线缓存 Service Worker
├── desktop/
│   ├── winlauncher/            # Windows 零依赖 Go 原生启动器与 Inno Setup 安装包脚本
│   ├── server.py               # 可选跨平台桌面服务（纯 Python 标准库，零 pip 依赖）
│   ├── start_desktop.vbs       # Windows 桌面版启动器（无黑框）
│   ├── start_portable.vbs      # Windows 免 Python 独立窗口启动器
│   ├── start_desktop.bat       # Windows 命令行调试启动脚本
│   └── icon.ico                # 应用图标
├── android/                    # Android 离线原生 App 源码（零联网权限，Kotlin + WebViewAssetLoader）
├── .github/workflows/          # GitHub Actions 自动化编译发布流水线（Windows EXE/Setup + Android APK）
├── docs/assets/                # README 宣传预览图与 PWA 图标
├── LICENSE                     # MIT 开源协议
└── README.md / README_EN.md    # 中英双语说明文档
```

---

### 开源协议

本项目基于 [MIT License](LICENSE) 开源，欢迎自由使用、二次开发、提交 Issue 与 Pull Request。如果这个小工具帮到了你，欢迎点个 ⭐ Star！
