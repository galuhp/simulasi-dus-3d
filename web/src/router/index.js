import { createRouter, createWebHistory } from 'vue-router'
import SimulatorView from '../views/SimulatorView.vue'
import MyQuotationsView from '../views/MyQuotationsView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'simulator', component: SimulatorView },
    { path: '/penawaran', name: 'quotations', component: MyQuotationsView }
  ]
})

export default router
