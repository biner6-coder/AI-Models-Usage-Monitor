package main

import (
	"compress/gzip"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	fmt.Println("[1/5] Generating transparent icons and Windows PE resources...")
	run("go", "run", "./tools/genassets")

	if err := os.MkdirAll("build", 0755); err != nil {
		panic(err)
	}
	if err := os.MkdirAll(filepath.Join("cmd", "installer", "payload"), 0755); err != nil {
		panic(err)
	}

	fmt.Println("[2/5] Building lightweight native Windows main executable (AIModelsUsageMonitor.exe)...")
	appExe := filepath.Join("build", "AIModelsUsageMonitor.exe")
	run("go", "build", "-trimpath", "-ldflags=-H=windowsgui -s -w", "-o", appExe, "./cmd/app")

	fmt.Println("[3/5] Building native Windows uninstaller (unins000.exe)...")
	uninsExe := filepath.Join("build", "unins000.exe")
	run("go", "build", "-trimpath", "-ldflags=-H=windowsgui -s -w", "-o", uninsExe, "./cmd/uninstaller")

	fmt.Println("[4/5] Compressing payloads for single-file installer...")
	gzipFile(appExe, filepath.Join("cmd", "installer", "payload", "AIModelsUsageMonitor.exe.gz"))
	gzipFile(uninsExe, filepath.Join("cmd", "installer", "payload", "unins000.exe.gz"))

	fmt.Println("[5/5] Building multi-language GUI setup installer (AI Models Usage Monitor_v0.3-windows-x64.exe)...")
	installerOut := "AI Models Usage Monitor_v0.3-windows-x64.exe"
	run("go", "build", "-trimpath", "-ldflags=-H=windowsgui -s -w", "-o", installerOut, "./cmd/installer")

	fi, err := os.Stat(installerOut)
	if err != nil {
		panic(err)
	}
	appFi, _ := os.Stat(appExe)
	fmt.Printf("\nBuild Complete!\n  App Binary : %s (%.2f MB)\n  Installer  : %s (%.2f MB)\n",
		appExe, float64(appFi.Size())/(1024*1024),
		installerOut, float64(fi.Size())/(1024*1024))
}

func run(name string, args ...string) {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		panic(err)
	}
}

func gzipFile(src, dst string) {
	in, err := os.ReadFile(src)
	if err != nil {
		panic(err)
	}
	f, err := os.Create(dst)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	gw, err := gzip.NewWriterLevel(f, gzip.BestCompression)
	if err != nil {
		panic(err)
	}
	if _, err := gw.Write(in); err != nil {
		panic(err)
	}
	if err := gw.Close(); err != nil {
		panic(err)
	}
}
