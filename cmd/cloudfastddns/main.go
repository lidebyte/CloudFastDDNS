package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/xbajiu/CloudFastDDNS/internal/cfst"
	"github.com/xbajiu/CloudFastDDNS/internal/config"
	"github.com/xbajiu/CloudFastDDNS/internal/engine"
	"github.com/xbajiu/CloudFastDDNS/internal/web"
)

var (
	Version   = "dev"
	Commit    = "none"
	BuildDate = "unknown"
)

func defaultPort() int {
	if raw := strings.TrimSpace(os.Getenv("PORT")); raw != "" {
		if p, err := strconv.Atoi(raw); err == nil && p >= 1 && p <= 65535 {
			return p
		}
	}
	return 9909
}

func defaultHost() string {
	if h := strings.TrimSpace(os.Getenv("HOST")); h != "" {
		return h
	}
	return "0.0.0.0"
}

func main() {
	var (
		port        int
		host        string
		dataDirFlag string
		runOnce     bool
		initOnly    bool
		showVersion bool
	)

	flag.IntVar(&port, "port", defaultPort(), "Web 控制台监听端口")
	flag.StringVar(&host, "host", defaultHost(), "Web 控制台监听地址")
	flag.StringVar(&dataDirFlag, "data-dir", "", "配置、日志与 cfst 数据存储目录 (默认自动解析)")
	flag.BoolVar(&runOnce, "run-once", false, "执行一次优选与 DDNS 更新后直接退出")
	flag.BoolVar(&initOnly, "init-only", false, "仅初始化配置文件并下载 cfst 后退出")
	flag.BoolVar(&showVersion, "version", false, "显示版本信息")
	flag.Parse()

	if showVersion {
		fmt.Printf("CloudFastDDNS %s (%s/%s, commit=%s, built=%s)\n",
			Version, runtime.GOOS, runtime.GOARCH, Commit, BuildDate)
		return
	}

	dataDir := config.ResolveDataDir(dataDirFlag)
	if err := config.EnsureFiles(dataDir); err != nil {
		fmt.Fprintf(os.Stderr, "[错误] 初始化数据目录失败: %v\n", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if initOnly {
		cfg, _ := config.Load(config.ConfigPath(dataDir))
		if err := cfst.EnsureInstalled(ctx, dataDir, cfg.PROXY, func(msg string) {
			fmt.Println(msg)
		}); err != nil {
			fmt.Fprintf(os.Stderr, "[错误] 初始化 cfst 失败: %v\n", err)
			os.Exit(1)
		}
		return
	}

	eng := engine.NewEngine(ctx, dataDir, Version)
	if runOnce {
		if err := eng.RunOnce(ctx, "命令行单次执行"); err != nil {
			fmt.Fprintf(os.Stderr, "[错误] 执行失败: %v\n", err)
			os.Exit(1)
		}
		return
	}

	eng.StartScheduler(ctx)
	eng.InitOnStartupAsync()

	addr := net.JoinHostPort(host, strconv.Itoa(port))
	srv := &http.Server{
		Addr:              addr,
		Handler:           web.NewHandler(eng),
		ReadHeaderTimeout: 10 * time.Second,
	}

	fmt.Printf("[CloudFastDDNS] %s (%s/%s) 已启动\n", Version, runtime.GOOS, runtime.GOARCH)
	fmt.Printf("[CloudFastDDNS] Web 控制台: http://%s\n", displayAddr(host, port))
	fmt.Printf("[CloudFastDDNS] 数据与配置目录: %s\n", dataDir)

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		fmt.Println("[CloudFastDDNS] 收到退出信号，正在安全关闭...")
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintf(os.Stderr, "[错误] Web 服务启动失败: %v\n", err)
			os.Exit(1)
		}
	}
}

func displayAddr(host string, port int) string {
	if host == "" || host == "0.0.0.0" || host == "::" {
		return fmt.Sprintf("127.0.0.1:%d (或 http://<设备IP>:%d)", port, port)
	}
	return net.JoinHostPort(host, strconv.Itoa(port))
}
