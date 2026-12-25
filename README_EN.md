<div align="center">

# MarkChip

**Zero-Dependency Single-File · 100% Offline · AI Chat & Technical Markdown to Crisp Mobile Long Images / Cards**

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Live Demo](https://img.shields.io/badge/Live%20Demo-Try%20Online-f59e0b.svg)](https://whitewhite19.github.io/MarkChip/)
[![Release](https://img.shields.io/github/v/release/whitewhite19/MarkChip?label=Download%20EXE%20%2F%20APK&color=2563eb)](https://github.com/whitewhite19/MarkChip/releases/latest)
[![Zero Dependencies](https://img.shields.io/badge/Dependencies-0%20(Single%20HTML)-10b981.svg)](index.html)
[![Offline First](https://img.shields.io/badge/Privacy-100%25%20Offline-6366f1.svg)](#)
[![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Android%20%7C%20macOS%20%7C%20Web%20PWA-slate.svg)](#quick-start)

[🌐 Try Online / Install PWA](https://whitewhite19.github.io/MarkChip/) · [⬇️ Download Windows EXE / Android APK](https://github.com/whitewhite19/MarkChip/releases/latest) · [中文文档](README.md) · [English](README_EN.md)

</div>

---

### Why MarkChip?

Sharing long technical answers from **ChatGPT, Claude, DeepSeek, Gemini, or Cursor** on mobile chat apps (WeChat, Feishu, Slack, Telegram) is often painful:
- Copying directly brings noisy raw Markdown symbols and verbose AI agent tool logs (`Analyzed / Edited / Executed ...`).
- Existing Markdown-to-card tools either require heavy Node/Playwright stacks and external CDNs (unusable in air-gapped or enterprise intranets), or break on **file path links, LaTeX math, Mermaid diagrams, ASCII boxes, and dense comparison tables**.

**MarkChip** packs the entire pipeline into **one ~160 KB standalone HTML file** — zero npm packages, zero CDN calls, zero backend required. Double-click `index.html`, paste any AI reply, and press `Ctrl + Enter` to copy a razor-sharp mobile long image featuring **offline Mermaid diagrams, ASCII box/tree preservation, IDE file chips, MathML formulas, Diff blocks, and adaptive table cards**.

---

### Showcase

#### Live Side-by-Side Workspace (Paste raw AI text on the left → Instant WYSIWYG card on the right)

<p align="center">
  <img src="docs/assets/preview-ui.png" alt="MarkChip Workspace UI" width="92%" />
</p>

#### Mobile Long-Image Output (Clean Paper & Geek Dark)

<table>
  <tr>
    <td align="center" width="50%">
      <strong>Clean Paper</strong><br /><br />
      <img src="docs/assets/preview-mobile.png" alt="MarkChip Light Mobile Export" width="340" />
    </td>
    <td align="center" width="50%">
      <strong>Geek Dark</strong><br /><br />
      <img src="docs/assets/preview-dark.png" alt="MarkChip Dark Mobile Export" width="340" />
    </td>
  </tr>
</table>

---

### Key Features

- **Zero-Dependency Single HTML (100% Offline)**: Built entirely with vanilla HTML/CSS/JS — custom Markdown parser, native LaTeX-to-MathML renderer, syntax highlighter, inline SVG icon set, and `SVG foreignObject → High-DPI Canvas` exporter. Safe for confidential R&D and offline intranets.
- **AI Agent Log Cleaner**: Automatically strips `Analyzed / Edited / Created / Executed / Exited with code` tool-call noise when copying entire replies from coding agents.
- **IDE-Style File, Path, Command & Line Chips**:
  - Recognizes source code (`.py`, `.js`, `.ts`, `.c`, `.go`, `.rs`, `.java`), HDL/RTL (`.v`, `.sv`, `.vhd`, `.xdc`), binaries & certs (`.dll`, `.sys`, `.cat`, `.cer`), configs (`.json`, `.yaml`, `.toml`, `.inf`), SQL/web files, office & PDF docs (`.docx`, `.xlsx`, `.pptx`, `.pdf`, `.md`), shell scripts, folder paths, CLI commands, and line ranges (`L42-L98`) with dedicated vector SVG icons and semantic colors.
  - Balanced-parenthesis link parser handles tricky local file URLs containing spaces and nested parentheses (e.g. `file:///.../demo%20(v2)/main.py#L10`) without leaking paths.
  - Automatically styles `PASS` / `FAIL` status cells in tables as clean green/red pills.
- **Offline LaTeX → Native MathML Engine**:
  - Supports inline `$...$` / `\(...\)` and display `$$...$$` / `\[...\]` formulas — including formulas nested inside lists or after colons.
  - Handles fractions, summations, stretchy delimiters (`\left\lfloor ... \right\rfloor`), `\begin{cases}` / matrices, `\mathbf`, auto-scaling for wide formulas on mobile screens, and currency-safe parsing (won't corrupt `$100 to $200`).
- **Mobile-First Layouts & Anti-Compression Pagination**:
  - 8 curated themes (Clean, Warm Paper, Geek Dark, Aurora, Sunset, Morandi Sage, Midnight Ocean, Minimal Print).
  - Multiple aspect ratios: Mobile Long (480px), Anti-Blur Mobile Paginated, 3:4, 4:5, 1:1, Tablet, Desktop.
  - Dense 3+ column tables automatically transform into aligned vertical key-value cards on narrow screens; paginated mode splits long tables (repeating headers) and ordered lists (preserving numbering) cleanly.
- **Pure-JS Offline Mermaid Vector Renderer**: Renders ` ```mermaid ` blocks straight into crisp themed SVG with zero external libraries — supports **Flowcharts (`flowchart / graph` TD & LR)** with obstacle-avoiding curved detour edges, **Sequence Diagrams**, **State Diagrams**, and **Pie Charts**.
- **ASCII Box Diagrams & Directory Tree Protection**: Auto-detects box-drawing diagrams (`┌─┐│└┘`, `+---+`) and directory trees (`├── └──`), prevents line-wrapping corruption, applies subtle box-line tinting, and auto-scales wide diagrams cleanly to mobile widths.
- **Full AI Output Formatting Suite**:
  - **`diff` Code Blocks**: GitHub-style green additions, red deletions, and hunk headers.
  - **`<details><summary>` Cards**: Automatically rendered as clean expanded cards in static image exports.
  - **Footnotes (`[^1]`)**: Inline superscript markers with an automatically assembled footnotes section at the bottom.
  - **Rich Inline Extras**: `==highlight==`, `<kbd>Key</kbd>` caps, real `<br>` line breaks inside Markdown tables, task checklists, nested lists, GitHub Alerts (`[!TIP]`, `[!WARNING]`), and built-in syntax highlighting for mainstream languages as well as Verilog/SystemVerilog/VHDL.

---

### Quick Start (Windows / Android / Web PWA / Portable)

#### Option 1: Prebuilt Installers & Mobile App (GitHub Releases)
Download from [**Latest Releases**](https://github.com/whitewhite19/MarkChip/releases/latest):
- **Windows Installer**: `MarkChip-v*-win64-Setup.exe` (no admin rights required, desktop shortcut & uninstaller included)
- **Windows Portable Single-EXE**: `MarkChip-v*-win64.exe` (zero Python needed, instant startup, direct save to `output/` & clipboard watcher)
- **Android Offline App**: `MarkChip-v*-android.apk` (**zero `INTERNET` permission**, saves directly to Gallery `Pictures/MarkChip`, 1-tap system Share Sheet, and receives shared text from ChatGPT / DeepSeek / browsers)
- **Cross-Platform Portable ZIP**: `MarkChip-v*-Portable.zip`

#### Option 2: Online Web App & Offline PWA Install
Open [https://whitewhite19.github.io/MarkChip/](https://whitewhite19.github.io/MarkChip/) on desktop or mobile and tap **"Install App"** (or "Add to Home Screen" on iOS Safari) for offline standalone usage.

#### Option 3: Single HTML File / Optional Python Companion
Download [`index.html`](index.html) and open directly in **Chrome / Edge**, or run the zero-dependency Python 3 companion:
- **Windows**: Double-click [`desktop/start_desktop.vbs`](desktop/start_desktop.vbs)
- **macOS / Linux**:
  ```bash
  python3 desktop/server.py
  ```

### Keyboard Shortcuts

- `Ctrl + Enter` (`Cmd + Enter`): Copy HD PNG image directly to clipboard
- `Ctrl + S` (`Cmd + S`): Export lossless PNG (`2x` / `3x`), text-optimized WebP (`2x` HD compressed / `1.5x` ultra-light), or JPEG with adjustable lossy quality slider
- Drag & drop `.md` / `.txt` files onto the editor to load instantly

---

### License

Released under the [MIT License](LICENSE). Stars ⭐ and PRs are welcome!
