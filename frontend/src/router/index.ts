import { createRouter, createWebHistory } from 'vue-router'
import ETFList from '@/views/ETFList.vue'
import ETFCompare from '@/views/ETFCompare.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'ETFList',
      component: ETFList,
    },
    {
      path: '/compare',
      name: 'ETFCompare',
      component: ETFCompare,
    },
  ],
})

export default router