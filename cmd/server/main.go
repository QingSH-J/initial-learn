package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"log/slog"
	"myapp/internal/config"
	"myapp/internal/database"
	"myapp/internal/log"
	redisclient "myapp/internal/redis"

	"github.com/gin-gonic/gin"
)

func main() {
	//config, err := config.Load()


	cfg, err := config.Load()
	if err != nil {
		
	}
	
	lg := log.New(&cfg.Log)
	slog.SetDefault(lg) // 設置全局默認 logger


	gin.SetMode(cfg.Server.Mode) // 設置 Gin 的運行模式

	db, err := database.New(&cfg.Database)
	if err != nil {
		lg.Error("Failed to connect to database", "error", err)
		os.Exit(1) // fail fast：連不上 DB 直接退出
	}
	lg.Info("Connected to database successfully")

	rdb, err := redisclient.New(&cfg.Redis)
	if err != nil {
		lg.Error("Failed to connect to redis", "error", err)
		os.Exit(1) // fail fast：連不上 Redis 直接退出
	}
	lg.Info("Connected to redis successfully")

	// 1. 創建一個 Gin 引擎（Engine）。
	//    gin.Default() 自帶兩個中間件：Logger（打印請求日誌）和 Recovery（panic 不會讓進程掛掉）。
	//    如果想要一個乾淨的引擎，可以用 gin.New()。
	r := gin.Default()

	// 2. 註冊一條路由（Route）：當有人 GET /health 時，執行後面這個 handler。
	//    handler 的簽名固定是 func(c *gin.Context)，c 裡裝著這次請求的所有上下文。
	r.GET("/health", func(c *gin.Context) {
		// gin.H 就是 map[string]any 的別名，方便寫 JSON。
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	r.GET("/ping", func(c *gin.Context){
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	r.GET("/hello/:name", func(c *gin.Context){
		name := c.Param("name")
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello, " + name,
		})
	})

	// 用 Redis 自增計數器驗證連接：每次訪問 +1，重啟後數字仍在（appendonly 持久化）
	r.GET("/visit", func(c *gin.Context) {
		count, err := rdb.Incr(c.Request.Context(), "visit_count").Result()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"visit_count": count})
	})

	// 3. 啟動 HTTP 服務器，監聽 8080 端口。
	//    這行會阻塞，直到進程被中斷。後面階段我們會把它換成「優雅關閉」的寫法。
	//r.Run(":" + cfg.Server.Port)

	// 優雅關閉
	srv := &http.Server{
		Addr:   ":" + cfg.Server.Port,
		Handler: r,
	}

	go func() {
		lg.Info("Starting server on port " + cfg.Server.Port)

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			lg.Error("listen: ", "error", err)
			os.Exit(1)
		}
	}()

	// 阻塞main goroutine，直到接收到中斷信號
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	<-ctx.Done() // 等待中斷信號

	lg.Info("Shutting down server...")

	// 創建一個 5 秒的超時 context，確保在 5 秒內關閉服務器
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		lg.Error("Server forced to shutdown: ", "error", err)
	} else {
		lg.Info("Server exited gracefully")
	}

	if err := db.Close(); err != nil {
		lg.Error("Failed to close database connection: ", "error", err)
	} else {
		lg.Info("Database connection closed")
	}

	if err := rdb.Close(); err != nil {
		lg.Error("Failed to close redis connection: ", "error", err)
	} else {
		lg.Info("Redis connection closed")
	}

	lg.Info("Server shutdown complete")

}
