<script setup lang="ts">
import { ref, onMounted } from 'vue'
import BarChartIcon from '@/components/BarChartIcon.vue'
import ArrowRightIcon from '@/components/ArrowRightIcon.vue'
import RefreshCwIcon from '@/components/RefreshCwIcon.vue'
import TrendingUpIcon from '@/components/TrendingUpIcon.vue'
import { getETFList, getCompareData, type ETF, type CompareData } from '@/api'

const etfs = ref<ETF[]>([])
const selectedETFs = ref<string[]>([])
const compareData = ref<Map<string, CompareData[]>>(new Map())
const loading = ref(false)

onMounted(async () => {
  try {
    etfs.value = await getETFList()
  } catch {
    console.error('Failed to fetch ETFs')
  }
})

function toggleETF(code: string) {
  const index = selectedETFs.value.indexOf(code)
  if (index > -1) {
    selectedETFs.value.splice(index, 1)
  } else if (selectedETFs.value.length < 4) {
    selectedETFs.value.push(code)
  }
}

async function fetchCompareData() {
  loading.value = true
  compareData.value.clear()
  
  for (const code of selectedETFs.value) {
    try {
      const data = await getCompareData(code)
      compareData.value.set(code, data)
    } catch {
      console.error(`Failed to fetch data for ${code}`)
    }
  }
  
  loading.value = false
}

function getETFName(code: string): string {
  const etf = etfs.value.find((e) => e.code === code)
  return etf?.name || code
}

function getLatestPrice(code: string): number {
  const data = compareData.value.get(code)
  return data?.[0]?.etf_close || 0
}

function getReturnRate(code: string): number {
  const data = compareData.value.get(code)
  if (!data || data.length < 2) return 0
  const latest = data[0].etf_close
  const previous = data[1].etf_close
  return ((latest - previous) / previous) * 100
}
</script>

<template>
  <div class="max-w-7xl mx-auto px-4 py-6">
    <div class="flex items-center justify-between mb-6 animate-fade-in">
      <div>
        <h1 class="text-2xl font-bold text-text">ETF 对比分析</h1>
        <p class="text-text-secondary mt-1">选择最多4只ETF进行对比</p>
      </div>
    </div>

    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4 mb-8">
      <div
        v-for="etf in etfs"
        :key="etf.code"
        class="p-4 rounded-xl border-2 cursor-pointer transition-smooth"
        :class="selectedETFs.includes(etf.code) 
          ? 'border-primary bg-primary/5' 
          : 'border-border hover:border-primary/50 bg-card'"
        @click="toggleETF(etf.code)"
      >
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-lg bg-primary/10 flex items-center justify-center">
            <BarChartIcon class="w-5 h-5 text-primary" />
          </div>
          <div>
            <div class="font-mono font-semibold text-text">{{ etf.code }}</div>
            <div class="text-sm text-text-secondary">{{ etf.name }}</div>
          </div>
        </div>
        <div class="mt-3 flex items-center gap-2 text-xs text-text-secondary">
          <span>{{ etf.index_name }}</span>
        </div>
      </div>
    </div>

    <div v-if="selectedETFs.length >= 2" class="bg-card rounded-xl shadow-sm p-6 animate-slide-up">
      <div class="flex items-center justify-between mb-6">
        <h2 class="text-lg font-semibold text-text">对比结果</h2>
        <button
          @click="fetchCompareData"
          :disabled="loading"
          class="flex items-center gap-2 px-4 py-2 bg-primary text-white rounded-lg hover:bg-primary-hover transition-smooth disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <RefreshCwIcon :class="['w-4 h-4', { 'animate-spin': loading }]" />
          刷新数据
        </button>
      </div>

      <div v-if="loading" class="flex justify-center py-12">
        <div class="w-8 h-8 border-4 border-primary/20 border-t-primary rounded-full animate-spin"></div>
      </div>

      <div v-else class="space-y-6">
        <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
          <div
            v-for="code in selectedETFs"
            :key="code"
            class="p-4 rounded-lg bg-gray-50"
          >
            <div class="text-sm text-text-secondary mb-2">{{ getETFName(code) }}</div>
            <div class="text-2xl font-bold text-text">{{ getLatestPrice(code).toFixed(2) }}</div>
            <div
              class="mt-1 text-sm font-medium"
              :class="getReturnRate(code) >= 0 ? 'text-success' : 'text-danger'"
            >
              {{ getReturnRate(code) >= 0 ? '+' : '' }}{{ getReturnRate(code).toFixed(2) }}%
            </div>
          </div>
        </div>

        <div class="flex items-center justify-center gap-4 py-8 border-y border-border">
          <template v-for="(code, index) in selectedETFs" :key="code">
            <div class="flex items-center gap-2">
              <div class="w-3 h-3 rounded-full" :class="[
                index === 0 ? 'bg-primary' : '',
                index === 1 ? 'bg-success' : '',
                index === 2 ? 'bg-warning' : '',
                index === 3 ? 'bg-secondary' : '',
              ]"></div>
              <span class="font-medium text-text">{{ code }}</span>
            </div>
            <ArrowRightIcon v-if="index < selectedETFs.length - 1" class="w-5 h-5 text-border" />
          </template>
        </div>
      </div>
    </div>

    <div v-else class="bg-card rounded-xl shadow-sm p-12 text-center">
      <TrendingUpIcon class="w-16 h-16 mx-auto text-border mb-4" />
      <p class="text-text-secondary">请选择至少2只ETF进行对比</p>
    </div>
  </div>
</template>