<template>
  <section class="workspace-section">
    <StatsCards
      :product-count="products.length"
      :order-count="orders.length"
      :total-sales="totalSales"
    />

    <div class="card panel toolbar">
      <div class="toolbar-row">
        <input v-model.trim="productQuery" placeholder="搜索商品名称或描述" @keyup.enter="refreshAll" />
        <button class="secondary" @click="refreshAll">查询</button>
      </div>
    </div>

    <div class="grid two-cols">
      <ProductForm
        v-model="productForm"
        :editing-product="editingProduct"
        @submit="createProduct"
        @cancel="resetProductForm"
      />

      <div class="card panel">
        <h2>快速下单</h2>
        <form class="form" @submit.prevent="createOrder">
          <input v-model.trim="orderForm.customerName" placeholder="客户姓名" />
          <select v-model.number="orderForm.productId">
            <option :value="0" disabled>选择商品</option>
            <option v-for="p in products" :key="p.id" :value="p.id">{{ p.name }} - ¥{{ p.price.toFixed(2) }}</option>
          </select>
          <input v-model.number="orderForm.quantity" type="number" min="1" placeholder="购买数量" />
          <button class="primary" type="submit">提交订单</button>
        </form>
      </div>
    </div>

    <ProductTable
      :items="products"
      :editing-id="editingProduct?.id ?? null"
      @edit="startEditProduct"
      @remove="removeProduct"
    />
  </section>
</template>

<script setup lang="ts">
import StatsCards from '../components/StatsCards.vue'
import ProductForm from '../components/ProductForm.vue'
import ProductTable from '../components/ProductTable.vue'
import { useSalesData } from '../composables/useSalesData'

const {
  products,
  orders,
  totalSales,
  productForm,
  orderForm,
  editingProduct,
  productQuery,
  resetProductForm,
  startEditProduct,
  createProduct,
  removeProduct,
  createOrder,
  refreshAll,
} = useSalesData()
</script>
