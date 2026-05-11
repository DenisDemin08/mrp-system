<template>
  <div class="container mt-4">
    <div class="d-flex justify-content-between align-items-center mb-3 flex-wrap">
      <h1>Сводное планирование производства</h1>
      <div class="d-flex gap-2 align-items-center">
        <div>
          <label class="form-label me-2">Дата расчёта остатков:</label>
          <input type="date" v-model="selectedDate" class="form-control w-auto d-inline-block" :max="today" />
        </div>
        <button class="btn btn-primary" @click="refreshData" :disabled="loading">
          {{ loading ? 'Обновление...' : 'Пересчитать' }}
        </button>
      </div>
    </div>
    <p>Потребность в закупаемых компонентах (детали, материалы) по всем открытым заказам</p>

    <div v-if="loading" class="text-center">Загрузка...</div>
    <div v-else-if="error" class="alert alert-danger">{{ error }}</div>
    <div v-else>
      <table class="table table-bordered">
        <thead>
          <tr>
            <th>Код</th>
            <th>Наименование</th>
            <th>Тип</th>
            <th>Требуется</th>
            <th>На складе (на дату)</th>
            <th>Дефицит</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in items" :key="item.code">
            <td>{{ item.code }}</td>
            <td>{{ item.name || item.code }}</td>
            <td>{{ item.type }}</td>
            <td>{{ item.required }}</td>
            <td>{{ item.available }}</td>
            <td :class="{ 'text-danger': item.deficit > 0 }">{{ item.deficit }}</td>
          </tr>
          <tr v-if="items.length === 0">
            <td colspan="6" class="text-muted">Нет открытых заказов (или все заказы закрыты)</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script>
import api from '@/services/api';

export default {
  data() {
    return {
      items: [],
      loading: false,
      error: null,
      selectedDate: new Date().toISOString().slice(0, 10)
    };
  },
  computed: {
    today() {
      return new Date().toISOString().slice(0, 10);
    }
  },
  mounted() {
    this.refreshData();
  },
  methods: {
    async refreshData() {
      this.loading = true;
      this.error = null;
      try {
        const data = await api.getTotalPlanning(this.selectedDate);
        this.items = Array.isArray(data) ? data : [];
      } catch (err) {
        console.error(err);
        this.error = err.response?.data?.error || err.message || 'Ошибка загрузки';
      } finally {
        this.loading = false;
      }
    }
  }
};
</script>

<style scoped>
.text-danger {
  font-weight: bold;
}
</style>