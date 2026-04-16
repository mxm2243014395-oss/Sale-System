<template>
  <section class="grid stats">
    <article class="card stat">
      <strong>{{ productCount }}</strong>
      <span>商品数量</span>
    </article>
    <article class="card stat">
      <strong>{{ orderCount }}</strong>
      <span>订单数量</span>
    </article>
    <article class="card stat">
      <strong>¥ {{ totalSales.toFixed(2) }}</strong>
      <span>累计销售额</span>
    </article>
  </section>
</template>

<script setup lang="ts">
defineProps<{
  productCount: number
  orderCount: number
  totalSales: number
}>()
</script>
