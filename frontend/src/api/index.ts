export interface ETF {
  id: number
  code: string
  name: string
  index_code: string
  index_name: string
  fee_ratio: number
  management_fee: number
  custody_fee: number
  creation_amount: number
  scale: number
  listed_date: string
  issuer: string
  asset_type: string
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
  nav: number
}

export interface CompareData {
  etf_code: string
  trade_date: string
  etf_close: number
  index_close: number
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

export async function getETFsByIndex(indexCode: string): Promise<ETF[]> {
  return fetchJSON(`/etfs/index/${indexCode}`)
}

export async function getPrices(code: string): Promise<Price[]> {
  return fetchJSON(`/prices/${code}`)
}

export async function getCompareData(code: string): Promise<CompareData[]> {
  return fetchJSON(`/prices/${code}/compare`)
}