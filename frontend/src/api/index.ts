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
}

export interface Price {
  id: number
  etf_code: string
  trade_date: string
  open: number
  high: number
  low: number
  close: number
  volume: number
  turnover: number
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

export async function getPrices(code: string): Promise<Price[]> {
  return fetchJSON(`/prices/${code}`)
}