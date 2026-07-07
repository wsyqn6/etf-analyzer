# ETF Analyzer

## 概况
A股ETF 数据收集 + 行情展示. 后端 Go 1.26 + chi + SQLite, 前端 Vue3 + Vite + bun. 数据源 TickFlow.

## 结构
```
etf-analyzer/
├── backend/
│   ├── main.go              # HTTP server + 定时增量任务
│   ├── cmd/fetch/main.go    # CLI: 全量历史数据拉取 (ETF列表 + quotes + klines)
│   │   │   ├── api/             # HTTP handlers
│   │   ├── fetcher/         # TickFlow + EastMoney 数据获取
│   │   ├── scheduler/       # 定时增量任务
│   │   └── store/           # DB schema + 查询
│   └── .env                 # TICKFLOW_API_KEY (gitignored)
├── frontend/                # Vue3 前端
├── data/                    # SQLite (gitignored)
└── AGENTS.md
```

## Schema
- `etfs`: code, symbol, name, name_en, asset_type, exchange, region, type, listing_date, total_shares, float_shares, tick_size, limit_up, limit_down, tracking_index, management_fee, custodian_fee
- `quotes`: etf_code, trade_date, last_price, prev_close, open, high, low, change_pct, change_amt, amplitude, volume, amount, turnover, ts
- `klines`: etf_code, trade_date, open, high, low, close, volume, amount (UNIQUE: etf_code + trade_date)
- `etf_refs`: etf_code + week_start_close, month_start_close, year_start_close, inception_close, ma5/20/60, high/low_52w
- `fetch_meta`: data_type, last_fetched, record_count, status

## CLI 工具
```bash
cd backend
go run ./cmd/fetch            # 全量: ETF列表 + quotes + klines
go run ./cmd/fetch -skip-quotes    # 只拉 klines
go run ./cmd/fetch -force-klines   # 重拉全部 klines
go run ./cmd/fetch -skip-klines    # 只拉 quotes
go run ./cmd/fetch -db ../data/etf.db
go run ./cmd/fetch-funds          # 爬费率 + 跟踪标的 (东方财富)
go run ./cmd/fetch-funds -code 510050  # 指定单只
go run ./cmd/fetch-funds -db ../data/etf.db
```

## Scheduler (main.go 启动时自动运行)
- ETF 列表: 启动时拉一次 (已有则跳过)
- Quotes: 每 30min, 仅交易时段 (9:00-15:30)
- Klines: 每天 15:30 后增量拉一次

## 手动 API
- POST /api/fetch/etfs[?force=true]
- POST /api/fetch/quotes
- POST /api/fetch/klines[?incremental=true]
- GET /api/fetch/meta[/{type}]
- GET /api/etfs
- GET /api/etfs/{code}
- GET /api/klines/{code}[?limit=120]

## 注意
- TickFlow API 速率限制: 10 req/min (付费账户可能更高)
- Quotes: 使用 `universes: ["CN_ETF"]` 单次请求获取所有 ETF 实时行情, 不再分批
- Klines: 使用 `/v1/klines/batch` 批量接口, 每批 50 只标的, 列式数据格式 (CompactKlineData)
- 请求内置 rate limiter (10 req/min) + 429 自动重试 (解析 body 中 `请 Xms 后重试` 或 Retry-After)
- ETF 资产类型从名称关键词推断, 非 TickFlow 字段
