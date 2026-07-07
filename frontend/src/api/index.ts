export interface ETF {
  id: number
  code: string
  symbol: string
  name: string
  name_en: string
  asset_type: string
  exchange: string
  region: string
  type: string
  listing_date: string
  total_shares: number
  float_shares: number
  tick_size: number
  latest_price: number
  change_pct: number
  wtd_chg: number
  mtd_chg: number
  ytd_chg: number
  inception_chg: number
  amplitude: number
  volume: number
  amount: number
  turnover: number
  high_52w: number
  low_52w: number
  ma5: number
  ma20: number
  ma60: number
}

export interface KLine {
  etf_code: string
  trade_date: string
  open: number
  high: number
  low: number
  close: number
  volume: number
  amount: number
}

const baseURL = 'http://localhost:8080/api'

async function fetchJSON<T>(path: string): Promise<T> {
  const response = await fetch(`${baseURL}${path}`)
  if (!response.ok) {
    throw new Error(`HTTP error! status: ${response.status}`)
  }
  return response.json()
}

export async function getETFList(): Promise<ETF[]> {
  return fetchJSON('/etfs')
}

export async function getETFByCode(code: string): Promise<ETF> {
  return fetchJSON(`/etfs/${code}`)
}

export async function getKLines(code: string, limit?: number): Promise<KLine[]> {
  return fetchJSON(`/klines/${code}${limit ? `?limit=${limit}` : ''}`)
}
