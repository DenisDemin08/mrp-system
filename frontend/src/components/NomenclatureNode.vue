<template>
  <li>
    <div class="node-item d-flex align-items-center">
      <span @click="toggle" class="toggle me-2" v-if="hasChildren">
        {{ expanded ? '▼' : '►' }}
      </span>
      <span class="node-name fw-bold me-2">{{ item.code }} - {{ item.name || item.type }}</span>
      <span class="badge bg-secondary me-2">{{ item.unit }}</span>
      <span class="me-2">Кол-во: {{ item.quantity }}</span>
      <span class="me-2">Цена: {{ item.price }}</span>
      <span v-if="item.manufacturingTime" class="me-2">Время: {{ item.manufacturingTime }} ч</span>
      <button class="btn btn-sm btn-primary me-1" @click="editItem">Edit</button>
      <button class="btn btn-sm btn-danger" @click="deleteItem">Delete</button>
    </div>
    <ul v-if="expanded && hasChildren" class="children-list">
      <NomenclatureNode
        v-for="child in children"
        :key="child.id"
        :item="child"
        :all-items="allItems"
        @edit="$emit('edit', $event)"
        @delete="$emit('delete', $event)"
      />
    </ul>
  </li>
</template>

<script>
export default {
  name: 'NomenclatureNode',
  props: {
    item: Object,
    allItems: Array
  },
  emits: ['edit', 'delete'],
  data() {
    return {
      expanded: true
    };
  },
  computed: {
    children() {
      return this.allItems.filter(i => i.parentCode === this.item.code);
    },
    hasChildren() {
      return this.children.length > 0;
    }
  },
  methods: {
    toggle() {
      this.expanded = !this.expanded;
    },
    editItem() {
      this.$emit('edit', this.item);
    },
    deleteItem() {
      this.$emit('delete', this.item.id);
    }
  }
};
</script>

<style scoped>
.node-item {
  margin: 5px 0;
  padding: 5px;
  background-color: #f8f9fa;
  border-radius: 4px;
}
.toggle {
  cursor: pointer;
  display: inline-block;
  width: 20px;
}
.children-list {
  list-style: none;
  padding-left: 20px;
}
</style>