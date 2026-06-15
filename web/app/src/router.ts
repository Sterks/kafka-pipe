import { createRouter, createWebHistory } from 'vue-router'
import Overview from '@/views/Overview.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'overview', component: Overview },
    {
      path: '/connectors/:name',
      name: 'connector',
      component: () => import('@/views/ConnectorDetail.vue'),
      props: true,
    },
    { path: '/tables', name: 'tables', component: () => import('@/views/Tables.vue') },
    { path: '/logs', name: 'logs', component: () => import('@/views/Logs.vue') },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})
