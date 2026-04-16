<template>
  <div class="card panel">
    <div class="panel-header">
      <h2>商品列表</h2>
      <span class="panel-badge">{{ items.length }} items</span>
    </div>
    <table>
      <thead><tr><th>ID</th><th>名称</th><th>价格</th><th>库存</th><th>操作</th></tr></thead>
      <tbody>
        <tr v-for="p in items" :key="p.id" :class="{ active: editingId === p.id }">
          <td>{{ p.id }}</td><td>{{ p.name }}</td><td>¥{{ p.price.toFixed(2) }}</td><td>{{ p.stock }}</td>
          <td class="actions">
            <button class="text-btn" @click="$emit('edit', p)">编辑</button>
            <button class="text-btn danger" @click="$emit('remove', p.id)">删除</button>
          </td>
        </tr>
        <tr v-if="!items.length"><td colspan="5" class="empty">暂无商品，请先新增商品</td></tr>
      </tbody>
    </table>
  </div>
</template>

<script setup lang="ts">
interface Product {
  id: number
  name: string
  description: string
  price: number
  stock: number
}

defineProps<{
  items: Product[]
  editingId: number | null
}>()

defineEmits<{
  (e: 'edit', product: Product): void
  (e: 'remove', id: number): void
}>()
</script>
