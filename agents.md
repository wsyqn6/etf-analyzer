# ETF Analyzer

## 概述
A股ETF数据收集工具。获取ETF列表和日K线数据。

## 技术栈
- **后端**: Go 1.26 + chi + SQLite (modernc.org/sqlite)
- **前端**: Vue3 + Vite + TypeScript + bun
- **数据源**: TickFlow API

## 结构
```
etf-analyzer/
├── backend/
│   ├── main.go            # 入口
│   ├── internal/
│   │   ├── api/           # HTTP handlers (chi)
│   │   ├── fetcher/       # 数据获取 (TickFlow + Tencent)
│   │   ├── scheduler/     # 定时任务
│   │   └── store/         # DB初始化+查询
│   └── .env               # TICKFLOW_API_KEY (gitignored)
├── frontend/              # Vue3 前端
├── data/                  # SQLite文件 (gitignored)
└── AGENTS.md
```

## 当前状态 (Step 1)
### ✅ 已完成: ETF列表 (TickFlow)
- `GET /v1/universes/CN_ETF` → 1553只标的symbol
- `POST /v1/instruments` 批量查名称/交易所
- 名称关键词推断 asset_type (股票/跨境/债券/商品/货币)
- 存储: `etfs` 表 (code, name, asset_type, exchange)
- 前端: 列表页含代码/名称/类型标签/交易所/最新价

### ⏳ 待完成: ETF日K线
- 暂用 TencentFetcher (腾讯行情)，当前已禁用
- Step 2 换 TickFlow klines API，用 start_time 增量

## 数据源
- **TickFlow**: api.tickflow.org/v1 (需 x-api-key)
- **腾讯行情** (过渡): web.ifzq.gtimg.cn/appstock/app/fqkline/get
- ETF资产类型: 从名称关键词推断 (不含"黄金/债券/货币/跨境"等→股票)

## 数据存储
- SQLite, 表: `etfs`, `prices`, `fetch_meta`
- ETF列表: 启动时自动拉一次(已有则跳过), 或 POST /api/fetch/etfs?force=true
- 价格: 暂不自动拉取 (step 2恢复)

## 配置
- `backend/.env`: `TICKFLOW_API_KEY=tk_xxx`
- 环境变量优先级高于 .env
- PORT 环境变量可改端口 (默认8080)

## git规范
- **提交信息**: 前缀(feat/fix/refac等)+精炼中文, ≤50字符
- **分支**: main (稳定) / dev (开发)

## 编码规范
- 简洁高效, 避免冗余
- 清晰命名, 合理结构
- 注释适度, 仅复杂逻辑处加
- **caveman ultra 默认模式** (压缩输出)

## UI风格
- 清爽配色, 适度留白
- 自然过渡, 微动画
- 类型标签: 股票(绿)/债券(黄)/商品(橙)/跨境(蓝)/货币(紫)
