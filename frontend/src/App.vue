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
            <li class="nav-item">
              <a class="nav-link" :class="{ active: currentTab === 'orders' }" @click="currentTab = 'orders'">Заказы</a>
            </li>
            <li class="nav-item">
              <a class="nav-link" :class="{ active: currentTab === 'planning' }" @click="currentTab = 'planning'">Планирование</a>
            </li>
          </ul>
        </div>
      </div>
    </nav>

    <keep-alive>
      <NomenclatureTree v-if="currentTab === 'tree'" />
      <WarehouseView v-else-if="currentTab === 'warehouse'" />
      <OrdersView v-else-if="currentTab === 'orders'" />
      <PlanningView v-else-if="currentTab === 'planning'" />
    </keep-alive>
  </div>
</template>

<script>
import NomenclatureTree from './views/NomenclatureTree.vue';
import WarehouseView from './views/WarehouseView.vue';
import OrdersView from './views/OrdersView.vue';
import PlanningView from './views/PlanningView.vue';

export default {
  components: { NomenclatureTree, WarehouseView, OrdersView, PlanningView },
  data() {
    return {
      currentTab: 'tree'
    };
  }
};
</script>