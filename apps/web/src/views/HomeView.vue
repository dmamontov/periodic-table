<script setup lang="ts">
import AppHeader from '../components/layout/AppHeader.vue';
import AppFooter from '../components/layout/AppFooter.vue';
import PeriodicTable from '../components/table/PeriodicTable.vue';
import CollectionPanel from '../components/collection/CollectionPanel.vue';
</script>

<template>
  <div class="catalog-page">
    <AppHeader />
    <PeriodicTable />
    <AppFooter />
  </div>
  <CollectionPanel />
</template>
