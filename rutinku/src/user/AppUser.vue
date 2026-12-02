<script setup>
import { computed } from "vue"
import { useRoute } from "vue-router"
import UserHeader from "./components/UserHeader.vue"

const route = useRoute()

const showHeader = computed(() => route.name !== "user-login")
</script>

<template>
  <div v-if="showHeader" class="user-shell">
    <UserHeader />
    <main class="user-content">
      <router-view />
    </main>
  </div>
  <router-view v-else />
</template>

<style scoped>
.user-shell {
  min-height: 100vh;
  padding: 32px 48px 64px;
}

.user-content {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

@media (max-width: 960px) {
  .user-shell {
    padding: 24px;
  }
}
</style>
