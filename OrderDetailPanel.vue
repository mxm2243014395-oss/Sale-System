<template>
  <div class="card panel" v-if="order">
    <div class="panel-header">
      <h2>订单详情</h2>
      <span class="panel-badge">#{{ order.id }}</span>
    </div>
    <div class="detail-meta">
      <div><span>客户</span><strong>{{ order.customerName }}</strong></div>
      <div><span>状态</span><strong>{{ order.status }}</strong></div>
      <div><span>总额</span><strong>¥{{ order.totalAmount.toFixed(2) }}</strong></div>
      <div><span>时间</span><strong>{{ formatTime(order.createdAt) }}</strong></div>
    </div>
    <table>
      <thead><tr><th>商品</th><th>数量</th><th>单价</th><th>小计</th></tr></thead>
      <tbody>
        <tr v-for="item in order.items" :key="item.id">
          <td>{{ item.productName }}</td><td>{{ item.quantity }}</td><td>¥{{ item.unitPrice.toFixed(2) }}</td><td>¥{{ (item.unitPrice * item.quantity).toFixed(2) }}</td>
        </tr>
      </tbody>
    </table>
  </div>
  <div class="card panel hint-card" v-else>
    <h2>订单详情</h2>
    <p class="subtitle compact">请选择右侧订单中的“详情”查看当前订单的商品明细、下单时间与金额。</p>
  </div>
</template>

<script setup lang="ts">
interface OrderItem {
  id: number
  orderId: number
  productId: number
  productName: string
  quantity: number
  unitPrice: number
}
interface OrderDetail {
  id: number
  customerName: string
  totalAmount: number
  status: string
  createdAt?: string
  items: OrderItem[]
}

defineProps<{
  order: OrderDetail | null
  formatTime: (value?: string) => string
}>()
</script>
