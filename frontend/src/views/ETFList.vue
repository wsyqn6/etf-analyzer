<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import SearchIcon from '@/components/SearchIcon.vue'
import ArrowUpDownIcon from '@/components/ArrowUpDownIcon.vue'
import TrendingUpIcon from '@/components/TrendingUpIcon.vue'
import DollarSignIcon from '@/components/DollarSignIcon.vue'
import { getETFList, type ETF } from '@/api'

const etfs = ref<ETF[]>([])
const loading = ref(true)
const searchQuery = ref('')
const activeTab = ref('全部')
const currentPage = ref(1)
const pageSize = 20
const sortBy = ref<'code' | 'fee_ratio'>('code')
const sortOrder = ref<'asc' | 'desc'>('asc')

const tabs = ['全部', '股票', '债券', '商品', '跨境', '货币']

const assetTypeMap: Record<string, string> = {
  '股票': '股票',
  '债券': '债券',
  '商品': '商品',
  '跨境': '跨境',
  '货币': '货币',
}

const tabFiltered = computed(() => {
  if (activeTab.value === '全部') return etfs.value
  return etfs.value.filter(etf => etf.asset_type === assetTypeMap[activeTab.value])
})

const searched = computed(() => {
  const query = searchQuery.value.toLowerCase().trim()
  if (!query) return tabFiltered.value
  return tabFiltered.value.filter(
    (etf) =>
      etf.code.toLowerCase().includes(query) ||
      etf.name.toLowerCase().includes(query) ||
      etf.index_name.toLowerCase().includes(query)
  )
})

const sorted = computed(() => {
  const arr = [...searched.value]
  arr.sort((a, b) => {
    const aVal = a[sortBy.value]
    const bVal = b[sortBy.value]
    return sortOrder.value === 'asc' ? (aVal > bVal ? 1 : -1) : (aVal < bVal ? 1 : -1)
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

function handleSearch() {
  currentPage.value = 1
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter') handleSearch()
}

function toggleSort(key: 'code' | 'fee_ratio') {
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

function formatFee(fee: number): string {
  return (fee * 100).toFixed(2) + '%'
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
    <div class="flex items-center justify-between mb-4 animate-fade-in">
      <div>
        <h1 class="text-2xl font-bold text-text">ETF 列表</h1>
        <p class="text-text-secondary mt-1">共 {{ sorted.length }} 只 ETF</p>
      </div>
      <div class="flex gap-2">
        <input
          v-model="searchQuery"
          @keydown="handleKeydown"
          type="text"
          placeholder="搜索代码、名称或指数..."
          class="pl-3 pr-4 py-2 border border-border rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/50 w-64 transition-smooth"
        />
        <button
          @click="handleSearch"
          class="flex items-center gap-2 px-4 py-2 bg-primary text-white rounded-lg hover:bg-primary-hover transition-smooth"
        >
          <SearchIcon class="w-4 h-4" />
          搜索
        </button>
      </div>
    </div>

    <div class="flex gap-1 mb-4 animate-fade-in">
      <button
        v-for="tab in tabs"
        :key="tab"
        @click="switchTab(tab)"
        class="px-4 py-2 rounded-lg text-sm font-medium transition-smooth"
        :class="activeTab === tab
          ? 'bg-primary text-white'
          : 'bg-card text-text-secondary hover:bg-gray-100 border border-border'"
      >
        {{ tab }}
      </button>
    </div>

    <div v-if="loading" class="flex justify-center py-12">
      <div class="w-8 h-8 border-4 border-primary/20 border-t-primary rounded-full animate-spin"></div>
    </div>

    <div v-else class="bg-card rounded-xl shadow-sm overflow-hidden animate-slide-up">
      <table class="w-full">
        <thead class="bg-gray-50 border-b border-border">
          <tr>
            <th
              class="px-6 py-4 text-left text-sm font-semibold text-text-secondary cursor-pointer hover:text-text transition-smooth"
              @click="toggleSort('code')"
            >
              <div class="flex items-center gap-2">
                代码 <ArrowUpDownIcon class="w-4 h-4" />
              </div>
            </th>
            <th class="px-6 py-4 text-left text-sm font-semibold text-text-secondary">名称</th>
            <th class="px-6 py-4 text-left text-sm font-semibold text-text-secondary">跟踪指数</th>
            <th
              class="px-6 py-4 text-left text-sm font-semibold text-text-secondary cursor-pointer hover:text-text transition-smooth"
              @click="toggleSort('fee_ratio')"
            >
              <div class="flex items-center gap-2">
                <DollarSignIcon class="w-4 h-4" /> 费率 <ArrowUpDownIcon class="w-4 h-4" />
              </div>
            </th>
            <th class="px-6 py-4 text-left text-sm font-semibold text-text-secondary">发行商</th>
            <th class="px-6 py-4 text-right text-sm font-semibold text-text-secondary">当前价格</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          <tr
            v-for="etf in pagedETFs"
            :key="etf.code"
            class="hover:bg-gray-50 transition-smooth cursor-pointer"
          >
            <td class="px-6 py-4 font-mono text-primary">{{ etf.code }}</td>
            <td class="px-6 py-4 font-medium text-text">{{ etf.name }}</td>
            <td class="px-6 py-4 text-text-secondary">{{ etf.index_name }}</td>
            <td class="px-6 py-4">
              <span class="inline-flex items-center gap-1 px-2 py-1 rounded-full text-xs font-medium"
                :class="etf.fee_ratio < 0.01 ? 'bg-green-100 text-green-700' : 'bg-orange-100 text-orange-700'"
              >
                <TrendingUpIcon class="w-3 h-3" />
                {{ formatFee(etf.fee_ratio) }}
              </span>
              <div class="mt-1 text-xs text-text-secondary">
                管{{ formatFee(etf.management_fee) }} / 托{{ formatFee(etf.custody_fee) }}
              </div>
            </td>
            <td class="px-6 py-4 text-text-secondary">{{ etf.issuer }}</td>
            <td class="px-6 py-4 text-right font-mono font-medium text-text">
              {{ etf.latest_price > 0 ? etf.latest_price.toFixed(2) : '--' }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="!loading && sorted.length === 0" class="text-center py-12 text-text-secondary">
      暂无数据
    </div>

    <div v-if="showPagination" class="flex items-center justify-center gap-2 mt-6 animate-fade-in">
      <button
        @click="goPage(currentPage - 1)"
        :disabled="currentPage <= 1"
        class="px-3 py-2 rounded-lg text-sm font-medium transition-smooth border border-border"
        :class="currentPage <= 1 ? 'text-text-secondary opacity-50 cursor-not-allowed' : 'text-text hover:bg-gray-100'"
      >
        ◀ 上一页
      </button>

      <button
        v-for="page in totalPages"
        :key="page"
        @click="goPage(page)"
        v-show="
          page === 1 ||
          page === totalPages ||
          Math.abs(page - currentPage) <= 2
        "
        class="w-10 h-10 rounded-lg text-sm font-medium transition-smooth"
        :class="currentPage === page
          ? 'bg-primary text-white'
          : 'text-text-secondary hover:bg-gray-100 border border-border'"
      >
        {{ page }}
      </button>

      <button
        @click="goPage(currentPage + 1)"
        :disabled="currentPage >= totalPages"
        class="px-3 py-2 rounded-lg text-sm font-medium transition-smooth border border-border"
        :class="currentPage >= totalPages ? 'text-text-secondary opacity-50 cursor-not-allowed' : 'text-text hover:bg-gray-100'"
      >
        下一页 ▶
      </button>
    </div>
  </div>
</template>
