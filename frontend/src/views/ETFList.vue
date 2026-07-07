<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { getETFList, type ETF } from '@/api'

const etfs = ref<ETF[]>([])
const loading = ref(true)
const searchQuery = ref('')
const activeTab = ref('全部')
const currentPage = ref(1)
const pageSize = 30
type SortKey = keyof Pick<ETF, 'code' | 'name' | 'total_shares' | 'float_shares' | 'tick_size'>
const sortBy = ref<SortKey>('code')
const sortOrder = ref<'asc' | 'desc'>('asc')

const tabs = ['全部', '股票', '债券', '商品', '跨境', '货币']

const assetTypeColors: Record<string, string> = {
  '股票': 'bg-emerald-100 text-emerald-700',
  '债券': 'bg-amber-100 text-amber-700',
  '商品': 'bg-orange-100 text-orange-700',
  '跨境': 'bg-blue-100 text-blue-700',
  '货币': 'bg-purple-100 text-purple-700',
}

const typeCounts = computed(() => {
  const counts: Record<string, number> = {}
  for (const etf of etfs.value) {
    counts[etf.asset_type] = (counts[etf.asset_type] || 0) + 1
  }
  return counts
})

const tabFiltered = computed(() => {
  if (activeTab.value === '全部') return etfs.value
  return etfs.value.filter(etf => etf.asset_type === activeTab.value)
})

const searched = computed(() => {
  const q = searchQuery.value.toLowerCase().trim()
  if (!q) return tabFiltered.value
  return tabFiltered.value.filter(
    etf => etf.code.includes(q) || etf.name.toLowerCase().includes(q)
  )
})

const sorted = computed(() => {
  const arr = [...searched.value]
  arr.sort((a, b) => {
    const aVal = a[sortBy.value]
    const bVal = b[sortBy.value]
    const cmp = typeof aVal === 'string'
      ? aVal.localeCompare(bVal as string)
      : (aVal as number) - (bVal as number)
    return sortOrder.value === 'asc' ? cmp : -cmp
  })
  return arr
})

const totalPages = computed(() => Math.max(1, Math.ceil(sorted.value.length / pageSize)))

const pagedETFs = computed(() => {
  const start = (currentPage.value - 1) * pageSize
  return sorted.value.slice(start, start + pageSize)
})

const showPagination = computed(() => sorted.value.length > pageSize)

function switchTab(tab: string) {
  activeTab.value = tab
  currentPage.value = 1
}

function toggleSort(key: SortKey) {
  if (sortBy.value === key) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortBy.value = key
    sortOrder.value = 'asc'
  }
  currentPage.value = 1
}

function goPage(page: number) {
  if (page < 1 || page > totalPages.value) return
  currentPage.value = page
}

function assetTypeClass(type: string): string {
  return assetTypeColors[type] || 'bg-gray-100 text-gray-700'
}

function formatShares(shares: number): string {
  if (!shares || shares <= 0) return '--'
  if (shares >= 1e8) return (shares / 1e8).toFixed(2) + '亿'
  if (shares >= 1e4) return (shares / 1e4).toFixed(2) + '万'
  return shares.toFixed(0)
}

function formatDate(date: string): string {
  return date || '--'
}

function changeColor(val: number): string {
  if (val > 0) return 'text-red-500'
  if (val < 0) return 'text-green-500'
  return 'text-slate-600'
}

function formatVolume(v: number): string {
  if (!v || v <= 0) return '--'
  if (v >= 1e8) return (v / 1e8).toFixed(2) + '亿'
  if (v >= 1e4) return (v / 1e4).toFixed(2) + '万'
  return v.toFixed(0)
}

onMounted(async () => {
  loading.value = true
  try {
    etfs.value = await getETFList()
  } catch {
    console.error('Failed to fetch ETFs')
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="max-w-7xl mx-auto px-4 py-6">
    <!-- header -->
    <div class="flex items-center justify-between mb-5">
      <div>
        <h1 class="text-2xl font-bold text-slate-900">ETF 列表</h1>
        <p class="text-sm text-slate-500 mt-0.5">
          A股ETF · 共 {{ etfs.length }} 只
          <span v-for="(count, type) in typeCounts" :key="type" class="ml-3">
            {{ type }} <span class="font-mono text-slate-400">{{ count }}</span>
          </span>
        </p>
      </div>
      <input
        v-model="searchQuery"
        type="text"
        placeholder="搜索代码或名称..."
        class="w-64 px-3 py-2 text-sm border border-slate-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500/30 focus:border-blue-400 placeholder-slate-400 transition"
      />
    </div>

    <!-- tabs -->
    <div class="flex gap-1 mb-4">
      <button
        v-for="tab in tabs"
        :key="tab"
        @click="switchTab(tab)"
        class="px-3.5 py-1.5 rounded-lg text-sm font-medium transition"
        :class="activeTab === tab
          ? 'bg-blue-600 text-white shadow-sm'
          : 'text-slate-600 hover:text-slate-900 hover:bg-slate-100 border border-slate-200'"
      >{{ tab }}</button>
    </div>

    <!-- loading -->
    <div v-if="loading" class="flex justify-center py-16">
      <div class="w-7 h-7 border-[3px] border-blue-100 border-t-blue-500 rounded-full animate-spin"></div>
    </div>

    <!-- empty -->
    <div v-else-if="sorted.length === 0" class="text-center py-16 text-sm text-slate-400">
      {{ searchQuery ? '无匹配结果' : '暂无数据' }}
    </div>

    <!-- table -->
    <div v-else class="bg-white rounded-xl border border-slate-200 overflow-hidden shadow-sm">
      <div class="overflow-x-auto">
        <table class="w-full">
          <thead>
            <tr class="bg-slate-50 border-b border-slate-200">
              <th @click="toggleSort('code')" class="px-3 py-3 text-left text-xs font-semibold uppercase tracking-wider text-slate-500 cursor-pointer hover:text-slate-800 select-none whitespace-nowrap w-[100px]">
                <span class="inline-flex items-center gap-1">代码<span v-if="sortBy==='code'" class="text-blue-500 text-[10px]">{{ sortOrder==='asc' ? '↑' : '↓' }}</span></span>
              </th>
              <th @click="toggleSort('name')" class="px-3 py-3 text-left text-xs font-semibold uppercase tracking-wider text-slate-500 cursor-pointer hover:text-slate-800 select-none whitespace-nowrap">
                <span class="inline-flex items-center gap-1">名称<span v-if="sortBy==='name'" class="text-blue-500 text-[10px]">{{ sortOrder==='asc' ? '↑' : '↓' }}</span></span>
              </th>
              <th class="px-3 py-3 text-center text-xs font-semibold uppercase tracking-wider text-slate-500 whitespace-nowrap w-[50px]">类型</th>
              <th class="px-3 py-3 text-center text-xs font-semibold uppercase tracking-wider text-slate-500 whitespace-nowrap w-[60px]">交易所</th>
              <th class="px-3 py-3 text-center text-xs font-semibold uppercase tracking-wider text-slate-500 whitespace-nowrap w-[85px]">上市日期</th>
              <th @click="toggleSort('total_shares')" class="px-3 py-3 text-right text-xs font-semibold uppercase tracking-wider text-slate-500 cursor-pointer hover:text-slate-800 select-none whitespace-nowrap w-[80px]">
                <span class="inline-flex items-center gap-1">总规模<span v-if="sortBy==='total_shares'" class="text-blue-500 text-[10px]">{{ sortOrder==='asc' ? '↑' : '↓' }}</span></span>
              </th>
              <th @click="toggleSort('float_shares')" class="px-3 py-3 text-right text-xs font-semibold uppercase tracking-wider text-slate-500 cursor-pointer hover:text-slate-800 select-none whitespace-nowrap w-[80px]">
                <span class="inline-flex items-center gap-1">流通规模<span v-if="sortBy==='float_shares'" class="text-blue-500 text-[10px]">{{ sortOrder==='asc' ? '↑' : '↓' }}</span></span>
              </th>
              <th @click="toggleSort('tick_size')" class="px-3 py-3 text-right text-xs font-semibold uppercase tracking-wider text-slate-500 cursor-pointer hover:text-slate-800 select-none whitespace-nowrap w-[65px]">
                <span class="inline-flex items-center gap-1">最小变动<span v-if="sortBy==='tick_size'" class="text-blue-500 text-[10px]">{{ sortOrder==='asc' ? '↑' : '↓' }}</span></span>
              </th>
              <th class="px-3 py-3 text-right text-xs font-semibold uppercase tracking-wider text-slate-500 whitespace-nowrap w-[65px]">最新价</th>
              <th class="px-3 py-3 text-right text-xs font-semibold uppercase tracking-wider text-slate-500 whitespace-nowrap w-[65px]">涨跌幅</th>
              <th class="px-3 py-3 text-right text-xs font-semibold uppercase tracking-wider text-slate-500 whitespace-nowrap w-[60px]">周涨跌</th>
              <th class="px-3 py-3 text-right text-xs font-semibold uppercase tracking-wider text-slate-500 whitespace-nowrap w-[60px]">月涨跌</th>
              <th class="px-3 py-3 text-right text-xs font-semibold uppercase tracking-wider text-slate-500 whitespace-nowrap w-[60px]">年涨跌</th>
              <th class="px-3 py-3 text-right text-xs font-semibold uppercase tracking-wider text-slate-500 whitespace-nowrap w-[60px]">振幅</th>
              <th class="px-3 py-3 text-right text-xs font-semibold uppercase tracking-wider text-slate-500 whitespace-nowrap w-[70px]">成交量</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="etf in pagedETFs" :key="etf.code" class="hover:bg-blue-50/40 transition">
              <td class="px-3 py-2.5 whitespace-nowrap">
                <div class="font-mono text-sm text-blue-600">{{ etf.code }}</div>
                <div class="font-mono text-[10px] text-slate-400 leading-tight">{{ etf.symbol }}</div>
              </td>
              <td class="px-3 py-2.5 whitespace-nowrap">
                <div class="text-sm font-medium text-slate-900">{{ etf.name }}</div>
                <div v-if="etf.name_en" class="text-[10px] text-slate-400 leading-tight">{{ etf.name_en }}</div>
              </td>
              <td class="px-3 py-2.5 text-center whitespace-nowrap">
                <span class="inline-block px-1.5 py-0.5 rounded text-[11px] font-medium leading-tight"
                  :class="assetTypeClass(etf.asset_type)">{{ etf.asset_type }}</span>
              </td>
              <td class="px-3 py-2.5 text-center font-mono text-xs text-slate-400 whitespace-nowrap">{{ etf.exchange }}</td>
              <td class="px-3 py-2.5 text-center font-mono text-xs text-slate-500 whitespace-nowrap">{{ formatDate(etf.listing_date) }}</td>
              <td class="px-3 py-2.5 text-right font-mono text-sm text-slate-600 tabular-nums whitespace-nowrap">{{ formatShares(etf.total_shares) }}</td>
              <td class="px-3 py-2.5 text-right font-mono text-sm text-slate-600 tabular-nums whitespace-nowrap">{{ formatShares(etf.float_shares) }}</td>
              <td class="px-3 py-2.5 text-right font-mono text-sm text-slate-600 tabular-nums whitespace-nowrap">{{ etf.tick_size > 0 ? etf.tick_size.toFixed(3) : '--' }}</td>
              <td class="px-3 py-2.5 text-right font-mono text-sm font-medium text-slate-900 tabular-nums whitespace-nowrap">
                {{ etf.latest_price > 0 ? etf.latest_price.toFixed(3) : '--' }}
              </td>
              <td class="px-3 py-2.5 text-right font-mono text-sm tabular-nums whitespace-nowrap" :class="changeColor(etf.change_pct)">
                {{ etf.change_pct !== 0 ? (etf.change_pct > 0 ? '+' : '') + (etf.change_pct * 100).toFixed(2) + '%' : '--' }}
              </td>
              <td class="px-3 py-2.5 text-right font-mono text-sm tabular-nums whitespace-nowrap" :class="changeColor(etf.wtd_chg)">
                {{ etf.wtd_chg !== 0 ? (etf.wtd_chg > 0 ? '+' : '') + (etf.wtd_chg * 100).toFixed(2) + '%' : '--' }}
              </td>
              <td class="px-3 py-2.5 text-right font-mono text-sm tabular-nums whitespace-nowrap" :class="changeColor(etf.mtd_chg)">
                {{ etf.mtd_chg !== 0 ? (etf.mtd_chg > 0 ? '+' : '') + (etf.mtd_chg * 100).toFixed(2) + '%' : '--' }}
              </td>
              <td class="px-3 py-2.5 text-right font-mono text-sm tabular-nums whitespace-nowrap" :class="changeColor(etf.ytd_chg)">
                {{ etf.ytd_chg !== 0 ? (etf.ytd_chg > 0 ? '+' : '') + (etf.ytd_chg * 100).toFixed(2) + '%' : '--' }}
              </td>
              <td class="px-3 py-2.5 text-right font-mono text-sm text-slate-600 tabular-nums whitespace-nowrap">
                {{ etf.amplitude > 0 ? (etf.amplitude * 100).toFixed(2) + '%' : '--' }}
              </td>
              <td class="px-3 py-2.5 text-right font-mono text-sm text-slate-600 tabular-nums whitespace-nowrap">
                {{ etf.volume > 0 ? formatVolume(etf.volume) : '--' }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- pagination -->
    <div v-if="showPagination" class="flex items-center justify-center gap-1.5 mt-5">
      <button @click="goPage(1)" :disabled="currentPage<=1"
        class="px-3 py-1.5 text-xs rounded-lg border border-slate-200 transition disabled:opacity-30 disabled:cursor-not-allowed text-slate-600 hover:bg-slate-100">«</button>
      <button v-for="p in totalPages" :key="p"
        v-show="p===1 || p===totalPages || Math.abs(p-currentPage)<=2"
        @click="goPage(p)"
        class="w-8 h-8 text-xs rounded-lg font-medium transition"
        :class="currentPage===p ? 'bg-blue-600 text-white shadow-sm' : 'text-slate-600 border border-slate-200 hover:bg-slate-100'">{{ p }}</button>
      <button @click="goPage(totalPages)" :disabled="currentPage>=totalPages"
        class="px-3 py-1.5 text-xs rounded-lg border border-slate-200 transition disabled:opacity-30 disabled:cursor-not-allowed text-slate-600 hover:bg-slate-100">»</button>
    </div>
  </div>
</template>
