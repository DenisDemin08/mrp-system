<template>
  <div id="app">
    <nav class="navbar navbar-expand-lg navbar-light bg-light mb-3">
      <div class="container">
        <a class="navbar-brand" href="#">MRP система</a>
        <div class="collapse navbar-collapse">
          <ul class="navbar-nav me-auto">
            <li class="nav-item">
              <a class="nav-link" :class="{ active: currentTab === 'tree' }" @click="currentTab = 'tree'">Номенклатура</a>
            </li>
            <li class="nav-item">
              <a class="nav-link" :class="{ active: currentTab === 'warehouse' }" @click="currentTab = 'warehouse'">Склад</a>
            </li>
          </ul>
        </div>
      </div>
    </nav>
    <NomenclatureTree v-if="currentTab === 'tree'" />
    <WarehouseView v-else />
  </div>
</template>

<script>
import NomenclatureTree from './views/NomenclatureTree.vue';
import WarehouseView from './views/WarehouseView.vue';

export default {
  name: 'App',
  components: { NomenclatureTree, WarehouseView },
  data() {
    return {
      currentTab: 'tree'
    };
  }
};
</script>