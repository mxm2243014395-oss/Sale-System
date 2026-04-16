<template>
  <section class="workspace-section">
    <StatsCards
      :product-count="products.length"
      :order-count="orders.length"
      :total-sales="totalSales"
    />

    <div class="card panel toolbar">
      <div class="toolbar-row">
        <input v-model.trim="orderQuery" placeholder="搜索客户姓名" @keyup.enter="refreshAll" />
        <select v-model="orderStatus">
          <option value="">全部状态</option>
          <option value="paid">paid</option>
          <option value="pending">pending</option>
          <option value="cancelled">cancelled</option>
        </select>
        <button class="secondary" @click="refreshAll">查询</button>
      </div>
    </div>

    <OrderTable
      :items="orders"
      :selected-id="selectedOrder?.id ?? null"
      @detail="loadOrderDetail"
      @remove="removeOrder"
    />

    <OrderDetailPanel :order="selectedOrder" :format-time="formatTime" />
  </section>
</template>

<script setup lang="ts">
import StatsCards from '../components/StatsCards.vue'
import OrderTable from '../components/OrderTable.vue'
import OrderDetailPanel from '../components/OrderDetailPanel.vue'
import { useSalesData } from '../composables/useSalesData'

const {
  products,
  orders,
  selectedOrder,
  totalSales,
  formatTime,
  loadOrderDetail,
  removeOrder,
  orderQuery,
  orderStatus,
  refreshAll,
} = useSalesData()
</script>
