<script setup lang="ts">
import { RouterLink, RouterView } from 'vue-router'
import TrendingUpIcon from '@/components/TrendingUpIcon.vue'
import BarChartIcon from '@/components/BarChartIcon.vue'
import MenuIcon from '@/components/MenuIcon.vue'
import XIcon from '@/components/XIcon.vue'
import { ref } from 'vue'

const mobileMenuOpen = ref(false)

const navItems = [
  { name: 'ETF列表', path: '/', icon: TrendingUpIcon },
  { name: '对比分析', path: '/compare', icon: BarChartIcon },
]
</script>

<template>
  <div class="min-h-screen bg-bg">
    <header class="bg-card border-b border-border sticky top-0 z-50">
      <div class="max-w-7xl mx-auto px-4 py-4">
        <div class="flex items-center justify-between">
          <RouterLink to="/" class="flex items-center gap-3">
            <div class="w-10 h-10 rounded-xl bg-gradient-to-br from-primary to-primary-hover flex items-center justify-center">
              <TrendingUpIcon class="w-5 h-5 text-white" />
            </div>
            <span class="text-xl font-bold text-text">ETF Analyzer</span>
          </RouterLink>

          <nav class="hidden md:flex items-center gap-1">
            <RouterLink
              v-for="item in navItems"
              :key="item.path"
              :to="item.path"
              class="px-4 py-2 rounded-lg font-medium transition-smooth"
              :class="$route.path === item.path 
                ? 'bg-primary text-white' 
                : 'text-text-secondary hover:text-text hover:bg-gray-100'"
            >
              <span class="flex items-center gap-2">
                <component :is="item.icon" class="w-4 h-4" />
                {{ item.name }}
              </span>
            </RouterLink>
          </nav>

          <button
            @click="mobileMenuOpen = !mobileMenuOpen"
            class="md:hidden p-2 rounded-lg hover:bg-gray-100 transition-smooth"
          >
            <MenuIcon v-if="!mobileMenuOpen" class="w-6 h-6 text-text" />
            <XIcon v-else class="w-6 h-6 text-text" />
          </button>
        </div>

        <div
          v-if="mobileMenuOpen"
          class="md:hidden mt-4 pb-2 animate-slide-up"
        >
          <nav class="flex flex-col gap-1">
            <RouterLink
              v-for="item in navItems"
              :key="item.path"
              :to="item.path"
              class="px-4 py-3 rounded-lg font-medium transition-smooth"
              :class="$route.path === item.path 
                ? 'bg-primary text-white' 
                : 'text-text-secondary hover:text-text hover:bg-gray-100'"
              @click="mobileMenuOpen = false"
            >
              <span class="flex items-center gap-2">
                <component :is="item.icon" class="w-4 h-4" />
                {{ item.name }}
              </span>
            </RouterLink>
          </nav>
        </div>
      </div>
    </header>

    <main class="pb-8">
      <RouterView v-slot="{ Component }">
        <transition name="fade" mode="out-in">
          <component :is="Component" />
        </transition>
      </RouterView>
    </main>

    <footer class="bg-card border-t border-border py-6">
      <div class="max-w-7xl mx-auto px-4 text-center text-text-secondary text-sm">
        <p>ETF Analyzer - A股ETF数据收集与分析工具</p>
      </div>
    </footer>
  </div>
</template>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}

.fade-enter-from {
  opacity: 0;
  transform: translateY(10px);
}

.fade-leave-to {
  opacity: 0;
  transform: translateY(-10px);
}
</style>