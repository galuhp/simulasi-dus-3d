import { createRouter, createWebHistory } from 'vue-router'
import SimulatorView from '../views/SimulatorView.vue'
import MyQuotationsView from '../views/MyQuotationsView.vue'
import MyOrdersView from '../views/MyOrdersView.vue'
import AdminView from '../views/AdminView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'simulator', component: SimulatorView },
    { path: '/penawaran', name: 'quotations', component: MyQuotationsView },
    { path: '/pesanan', name: 'orders', component: MyOrdersView },
    { path: '/admin', name: 'admin', component: AdminView }
  ]
})

export default router
