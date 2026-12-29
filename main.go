package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/skip2/go-qrcode"
	"werewolf-on-lan/internal/hub"
)

//go:embed web/*
var webFS embed.FS

const defaultPort = "8088"

type serverInfo struct {
	RoomCode string   `json:"roomCode"`
	Port     string   `json:"port"`
	LANURL   string   `json:"lanUrl"`
	AllURLs  []string `json:"allUrls"`
}

func main() {
	gameHub := hub.NewHub()

	lanIPs := detectLANIPs()
	primaryIP := "127.0.0.1"
	if len(lanIPs) > 0 {
		primaryIP = lanIPs[0]
	}
	lanURL := fmt.Sprintf("http://%s:%s", primaryIP, defaultPort)
	allURLs := make([]string, 0, len(lanIPs))
	for _, ip := range lanIPs {
		allURLs = append(allURLs, fmt.Sprintf("http://%s:%s", ip, defaultPort))
	}
	if len(allURLs) == 0 {
		allURLs = append(allURLs, lanURL)
	}

	mux := http.NewServeMux()

	// WebSocket endpoint.
	mux.HandleFunc("/ws", gameHub.ServeWS)

	// Thông tin kết nối LAN & mã phòng.
	mux.HandleFunc("/api/info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(serverInfo{
			RoomCode: gameHub.RoomCode(),
			Port:     defaultPort,
			LANURL:   lanURL,
			AllURLs:  allURLs,
		})
	})

	// Tạo ảnh PNG mã QR cục bộ (zero-CDN, hoạt động offline hoàn toàn).
	mux.HandleFunc("/api/qr", func(w http.ResponseWriter, r *http.Request) {
		target := strings.TrimSpace(r.URL.Query().Get("url"))
		if target == "" {
			target = lanURL
		}
		png, err := qrcode.Encode(target, qrcode.Medium, 280)
		if err != nil {
			http.Error(w, "Không tạo được mã QR", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(png)
	})

	// Phục vụ static SPA từ //go:embed.
	subFS, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Fatalf("embed fs error: %v", err)
	}
	mux.Handle("/", http.FileServer(http.FS(subFS)))

	addr := ":" + defaultPort
	fmt.Println("==========================================")
	fmt.Println("  MA SÓI LAN — Werewolf on LAN (v1 M1)")
	fmt.Println("==========================================")
	fmt.Printf("  Mã phòng : %s\n", gameHub.RoomCode())
	fmt.Printf("  Host URL : http://localhost:%s\n", defaultPort)
	fmt.Printf("  LAN  URL : %s\n", lanURL)
	if len(allURLs) > 1 {
		fmt.Printf("  IP khác  : %s\n", strings.Join(allURLs[1:], ", "))
	}
	fmt.Println("==========================================")
	fmt.Println("Nhấn Ctrl+C để dừng server.")

	// Tự mở trình duyệt Host sau 400ms.
	go func() {
		time.Sleep(400 * time.Millisecond)
		openBrowser(fmt.Sprintf("http://localhost:%s", defaultPort))
	}()

	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}

// detectLANIPs trả về danh sách IPv4 nội bộ ưu tiên IP thật (bỏ loopback / link-local).
func detectLANIPs() []string {
	var preferred []string
	var others []string

	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}

	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		nameLower := strings.ToLower(iface.Name)
		isVirtual := strings.Contains(nameLower, "virtual") ||
			strings.Contains(nameLower, "vmware") ||
			strings.Contains(nameLower, "vethernet") ||
			strings.Contains(nameLower, "vbox") ||
			strings.Contains(nameLower, "wsl") ||
			strings.Contains(nameLower, "hyper-v")

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipNet.IP.To4()
			if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}
			if isVirtual {
				others = append(others, ip.String())
			} else {
				preferred = append(preferred, ip.String())
			}
		}
	}

	return append(preferred, others...)
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
