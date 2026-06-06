# ETF Analyzer

## 概述
A股ETF数据收集与分析工具。对比同指数ETF，分析费率/收益。

## 技术栈
- **后端**: Go 1.26 + chi + SQLite
- **前端**: Vue3 + Vite + TypeScript + bun
- **数据源**: 东方财富网API

## 结构
```
etf-analyzer/
├── backend/          # Go API
│   ├── cmd/api       # 入口
│   ├── internal/     # 内部模块
│   └── go.mod
├── frontend/         # Vue前端
├── data/             # SQLite文件
└── agents.md
```

## 功能
1. ETF列表查询
2. 同指数对比（费率/跟踪误差/收益）
3. 历史净值获取
4. 日频数据分析

## 数据源
- 东方财富API: push2.eastmoney.com/api/qt/clist/get

## 数据存储
- SQLite: 轻量嵌入式，适合分析场景
- 表: etfs, prices, index_data

## git规范
-- **提交信息**: 前缀（如feat/fix/refac等）+精炼的一行中文，尽量不超过50个字符
-- **分支管理**: 主分支（main）用于稳定版本，开发分支（dev）用于新功能开发


## 编码规范
- **简洁高效**: 代码追求简洁，避免冗余
- **可读性优先**: 清晰命名，合理结构
- **注释适度**: 仅在复杂逻辑处添加必要注释
- **会话模式**: 新会话默认开启caveman ultra模式

## UI风格
- **清爽**: 简洁配色，留白适度
- **灵动**: 流畅交互，自然过渡
- **动画**: 适当微动画增强体验
