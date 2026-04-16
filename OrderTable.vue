<template>
  <div class="card panel">
    <div class="panel-header">
      <h2>订单列表</h2>
      <span class="panel-badge">{{ items.length }} orders</span>
    </div>
    <table>
      <thead><tr><th>ID</th><th>客户</th><th>金额</th><th>状态</th><th>操作</th></tr></thead>
      <tbody>
        <tr v-for="o in items" :key="o.id" :class="{ selected: selectedId === o.id }">
          <td>{{ o.id }}</td><td>{{ o.customerName }}</td><td>¥{{ o.totalAmount.toFixed(2) }}</td><td>{{ o.status }}</td>
          <td class="actions"><button class="text-btn" @click="$emit('detail', o.id)">详情</button><button class="text-btn danger" @click="$emit('remove', o.id)">归档</button></td>
        </tr>
        <tr v-if="!items.length"><td colspan="5" class="empty">暂无订单记录</td></tr>
      </tbody>
    </table>
  </div>
</template>

<script setup lang="ts">
interface Order {
  id: number
  customerName: string
  totalAmount: number
  status: string
}

defineProps<{
  items: Order[]
  selectedId: number | null
}>()

defineEmits<{
  (e: 'detail', id: number): void
  (e: 'remove', id: number): void
}>()
</script>
