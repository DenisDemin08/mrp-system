<template>
  <div class="container mt-4">
    <h1>Складские операции</h1>
    <div class="row">
      <div class="col-md-5">
        <h3>{{ editing ? 'Редактировать операцию' : 'Добавить операцию' }}</h3>
        <form @submit.prevent="saveOperation">
          <div class="mb-3">
            <label class="form-label">Номенклатура</label>
            <select v-model="form.nomenclatureCode" class="form-select" required>
              <option v-for="item in items" :key="item.code" :value="item.code">
                {{ item.code }} - {{ item.type }}
              </option>
            </select>
          </div>
          <div class="mb-3">
            <label class="form-label">Тип операции</label>
            <select v-model="form.operationType" class="form-select" required>
              <option value="Поступление">Поступление</option>
              <option value="Расход">Расход</option>
            </select>
          </div>
          <div class="mb-3">
            <label class="form-label">Количество</label>
            <input type="number" v-model.number="form.quantity" class="form-control" required min="1">
          </div>
          <div class="mb-3">
            <label class="form-label">Дата и время</label>
            <VueDatePicker
              v-model="form.operationTime"
              :enable-time-picker="true"
              :auto-apply="true"
              placeholder="Выберите дату и время"
            />
          </div>
          <button type="submit" class="btn btn-success">{{ editing ? 'Обновить' : 'Создать' }}</button>
          <button v-if="editing" type="button" class="btn btn-secondary ms-2" @click="resetForm">Отмена</button>
        </form>
      </div>

      <div class="col-md-7">
        <h3>История операций</h3>
        <input type="text" v-model="filterCode" class="form-control mb-2" placeholder="Фильтр по коду">
        <table class="table table-sm">
          <thead>
            <tr><th>Код</th><th>Тип</th><th>Кол-во</th><th>Дата</th><th></th></tr>
          </thead>
          <tbody>
            <tr v-for="op in filteredOperations" :key="op.id">
              <td>{{ op.nomenclatureCode }}</td>
              <td>{{ op.operationType }}</td>
              <td>{{ op.quantity }}</td>
              <td>{{ formatDate(op.operationTime) }}</td>
              <td>
                <button class="btn btn-sm btn-primary me-1" @click="editOperation(op)">Edit</button>
                <button class="btn btn-sm btn-danger" @click="deleteOperation(op.id)">Del</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <div class="mt-4">
      <h3>Текущие остатки</h3>
      <table class="table table-bordered">
        <thead><tr><th>Код</th><th>Тип</th><th>Остаток</th></tr></thead>
        <tbody>
          <tr v-for="stock in stocks" :key="stock.code">
            <td>{{ stock.code }}</td><td>{{ stock.type }}</td><td>{{ stock.quantity }}</td>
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
      operations: [],
      stocks: [],
      form: {
        id: null,
        nomenclatureCode: '',
        operationType: 'Поступление',
        quantity: 1,
        operationTime: null, // теперь хранит объект Date
      },
      editing: false,
      filterCode: '',
      isMounted: false
    };
  },
  computed: {
    filteredOperations() {
      if (!this.filterCode) return this.operations;
      return this.operations.filter(op => op.nomenclatureCode.includes(this.filterCode));
    }
  },
  async mounted() {
    this.isMounted = true;
    await this.loadData();
  },
  beforeUnmount() {
    this.isMounted = false;
  },
  methods: {
    async loadData(retryCount = 0) {
      try {
        const [items, operations, stocks] = await Promise.all([
          api.getAll(),
          api.getAllWarehouse(),
          api.getAllStocks()
        ]);
        if (this.isMounted) {
          this.items = items || [];
          this.operations = operations || [];
          this.stocks = stocks || [];
        }
      } catch (error) {
        console.error(`Ошибка загрузки данных (попытка ${retryCount + 1}):`, error);
        if (retryCount < 2 && this.isMounted) {
          setTimeout(() => this.loadData(retryCount + 1), 1000);
        } else if (this.isMounted) {
          alert('Не удалось загрузить данные. Проверьте соединение с сервером.');
        }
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
        operationType: 'Поступление',
        quantity: 1,
        operationTime: null
      };
      this.editing = false;
    },
    editOperation(op) {
      this.form = {
        id: op.id,
        nomenclatureCode: op.nomenclatureCode,
        operationType: op.operationType,
        quantity: op.quantity,
        operationTime: new Date(op.operationTime) // преобразуем строку в Date
      };
      this.editing = true;
    },
    async saveOperation() {
      try {
        const payload = { ...this.form };
        // Если operationTime — объект Date, конвертируем в ISO строку
        if (payload.operationTime) {
          payload.operationTime = payload.operationTime.toISOString();
        } else {
          delete payload.operationTime; // сервер сам подставит текущее время
        }
        if (this.editing) {
          await api.updateWarehouseOperation(this.form.id, payload);
        } else {
          await api.createWarehouseOperation(payload);
        }
        await this.loadData();
        this.resetForm();
      } catch (error) {
        console.error('Ошибка сохранения:', error);
        const errorMsg = error.response?.data?.error || error.message;
        alert('Ошибка: ' + errorMsg);
      }
    },
    async deleteOperation(id) {
      if (!confirm('Удалить операцию?')) return;
      try {
        await api.deleteWarehouseOperation(id);
        await this.loadData();
      } catch (error) {
        console.error(error);
        alert('Ошибка удаления');
      }
    }
  }
};
</script>