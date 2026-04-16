<template>
  <section class="workspace-section">
    <StatsCards
      :product-count="products.length"
      :order-count="orders.length"
      :total-sales="totalSales"
    />
    <div class="card panel">
      <div class="panel-header">
        <h2>仪表盘</h2>
        <span class="panel-badge">Overview</span>
      </div>
      <p class="subtitle compact">这里可以放置销售趋势、库存预警、订单增长和关键指标图表。当前先保留为企业后台首页骨架，便于后续接入图表和权限模块。</p>
    </div>
  </section>
</template>

<script setup lang="ts">
import StatsCards from '../components/StatsCards.vue'
import { useSalesData } from '../composables/useSalesData'

const {
  products,
  orders,
  totalSales,
} = useSalesData()
</script>
