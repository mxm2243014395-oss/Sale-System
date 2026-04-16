<template>
  <div class="card panel">
    <h2>{{ editingProduct ? '编辑商品' : '新增商品' }}</h2>
    <form class="form" @submit.prevent="$emit('submit')">
      <input :value="modelValue.name" placeholder="商品名称" @input="update('name', ($event.target as HTMLInputElement).value)" />
      <textarea :value="modelValue.description" placeholder="商品描述" @input="update('description', ($event.target as HTMLTextAreaElement).value)" />
      <div class="row">
        <input :value="modelValue.price" type="number" min="0" step="0.01" placeholder="价格" @input="update('price', Number(($event.target as HTMLInputElement).value || 0))" />
        <input :value="modelValue.stock" type="number" min="0" placeholder="库存" @input="update('stock', Number(($event.target as HTMLInputElement).value || 0))" />
      </div>
      <div class="form-actions">
        <button class="primary" type="submit">{{ editingProduct ? '保存修改' : '保存商品' }}</button>
        <button v-if="editingProduct" class="secondary" type="button" @click="$emit('cancel')">取消编辑</button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
interface ProductFormModel {
  name: string
  description: string
  price: number
  stock: number
}

const props = defineProps<{
  modelValue: ProductFormModel
  editingProduct: { id: number } | null
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: ProductFormModel): void
  (e: 'submit'): void
  (e: 'cancel'): void
}>()

function update<K extends keyof ProductFormModel>(key: K, value: ProductFormModel[K]) {
  emit('update:modelValue', {
    ...props.modelValue,
    [key]: value,
  })
}
</script>
