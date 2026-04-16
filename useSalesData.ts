import { computed, reactive, ref } from 'vue'
import { api } from '../services/api'

export interface Product { id: number; name: string; description: string; price: number; stock: number }
export interface OrderItem { id: number; orderId: number; productId: number; productName: string; quantity: number; unitPrice: number }
export interface Order { id: number; customerName: string; totalAmount: number; status: string; createdAt?: string }
export interface OrderDetail extends Order { items: OrderItem[] }
export interface ProductFormModel { name: string; description: string; price: number; stock: number }

const products = ref<Product[]>([])
const orders = ref<Order[]>([])
const selectedOrder = ref<OrderDetail | null>(null)
const loading = ref(false)
const message = ref('')
const error = ref('')
const editingProduct = ref<Product | null>(null)
const productForm = reactive<ProductFormModel>({ name: '', description: '', price: 0, stock: 0 })
const orderForm = reactive({ customerName: '', productId: 0, quantity: 1 })
const productQuery = ref('')
const orderQuery = ref('')
const orderStatus = ref('')
const productPage = ref(1)
const productPageSize = ref(10)
const productTotal = ref(0)
const orderPage = ref(1)
const orderPageSize = ref(10)
const orderTotal = ref(0)

const totalSales = computed(() => orders.value.reduce((sum, o) => sum + o.totalAmount, 0))
const productPageCount = computed(() => Math.max(1, Math.ceil(productTotal.value / productPageSize.value)))
const orderPageCount = computed(() => Math.max(1, Math.ceil(orderTotal.value / orderPageSize.value)))

function flash(text: string) {
  message.value = text
  error.value = ''
  window.setTimeout(() => {
    if (message.value === text) message.value = ''
  }, 2200)
}

function resetProductForm() {
  Object.assign(productForm, { name: '', description: '', price: 0, stock: 0 })
  editingProduct.value = null
}

function formatTime(value?: string) {
  if (!value) return '-'
  return new Date(value).toLocaleString('zh-CN', { hour12: false })
}

async function fetchProducts() {
  const res = await api.get('/products', { params: { q: productQuery.value, page: productPage.value, pageSize: productPageSize.value } })
  const data = res.data
  products.value = Array.isArray(data?.items) ? data.items : Array.isArray(data) ? data : []
  productTotal.value = Number(data?.total ?? products.value.length)
  productPage.value = Number(data?.page ?? productPage.value)
  productPageSize.value = Number(data?.pageSize ?? productPageSize.value)
}

async function fetchOrders() {
  const res = await api.get('/orders', { params: { q: orderQuery.value, status: orderStatus.value, page: orderPage.value, pageSize: orderPageSize.value } })
  const data = res.data
  orders.value = Array.isArray(data?.items) ? data.items : Array.isArray(data) ? data : []
  orderTotal.value = Number(data?.total ?? orders.value.length)
  orderPage.value = Number(data?.page ?? orderPage.value)
  orderPageSize.value = Number(data?.pageSize ?? orderPageSize.value)
}

async function refreshAll() {
  loading.value = true
  error.value = ''
  try {
    await Promise.all([fetchProducts(), fetchOrders()])
    if (selectedOrder.value) {
      const refreshed = await api.get(`/orders/${selectedOrder.value.id}`)
      selectedOrder.value = refreshed.data && Array.isArray(refreshed.data.items) ? refreshed.data : null
    }
  } catch (err) {
    console.error('refreshAll failed', err)
    error.value = '接口暂时不可用，当前展示的是前端界面效果。'
  } finally {
    loading.value = false
  }
}

function startEditProduct(product: Product) {
  editingProduct.value = { ...product }
  Object.assign(productForm, {
    name: product.name,
    description: product.description,
    price: product.price,
    stock: product.stock,
  })
  error.value = ''
  flash(`正在编辑商品 #${product.id}`)
}

async function createProduct() {
  if (!productForm.name) {
    error.value = '请输入商品名称'
    return
  }
  try {
    if (editingProduct.value) {
      await api.put(`/products/${editingProduct.value.id}`, productForm)
      flash('商品已更新')
    } else {
      await api.post('/products', productForm)
      flash('商品已创建')
    }
    resetProductForm()
    await refreshAll()
  } catch (err) {
    if (err instanceof Error) {
      console.error('save product failed', err)
    }
    error.value = '保存商品失败，请检查后端是否启动'
  }
}

async function removeProduct(id: number) {
  try {
    await api.delete(`/products/${id}`)
    if (editingProduct.value?.id === id) resetProductForm()
    flash('商品已归档')
    await refreshAll()
  } catch {
    error.value = '归档商品失败，请检查后端是否启动'
  }
}

async function loadOrderDetail(id: number) {
  try {
    const res = await api.get(`/orders/${id}`)
    selectedOrder.value = res.data && Array.isArray(res.data.items) ? res.data : null
  } catch {
    error.value = '加载订单详情失败'
  }
}

async function removeOrder(id: number) {
  try {
    await api.delete(`/orders/${id}`)
    if (selectedOrder.value?.id === id) selectedOrder.value = null
    flash('订单已归档')
    await refreshAll()
  } catch {
    error.value = '归档订单失败，请检查后端是否启动'
  }
}

async function createOrder() {
  if (!orderForm.customerName || !orderForm.productId) {
    error.value = '请填写客户姓名并选择商品'
    return
  }
  try {
    await api.post('/orders', {
      customerName: orderForm.customerName,
      items: [{ productId: orderForm.productId, quantity: orderForm.quantity }],
    })
    orderForm.customerName = ''
    orderForm.productId = 0
    orderForm.quantity = 1
    flash('订单已提交')
    await refreshAll()
  } catch {
    error.value = '下单失败，请确认库存和后端服务'
  }
}

export function useSalesData() {
  return {
    products,
    orders,
    selectedOrder,
    loading,
    message,
    error,
    editingProduct,
    productForm,
    orderForm,
    productQuery,
    orderQuery,
    orderStatus,
    productPage,
    productPageSize,
    productTotal,
    orderPage,
    orderPageSize,
    orderTotal,
    totalSales,
    productPageCount,
    orderPageCount,
    flash,
    resetProductForm,
    formatTime,
    refreshAll,
    startEditProduct,
    createProduct,
    removeProduct,
    loadOrderDetail,
    removeOrder,
    createOrder,
    fetchProducts,
    fetchOrders,
  }
}
