<template>
  <div class="container mt-4">
    <h1>Планирование производства</h1>
    <p>Активные заказы и потребность в компонентах (узлы, детали, материалы)</p>

    <div v-if="loading" class="text-center">Загрузка...</div>
    <div v-else>
      <div v-for="plan in plans" :key="plan.orderId" class="card mb-3">
        <div class="card-header">
          <strong>Заказ #{{ plan.orderId }}:</strong> {{ plan.orderCode }} x {{ plan.orderQty }} шт.
        </div>
        <div class="card-body">
          <table class="table table-sm table-bordered">
            <thead>
              <tr>
                <th>Код</th>
                <th>Тип</th>
                <th>Требуется</th>
                <th>На складе</th>
                <th>Дефицит</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="comp in plan.components" :key="comp.code">
                <td>{{ comp.code }}</td>
                <td>{{ comp.type }}</td>
                <td>{{ comp.required }}</td>
                <td>{{ comp.available }}</td>
                <td :class="{ 'text-danger': comp.deficit > 0 }">{{ comp.deficit }}</td>
              </tr>
              <tr v-if="plan.components.length === 0">
                <td colspan="5" class="text-muted">Нет компонентов (изделие не требует сборки или не вложено)</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
      <div v-if="plans.length === 0" class="alert alert-info">Нет открытых заказов.</div>
    </div>
  </div>
</template>

<script>
import api from '@/services/api';

export default {
  data() {
    return {
      plans: [],
      loading: false
    };
  },
  async mounted() {
    this.loading = true;
    try {
      const data = await api.getPlanning();
      this.plans = data;
    } catch (err) {
      console.error(err);
      alert('Ошибка загрузки плана: ' + (err.response?.data?.error || err.message));
    } finally {
      this.loading = false;
    }
  }
};
</script>

<style scoped>
.text-danger {
  font-weight: bold;
}
</style>