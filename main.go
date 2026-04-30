package main

import (
	"context"
	"flag"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

var helpFlag bool
var proxyMode bool

var (
	port             = "8080"
	domain           = "localhost:8080"
	proto            = "https"
	redisAddr        = "localhost:6379"
	redisPassword    = ""
	createToken      = ""
	proxyBind        = "127.0.0.1"
	proxyPort        = "8081"
	proxyClientToken = ""
	proxyUpstreamURL = "http://localhost:8080/short"
)

func init() {
	flag.BoolVar(&helpFlag, "h", false, "display help")
	flag.BoolVar(&proxyMode, "proxy", false, "run short URL creation proxy")

	flag.StringVar(&port, "port", port, "port to run the server on")
	flag.StringVar(&domain, "domain", domain, "domain of the server")
	flag.StringVar(&proto, "proto", proto, "protocol of the server")
	flag.StringVar(&redisAddr, "conn", redisAddr, "address of the redis server")
	flag.StringVar(&redisPassword, "password", redisPassword, "password of the redis server")
	flag.StringVar(&createToken, "create-token", createToken, "token required to create short URLs")
	flag.StringVar(&proxyBind, "proxy-bind", proxyBind, "bind address for short URL creation proxy")
	flag.StringVar(&proxyPort, "proxy-port", proxyPort, "port to run the short URL creation proxy on")
	flag.StringVar(&proxyClientToken, "proxy-client-token", proxyClientToken, "token required to call the short URL creation proxy")
	flag.StringVar(&proxyUpstreamURL, "proxy-upstream", proxyUpstreamURL, "upstream MyUrls short endpoint for proxy mode")
}

func main() {
	flag.Parse()
	if helpFlag {
		flag.Usage()
		os.Exit(0)
	}

	// 从环境变量中读取配置，且环境变量优先级高于命令行参数
	parseEnvirons()

	InitLogger()

	if proxyMode {
		runProxy()
		return
	}

	// init and check redis
	initRedisClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       0,
	})

	ctx := context.Background()
	rc := GetRedisClient()
	rs := rc.Ping(ctx)
	if rs.Err() != nil {
		logger.Fatalln("redis ping failed: ", rs.Err())
	}
	logger.Info("redis ping success")

	// GC optimize
	ballast := make([]byte, 1<<30) // 预分配 1G 内存，不会实际占用物理内存，不可读写该变量
	defer func() {
		logger.Info("ballast len %v", len(ballast))
	}()

	// start http server
	run()
}

func parseEnvirons() {
	if p := os.Getenv("MYURLS_PORT"); p != "" {
		port = p
	}
	if d := os.Getenv("MYURLS_DOMAIN"); d != "" {
		domain = d
	}
	if p := os.Getenv("MYURLS_PROTO"); p != "" {
		proto = p
	}
	if c := os.Getenv("MYURLS_REDIS_CONN"); c != "" {
		redisAddr = c
	}
	if p := os.Getenv("MYURLS_REDIS_PASSWORD"); p != "" {
		redisPassword = p
	}
	if t := os.Getenv("MYURLS_CREATE_TOKEN"); t != "" {
		createToken = t
	}
	if b := os.Getenv("MYURLS_PROXY_BIND"); b != "" {
		proxyBind = b
	}
	if p := os.Getenv("MYURLS_PROXY_PORT"); p != "" {
		proxyPort = p
	}
	if t := os.Getenv("MYURLS_PROXY_CLIENT_TOKEN"); t != "" {
		proxyClientToken = t
	}
	if u := os.Getenv("MYURLS_PROXY_UPSTREAM"); u != "" {
		proxyUpstreamURL = u
	}
}

func run() {
	// init and run server
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// logger
	router.Use(initServiceLogger())

	// static files
	router.LoadHTMLGlob("public/*.html")
	router.StaticFile("/logo.png", "public/logo.png")

	router.GET("/", func(context *gin.Context) {
		context.HTML(http.StatusOK, "index.html", gin.H{
			"title": "MyUrls",
		})
	})

	router.POST("/short", LongToShortHandler())
	router.GET("/:shortKey", ShortToLongHandler())

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	logger.Infof("server running on :%s", port)
	if err := server.ListenAndServe(); err != nil {
		logger.Fatalln("server failed: ", err)
	}
}
