<template>
  <div class="container mt-4">
    <h1>Сводное планирование производства</h1>
    <p>Потребность в компонентах (узлы, детали, материалы) по всем открытым заказам</p>

    <div v-if="loading" class="text-center">Загрузка...</div>
    <div v-else>
      <table class="table table-bordered">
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
          <tr v-for="item in items" :key="item.code">
            <td>{{ item.code }}</td>
            <td>{{ item.type }}</td>
            <td>{{ item.required }}</td>
            <td>{{ item.available }}</td>
            <td :class="{ 'text-danger': item.deficit > 0 }">{{ item.deficit }}</td>
          </tr>
          <tr v-if="items.length === 0">
            <td colspan="5" class="text-muted">Нет открытых заказов</td>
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
      loading: false
    };
  },
  async mounted() {
    this.loading = true;
    try {
      const data = await api.getTotalPlanning();
      this.items = data;
    } catch (err) {
      console.error(err);
      alert('Ошибка загрузки сводного плана: ' + (err.response?.data?.error || err.message));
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