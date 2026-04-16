import { createRouter, createWebHistory } from 'vue-router'
import DashboardPage from './pages/DashboardPage.vue'
import ProductPage from './pages/ProductPage.vue'
import OrderPage from './pages/OrderPage.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: '/dashboard' },
    { path: '/dashboard', component: DashboardPage },
    { path: '/products', component: ProductPage },
    { path: '/orders', component: OrderPage },
  ],
})
