<template>
  <div class="container mt-4">
    <h1>Управление номенклатурой (MRP)</h1>
    <div class="row">
      <div class="col-md-4">
        <h3>{{ editingItem ? 'Редактировать элемент' : 'Создать элемент' }}</h3>
        <form @submit.prevent="saveItem">
          <div class="mb-3">
            <label for="code" class="form-label">Код (уникальный)</label>
            <input
              type="text"
              class="form-control"
              id="code"
              v-model="form.code"
              required
              :readonly="editingItem"
            />
          </div>
          <div class="mb-3">
            <label for="name" class="form-label">Наименование</label>
            <input
              type="text"
              class="form-control"
              id="name"
              v-model="form.name"
              required
            />
          </div>
          <div class="mb-3">
            <label for="type" class="form-label">Тип</label>
            <input
              type="text"
              class="form-control"
              id="type"
              v-model="form.type"
              required
            />
          </div>
          <div class="mb-3">
            <label for="unit" class="form-label">Единица измерения</label>
            <input
              type="text"
              class="form-control"
              id="unit"
              v-model="form.unit"
              required
            />
          </div>
          <div class="mb-3">
            <label for="quantity" class="form-label">Количество (норма расхода)</label>
            <input
              type="number"
              step="1"
              min="0"
              class="form-control"
              id="quantity"
              v-model.number="form.quantity"
              required
            />
          </div>
          <div class="mb-3">
            <label for="price" class="form-label">Цена</label>
            <input
              type="number"
              step="0.01"
              min="0"
              class="form-control"
              id="price"
              v-model.number="form.price"
              required
            />
          </div>
          <div class="mb-3">
            <label for="manufacturing_time" class="form-label">Время изготовления (часы)</label>
            <input
              type="number"
              step="0.1"
              min="0"
              class="form-control"
              id="manufacturing_time"
              v-model.number="form.manufacturingTime"
            />
          </div>
          <div class="mb-3">
            <label for="parent" class="form-label">Родительский элемент</label>
            <select class="form-select" id="parent" v-model="form.parentCode">
              <option :value="null">-- Корень --</option>
              <option
                v-for="item in items"
                :key="item.id"
                :value="item.code"
                :disabled="item.code === form.code"
              >
                {{ item.code }} - {{ item.name || item.type }}
              </option>
            </select>
          </div>
          <button type="submit" class="btn btn-success">
            {{ editingItem ? 'Обновить' : 'Создать' }}
          </button>
          <button
            type="button"
            class="btn btn-secondary ms-2"
            v-if="editingItem"
            @click="cancelEdit"
          >
            Отмена
          </button>
        </form>
      </div>
      <div class="col-md-8">
        <h3>Дерево номенклатуры</h3>
        <ul v-if="items.length > 0" class="tree-list">
          <NomenclatureNode
            v-for="root in rootItems"
            :key="root.id"
            :item="root"
            :all-items="items"
            @edit="populateForm"
            @delete="confirmDelete"
          />
        </ul>
        <p v-else>Нет элементов. Создайте первый элемент.</p>
      </div>
    </div>
  </div>
</template>

<script>
import api from '@/services/api';
import NomenclatureNode from '@/components/NomenclatureNode.vue';

export default {
  name: 'NomenclatureTree',
  components: { NomenclatureNode },
  data() {
    return {
      items: [],
      form: {
        id: null,
        code: '',
        name: '',
        type: '',
        unit: '',
        quantity: 0,
        price: 0,
        manufacturingTime: null,
        parentCode: null
      },
      editingItem: false,
      abortController: null,
      isMounted: false
    };
  },
  computed: {
    rootItems() {
      return this.items.filter(i => i.parentCode === null);
    }
  },
  mounted() {
    this.isMounted = true;
    this.loadItems();
  },
  beforeUnmount() {
    this.isMounted = false;
    if (this.abortController) {
      this.abortController.abort();
    }
  },
  methods: {
    async loadItems() {
      if (this.abortController) {
        this.abortController.abort();
      }
      this.abortController = new AbortController();

      try {
        const data = await api.getAll({ signal: this.abortController.signal });
        if (this.isMounted && !this.abortController.signal.aborted) {
          this.items = Array.isArray(data) ? data : [];
        }
      } catch (error) {
        if (error.code === 'ERR_CANCELED' ||
            error.message === 'Request aborted' ||
            error.name === 'CanceledError' ||
            error.name === 'AbortError') {
          console.log('Request cancelled');
          return;
        }
        console.error('Ошибка загрузки:', error);
        if (this.isMounted && !this.abortController.signal.aborted) {
          this.items = [];
          alert('Не удалось загрузить данные. Убедитесь, что бэкенд запущен.');
        }
      }
    },
    resetForm() {
      this.form = {
        id: null,
        code: '',
        name: '',
        type: '',
        unit: '',
        quantity: 0,
        price: 0,
        manufacturingTime: null,
        parentCode: null
      };
      this.editingItem = false;
    },
    populateForm(item) {
      this.form = {
        id: item.id,
        code: item.code,
        name: item.name || '',
        type: item.type,
        unit: item.unit,
        quantity: item.quantity,
        price: item.price,
        manufacturingTime: item.manufacturingTime,
        parentCode: item.parentCode
      };
      this.editingItem = true;
    },
    cancelEdit() {
      this.resetForm();
    },
    async saveItem() {
      try {
        if (this.editingItem) {
          await api.update(this.form.id, this.form);
        } else {
          await api.create(this.form);
        }
        await this.loadItems();
        this.resetForm();
      } catch (error) {
        console.error('Ошибка сохранения:', error);
        if (error.response) {
          alert(`Ошибка: ${error.response.data.error || 'Неизвестная ошибка'}`);
        } else if (error.name === 'CanceledError') {
          console.log('Request cancelled');
        } else {
          alert('Не удалось сохранить элемент. Проверьте соединение с сервером.');
        }
      }
    },
    async confirmDelete(id) {
      if (!confirm('Вы уверены, что хотите удалить этот элемент и всех его потомков?')) return;
      try {
        await api.delete(id);
        await this.loadItems();
      } catch (error) {
        console.error('Ошибка удаления:', error);
        if (error.response) {
          alert(`Ошибка сервера: ${error.response.data.error || error.response.status}`);
        } else if (error.request) {
          alert('Сервер не отвечает. Проверьте, запущен ли бэкенд.');
        } else if (error.name === 'CanceledError') {
          console.log('Request cancelled');
        } else {
          alert('Ошибка при удалении: ' + error.message);
        }
      }
    }
  }
};
</script>

<style scoped>
.tree-list {
  list-style: none;
  padding-left: 0;
}
</style>