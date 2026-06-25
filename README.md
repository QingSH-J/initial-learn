# initial-learn

> 一個用於練習 **Go Web 專案初始化 / 啟動裝配（bootstrap）** 的學習專案。

本專案的重點不在業務功能，而在於：**一個生產級的 Go Web 服務，在啟動時該如何有序地裝配依賴、在退出時又如何對稱地釋放資源。**

圍繞這條主線，依序實作了五個環節：

```
配置載入  →  結構化日誌  →  資料庫連線  →  快取連線  →  優雅關閉
 Viper        slog          sqlx          go-redis      graceful shutdown
```

---

## ✨ 核心設計原則

| 原則 | 說明 |
| --- | --- |
| **配置驅動** | 連接埠、執行模式、DB / Redis 連線資訊、日誌等級與格式，全部由配置決定，程式碼裡不寫死。 |
| **配置優先級** | 預設值 `<` 配置檔 `<` 環境變數。環境變數以 `_` 取代 `.`，例如 `SERVER_PORT`、`LOG_LEVEL`。 |
| **fail fast** | 任一外部依賴（DB / Redis）連線失敗，立即結束行程，絕不帶病執行。 |
| **優雅關閉** | 以 `signal.NotifyContext` 監聽中斷訊號，`http.Server.Shutdown` 等待進行中的請求完成（帶逾時），再反向釋放資源。 |

---

## 🛠 技術棧

| 用途 | 選型 |
| --- | --- |
| Web 框架 | [Gin](https://github.com/gin-gonic/gin) `v1.12` |
| 配置管理 | [Viper](https://github.com/spf13/viper) |
| 日誌 | 標準函式庫 `log/slog`（結構化日誌） |
| 資料庫 | MySQL 8.0 + [sqlx](https://github.com/jmoiron/sqlx) + [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql) |
| 快取 | Redis 7 + [go-redis/v9](https://github.com/redis/go-redis) |
| Go 版本 | 1.25 |

---

## 📁 專案結構

```
initial-learn/
├── cmd/
│   └── server/
│       └── main.go          # 唯一入口：依賴裝配、路由註冊、優雅關閉
├── config/
│   └── config.yaml          # 配置檔
├── internal/
│   ├── config/config.go     # Viper 載入配置到強型別結構
│   ├── database/database.go # MySQL 連線池初始化（sqlx）
│   ├── log/log.go           # slog 日誌初始化
│   └── redis/redis.go       # Redis 客戶端初始化（go-redis）
├── go.mod
└── README.md
```

> `internal/` 內每個子套件都遵循相同模式：**讀配置 → 建立連線 → 主動驗證（ping）→ 回傳給 `main` 裝配**。

---

## 🔄 啟動與關閉流程

依賴在啟動時**正向裝配**，退出時**反向釋放**——這是本專案的靈魂：

```
啟動  ┌─ config (Viper)
      ├─ logger (slog)
      ├─ MySQL  (sqlx)        ┐
      ├─ Redis  (go-redis)    │ 任一失敗即 fail fast 退出
      └─ Gin HTTP Server      ┘
              │
              │  ⟵ 收到 SIGINT / SIGTERM
              ▼
關閉  ┌─ 停止接收新請求，等待進行中的請求完成（帶逾時）
      ├─ 關閉 HTTP Server
      ├─ 關閉 DB 連線
      └─ 關閉 Redis 連線
```

---

## ⚙️ 環境依賴

需要可存取的 MySQL 與 Redis。本專案開發時複用既有的 Docker 容器：

| 服務 | 位址 | 庫 / 帳號 |
| --- | --- | --- |
| MySQL | `127.0.0.1:3307` | 庫 `myapp`，使用者 `appuser` / `apppass` |
| Redis | `127.0.0.1:6379` | DB `0`，無密碼 |

> 實際連線資訊以 `config/config.yaml` 為準，可自行修改或用環境變數覆寫。

---

## 📝 配置說明

`config/config.yaml`：

```yaml
server:
  port: "8080"        # HTTP 監聽埠
  mode: "debug"       # Gin 執行模式：debug / release

database:
  host: "127.0.0.1"
  port: "3307"
  user: "appuser"
  password: "apppass"
  name: "myapp"

log:
  level: "info"       # debug / info / warn / error
  format: "json"      # json / text

redis:
  host: "127.0.0.1"
  port: 6379
  password: ""
  db: 0
```

用環境變數覆寫（驗證配置優先級）：

```bash
SERVER_PORT=9090 LOG_LEVEL=debug LOG_FORMAT=text go run ./cmd/server
```

---

## 🚀 執行

```bash
go mod tidy          # 安裝依賴
go run ./cmd/server  # 啟動
```

啟動成功後會依序印出各依賴的連線日誌。按 `Ctrl+C` 觸發優雅關閉，可觀察到資源被有序釋放。

---

## 🌐 API

| 方法 | 路徑 | 說明 | 範例回應 |
| --- | --- | --- | --- |
| `GET` | `/health` | 健康檢查 | `{"status":"ok"}` |
| `GET` | `/ping` | 探活 | `{"message":"pong"}` |
| `GET` | `/hello/:name` | 回顯路徑參數 | `{"message":"Hello, jinxinyu"}` |
| `GET` | `/visit` | Redis 自增計數器（重啟後仍保留） | `{"visit_count":1}` |

快速驗證：

```bash
curl http://localhost:8080/health
curl http://localhost:8080/visit   # 多次呼叫，數字遞增；重啟服務後不歸零
```

---

## 🧭 後續可擴展方向

- [ ] **分層架構 + CRUD**：`handler → service → repository → db` 分層，讓 config / db / logger 真正被業務程式碼使用。
- [ ] **資料庫遷移**：用 [golang-migrate](https://github.com/golang-migrate/migrate) 做版本化的表結構管理。
- [ ] **中介層（Middleware）**：request-id、統一錯誤處理、CORS、限流。
- [ ] **JWT 認證**：登入、簽發 token、鑑權中介層。
- [ ] **打包 Docker 映像**：多階段 Dockerfile，把應用本身也容器化。
