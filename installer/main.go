// 注音·中英混打 單檔安裝程式：把 payload/ 裡的檔案解到暫存資料夾，再執行 install.ps1。
// 用 build.ps1 建置（會先把最新的檔案複製進 payload/）。
package main

import (
	"bufio"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
)

//go:embed all:payload
var payload embed.FS

func extract(dst string) error {
	return fs.WalkDir(payload, "payload", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel("payload", filepath.FromSlash(p))
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := payload.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}

func run() error {
	dir, err := os.MkdirTemp("", "bopomofo-mixed-setup-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := extract(dir); err != nil {
		return fmt.Errorf("解壓縮失敗：%w", err)
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass",
		"-File", filepath.Join(dir, "install.ps1"))
	// 不用解壓資料夾當工作目錄：安裝時啟動的程式會繼承它而鎖住，事後刪不掉
	cmd.Dir = os.TempDir()
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func main() {
	exec.Command("cmd", "/c", "chcp 65001 >nul").Run()
	fmt.Println("注音·中英混打 安裝程式")
	fmt.Println()
	code := 0
	if err := run(); err != nil {
		fmt.Println("安裝失敗：", err)
		code = 1
	}
	fmt.Println()
	fmt.Print("按 Enter 關閉視窗…")
	bufio.NewReader(os.Stdin).ReadString('\n')
	os.Exit(code)
}
