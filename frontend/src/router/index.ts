import { createRouter, createWebHistory } from 'vue-router'
import ETFList from '@/views/ETFList.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'ETFList',
      component: ETFList,
    },
  ],
})

export default router
