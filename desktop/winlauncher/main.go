//go:build windows

package main

import (
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

//go:embed index.html
var embeddedHTML []byte

const (
	cfUnicodeText  = 13
	createNoWindow = 0x08000000
)

var (
	user32             = syscall.NewLazyDLL("user32.dll")
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	procOpenClipboard  = user32.NewProc("OpenClipboard")
	procCloseClipboard = user32.NewProc("CloseClipboard")
	procGetClipData    = user32.NewProc("GetClipboardData")
	procGlobalLock     = kernel32.NewProc("GlobalLock")
	procGlobalUnlock   = kernel32.NewProc("GlobalUnlock")
	unsafeNameRe       = regexp.MustCompile(`[\\/:*?"<>|\r\n]+`)
)

func readWindowsClipboardText() string {
	r, _, _ := procOpenClipboard.Call(0)
	if r == 0 {
		return ""
	}
	defer procCloseClipboard.Call()

	h, _, _ := procGetClipData.Call(cfUnicodeText)
	if h == 0 {
		return ""
	}
	ptr, _, _ := procGlobalLock.Call(h)
	if ptr == 0 {
		return ""
	}
	defer procGlobalUnlock.Call(h)

	// Read null-terminated UTF-16 string safely (cap at 2M UTF-16 units)
	var u16 []uint16
	const maxUnits = 2 * 1024 * 1024
	for i := 0; i < maxUnits; i++ {
		v := *(*uint16)(unsafe.Pointer(ptr + uintptr(i)*2))
		if v == 0 {
			break
		}
		u16 = append(u16, v)
	}
	return syscall.UTF16ToString(u16)
}

func resolveOutputDir() string {
	exePath, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exePath)
		lower := strings.ToLower(exeDir)
		// Installed under Program Files or LocalAppData\Programs -> use Pictures\MarkChip for easy access
		if !strings.Contains(lower, `\program files`) && !strings.Contains(lower, `\appdata\local\programs`) {
			cand := filepath.Join(exeDir, "output")
			if err := os.MkdirAll(cand, 0755); err == nil {
				probe := filepath.Join(cand, ".write_test")
				if f, err := os.Create(probe); err == nil {
					f.Close()
					_ = os.Remove(probe)
					return cand
				}
			}
		}
	}
	home, _ := os.UserHomeDir()
	cand := filepath.Join(home, "Pictures", "MarkChip")
	_ = os.MkdirAll(cand, 0755)
	return cand
}

func sanitizeFilename(name string) string {
	base := filepath.Base(strings.TrimSpace(name))
	base = unsafeNameRe.ReplaceAllString(base, "_")
	base = strings.Trim(base, " ._")
	if base == "" {
		base = "MarkChip_export.png"
	}
	ext := strings.ToLower(filepath.Ext(base))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".webp":
	default:
		base += ".png"
	}
	return base
}

func uniquePath(dir, name string) string {
	target := filepath.Join(dir, name)
	if _, err := os.Stat(target); os.IsNotExist(err) {
		return target
	}
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for i := 1; i < 1000; i++ {
		cand := filepath.Join(dir, fmt.Sprintf("%s_%d%s", stem, i, ext))
		if _, err := os.Stat(cand); os.IsNotExist(err) {
			return cand
		}
	}
	return filepath.Join(dir, fmt.Sprintf("%s_%d%s", stem, time.Now().Unix(), ext))
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func launchAppWindow(url string) {
	localApp := os.Getenv("LOCALAPPDATA")
	pf := os.Getenv("ProgramFiles")
	pf86 := os.Getenv("ProgramFiles(x86)")
	candidates := []string{
		filepath.Join(pf86, "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(pf, "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(pf, "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(pf86, "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(localApp, "Google", "Chrome", "Application", "chrome.exe"),
	}
	for _, bin := range candidates {
		if bin == "" {
			continue
		}
		if _, err := os.Stat(bin); err == nil {
			cmd := exec.Command(bin, "--app="+url, "--window-size=1360,880")
			cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
			if err := cmd.Start(); err == nil {
				return
			}
		}
	}
	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
	_ = cmd.Start()
}

func main() {
	portFlag := flag.Int("port", 0, "TCP port on 127.0.0.1 (0 = auto)")
	headless := flag.Bool("headless", false, "Run server without launching a browser window")
	flag.Parse()

	outputDir := resolveOutputDir()

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *portFlag))
	if err != nil {
		os.Exit(1)
	}
	addr := ln.Addr().(*net.TCPAddr)
	url := fmt.Sprintf("http://127.0.0.1:%d/", addr.Port)

	var lastPing atomic.Int64
	var sawPing atomic.Bool
	lastPing.Store(time.Now().UnixNano())

	shutdownCh := make(chan struct{}, 1)
	triggerShutdown := func() {
		select {
		case shutdownCh <- struct{}{}:
		default:
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(embeddedHTML)
	})

	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		lastPing.Store(time.Now().UnixNano())
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":             true,
			"app":            "MarkChip",
			"version":        2,
			"api_save_image": true,
			"output_dir":     outputDir,
		})
	})

	mux.HandleFunc("/api/clipboard", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":   true,
			"text": readWindowsClipboardText(),
		})
	})

	mux.HandleFunc("/api/save-image", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 64<<20)
		var req struct {
			Filename   string `json:"filename"`
			DataBase64 string `json:"data_base64"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json"})
			return
		}
		raw, err := base64.StdEncoding.DecodeString(req.DataBase64)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid base64"})
			return
		}
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		safeName := sanitizeFilename(req.Filename)
		outPath := uniquePath(outputDir, safeName)
		if err := os.WriteFile(outPath, raw, 0644); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": outPath})
	})

	mux.HandleFunc("/api/open-folder", func(w http.ResponseWriter, r *http.Request) {
		_ = os.MkdirAll(outputDir, 0755)
		cmd := exec.Command("explorer.exe", outputDir)
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
		_ = cmd.Start()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})

	mux.HandleFunc("/api/open-file", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Path string `json:"path"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Path) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid path"})
			return
		}
		absOut, _ := filepath.Abs(outputDir)
		absTarget, err := filepath.Abs(req.Path)
		if err != nil || !strings.HasPrefix(strings.ToLower(absTarget), strings.ToLower(absOut)+string(os.PathSeparator)) {
			writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "forbidden path"})
			return
		}
		cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", absTarget)
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
		_ = cmd.Start()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})

	mux.HandleFunc("/api/ping", func(w http.ResponseWriter, r *http.Request) {
		sawPing.Store(true)
		lastPing.Store(time.Now().UnixNano())
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})

	mux.HandleFunc("/api/bye", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		byeAt := time.Now().UnixNano()
		go func() {
			time.Sleep(1800 * time.Millisecond)
			if lastPing.Load() <= byeAt {
				triggerShutdown()
			}
		}()
	})

	srv := &http.Server{Handler: mux}

	// Idle watchdog: auto-exit cleanly when browser window closes (never leave orphan process)
	if !*headless {
		go func() {
			ticker := time.NewTicker(4 * time.Second)
			defer ticker.Stop()
			for range ticker.C {
				idle := time.Since(time.Unix(0, lastPing.Load()))
				if sawPing.Load() && idle > 14*time.Second {
					triggerShutdown()
					return
				}
				if !sawPing.Load() && idle > 90*time.Second {
					triggerShutdown()
					return
				}
			}
		}()
	}

	go func() {
		_ = srv.Serve(ln)
	}()

	if !*headless {
		launchAppWindow(url)
	} else {
		fmt.Println("READY", url)
	}

	<-shutdownCh
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
