<script setup lang="ts">
import { ref, onMounted } from 'vue'
import SearchIcon from '@/components/SearchIcon.vue'
import ArrowUpDownIcon from '@/components/ArrowUpDownIcon.vue'
import TrendingUpIcon from '@/components/TrendingUpIcon.vue'
import DollarSignIcon from '@/components/DollarSignIcon.vue'
import { getETFList, type ETF } from '@/api'

const etfs = ref<ETF[]>([])
const loading = ref(true)
const searchQuery = ref('')
const sortBy = ref<'code' | 'fee_ratio'>('code')
const sortOrder = ref<'asc' | 'desc'>('asc')

const filteredETFs = ref<ETF[]>([])

onMounted(async () => {
  loading.value = true
  try {
    etfs.value = await getETFList()
    filteredETFs.value = etfs.value
  } catch {
    console.error('Failed to fetch ETFs')
  } finally {
    loading.value = false
  }
})

function handleSearch() {
  const query = searchQuery.value.toLowerCase()
  filteredETFs.value = etfs.value.filter(
    (etf) =>
      etf.code.toLowerCase().includes(query) ||
      etf.name.toLowerCase().includes(query) ||
      etf.index_name.toLowerCase().includes(query)
  )
}

function toggleSort(key: 'code' | 'fee_ratio') {
  if (sortBy.value === key) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortBy.value = key
    sortOrder.value = 'asc'
  }
  filteredETFs.value.sort((a, b) => {
    const aVal = a[key]
    const bVal = b[key]
    if (sortOrder.value === 'asc') {
      return aVal > bVal ? 1 : -1
    }
    return aVal < bVal ? 1 : -1
  })
}

function formatFee(fee: number): string {
  return (fee * 100).toFixed(2) + '%'
}
</script>

<template>
  <div class="max-w-7xl mx-auto px-4 py-6">
    <div class="flex items-center justify-between mb-6 animate-fade-in">
      <div>
        <h1 class="text-2xl font-bold text-text">ETF 列表</h1>
        <p class="text-text-secondary mt-1">共 {{ filteredETFs.length }} 只 ETF</p>
      </div>
      <div class="relative">
        <SearchIcon class="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-text-secondary" />
        <input
          v-model="searchQuery"
          @input="handleSearch"
          type="text"
          placeholder="搜索代码、名称或指数..."
          class="pl-10 pr-4 py-2 border border-border rounded-lg focus:outline-none focus:ring-2 focus:ring-primary/50 w-64 transition-smooth"
        />
      </div>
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
            <th class="px-6 py-4 text-left text-sm font-semibold text-text-secondary">管理费</th>
            <th class="px-6 py-4 text-left text-sm font-semibold text-text-secondary">托管费</th>
            <th class="px-6 py-4 text-left text-sm font-semibold text-text-secondary">发行商</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          <tr
            v-for="etf in filteredETFs"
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
            </td>
            <td class="px-6 py-4 text-text-secondary">{{ formatFee(etf.management_fee) }}</td>
            <td class="px-6 py-4 text-text-secondary">{{ formatFee(etf.custody_fee) }}</td>
            <td class="px-6 py-4 text-text-secondary">{{ etf.issuer }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="!loading && filteredETFs.length === 0" class="text-center py-12 text-text-secondary">
      暂无数据
    </div>
  </div>
</template>