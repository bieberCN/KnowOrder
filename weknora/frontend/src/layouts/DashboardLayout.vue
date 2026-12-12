<script setup lang="ts">
import CampusNavigation from '@/components/CampusNavigation.vue'
</script>
<template><div class="campus-layout"><CampusNavigation/><main><router-view/></main></div></template>
<style scoped>.campus-layout{display:flex;height:100vh}.campus-layout main{flex:1;min-width:0;overflow:auto}</style>
