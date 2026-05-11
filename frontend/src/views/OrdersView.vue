<template>
  <div class="container mt-4">
    <h1>Заказы</h1>
    <div class="row">
      <div class="col-md-5">
        <h3>{{ editing ? 'Редактировать заказ' : 'Создать заказ' }}</h3>
        <form @submit.prevent="saveOrder">
          <div class="mb-3">
            <label class="form-label">Номенклатура</label>
            <select v-model="form.nomenclatureCode" class="form-select" required>
              <option v-for="item in availableItems" :key="item.code" :value="item.code">
                {{ item.code }} - {{ item.type }} ({{ item.unit }})
              </option>
            </select>
          </div>
          <div class="mb-3">
            <label class="form-label">Количество</label>
            <input type="number" v-model.number="form.quantity" class="form-control" required min="1">
          </div>
          <div class="mb-3">
            <label class="form-label">Дата заказа</label>
            <VueDatePicker
              v-model="form.orderDate"
              :enable-time-picker="true"
              :auto-apply="true"
              placeholder="Выберите дату и время"
            ></VueDatePicker>
          </div>
          <div class="mb-3">
            <label class="form-label">Требуемая дата</label>
            <VueDatePicker
              v-model="form.requiredDate"
              :enable-time-picker="true"
              :auto-apply="true"
              placeholder="Выберите дату и время"
            ></VueDatePicker>
          </div>
          <div class="mb-3">
            <label class="form-label">Статус</label>
            <select v-model="form.status" class="form-select">
              <option value="Открыт">Открыт</option>
              <option value="Закрыт">Закрыт</option>
            </select>
          </div>
          <button type="submit" class="btn btn-success">{{ editing ? 'Обновить' : 'Создать' }}</button>
          <button v-if="editing" type="button" class="btn btn-secondary ms-2" @click="resetForm">Отмена</button>
        </form>
      </div>
      <div class="col-md-7">
        <h3>Список заказов</h3>
        <div class="mb-2">
          <label class="form-label me-2">Фильтр по статусу:</label>
          <select v-model="statusFilter" class="form-select w-auto d-inline-block">
            <option value="">Все</option>
            <option value="Открыт">Открыт</option>
            <option value="Закрыт">Закрыт</option>
          </select>
        </div>
        <table class="table table-sm table-bordered">
          <thead>
            <tr>
              <th>ID</th>
              <th>Код</th>
              <th>Кол-во</th>
              <th>Дата заказа</th>
              <th>Требуемая дата</th>
              <th>Статус</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="order in filteredOrders" :key="order.id">
              <td>{{ order.id }}</td>
              <td>{{ order.nomenclatureCode }}</td>
              <td>{{ order.quantity }}</td>
              <td>{{ formatDate(order.orderDate) }}</td>
              <td>{{ formatDate(order.requiredDate) }}</td>
              <td>{{ order.status }}</td>
              <td>
                <button class="btn btn-sm btn-primary me-1" @click="editOrder(order)">Edit</button>
                <button class="btn btn-sm btn-danger" @click="deleteOrder(order.id)">Del</button>
              </td>
            </tr>
            <tr v-if="filteredOrders.length === 0">
              <td colspan="7" class="text-muted">Нет заказов</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script>
import api from '@/services/api';

// Запрещённые для заказа коды
const FORBIDDEN_ORDER_CODES = ['011', '012', '003', '004'];

export default {
  data() {
    return {
      orders: [],
      allItems: [],
      form: {
        id: null,
        nomenclatureCode: '',
        quantity: 1,
        orderDate: null,
        requiredDate: null,
        status: 'Открыт'
      },
      editing: false,
      statusFilter: ''
    };
  },
  computed: {
    availableItems() {
      return (this.allItems || []).filter(i => i.type !== 'материал' && !FORBIDDEN_ORDER_CODES.includes(i.code));
    },
    filteredOrders() {
      // Защита: убедимся, что orders - массив
      const ordersList = Array.isArray(this.orders) ? this.orders : [];
      if (!this.statusFilter) return ordersList;
      return ordersList.filter(o => o.status === this.statusFilter);
    }
  },
  async mounted() {
    await this.loadData();
  },
  methods: {
    async loadData() {
      try {
        const ordersData = await api.getAllOrders();
        this.orders = Array.isArray(ordersData) ? ordersData : [];
        const itemsData = await api.getAll();
        this.allItems = Array.isArray(itemsData) ? itemsData : [];
      } catch (e) {
        console.error(e);
        alert('Ошибка загрузки данных');
        this.orders = [];
        this.allItems = [];
      }
    },
    formatDate(dateStr) {
      if (!dateStr) return '';
      return new Date(dateStr).toLocaleString();
    },
    resetForm() {
      this.form = {
        id: null,
        nomenclatureCode: '',
        quantity: 1,
        orderDate: null,
        requiredDate: null,
        status: 'Открыт'
      };
      this.editing = false;
    },
    editOrder(order) {
      this.form = {
        id: order.id,
        nomenclatureCode: order.nomenclatureCode,
        quantity: order.quantity,
        orderDate: this.toLocalDatetime(order.orderDate),
        requiredDate: this.toLocalDatetime(order.requiredDate),
        status: order.status
      };
      this.editing = true;
    },
    toLocalDatetime(isoString) {
      if (!isoString) return null;
      return new Date(isoString);
    },
    formatDateForServer(date) {
      if (!date) return null;
      if (date instanceof Date) {
        return date.toISOString();
      }
      return date;
    },
    async saveOrder() {
      try {
        const payload = { ...this.form };
        payload.orderDate = this.formatDateForServer(payload.orderDate);
        payload.requiredDate = this.formatDateForServer(payload.requiredDate);

        if (this.editing) {
          await api.updateOrder(this.form.id, payload);
        } else {
          await api.createOrder(payload);
        }
        await this.loadData();
        this.resetForm();
      } catch (e) {
        console.error(e);
        alert('Ошибка: ' + (e.response?.data?.error || e.message));
      }
    },
    async deleteOrder(id) {
      if (!confirm('Удалить заказ?')) return;
      try {
        await api.deleteOrder(id);
        await this.loadData();
      } catch (e) {
        console.error(e);
        alert('Ошибка удаления');
      }
    }
  }
};
</script>

<style scoped>
</style>