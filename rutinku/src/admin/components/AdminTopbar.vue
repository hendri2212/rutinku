<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from "vue"
import { useRouter } from "vue-router"
import { getProfile, logoutAndRedirect } from "../../shared/auth"

const props = defineProps({
  kicker: { type: String, default: "" },
  title: { type: String, default: "" },
  subtitle: { type: String, default: "" },
})

const router = useRouter()
const profile = ref(null)
const isMenuOpen = ref(false)
const apiBase = import.meta.env.VITE_API_BASE_URL || "http://localhost:8080"

const loadProfile = () => {
  profile.value = getProfile("admin")
}

const displayName = computed(() => profile.value?.display_name || "Parent Admin")
const roleLabel = computed(() => {
  const role = profile.value?.role
  if (role === "PARENT") return "Parent Admin"
  if (role === "CHILD") return "Child"
  return "Admin"
})
const avatarUrl = computed(() => profile.value?.avatar_url || "")
const avatarText = computed(() => {
  const name = displayName.value.trim()
  if (!name) return "AD"
  const parts = name.split(" ").filter(Boolean)
  const letters = parts.slice(0, 2).map((part) => part[0])
  return letters.join("").toUpperCase()
})

const toggleMenu = () => {
  isMenuOpen.value = !isMenuOpen.value
}

const closeMenu = () => {
  isMenuOpen.value = false
}

const handleDocumentClick = (event) => {
  const target = event.target
  if (!(target instanceof HTMLElement)) return
  if (target.closest(".menu")) return
  closeMenu()
}

const handleLogout = async () => {
  await logoutAndRedirect({ portal: "admin", apiBase, router })
}

const goToChildAccount = async () => {
  closeMenu()
  await router.push({ name: "admin-tambah-akun-anak" })
}

const goToRewards = () => {
  closeMenu()
}

const goToFamilySettings = () => {
  closeMenu()
  router.push({ name: "admin-pengaturan-keluarga" })
}

onMounted(() => {
  loadProfile()
  window.addEventListener("storage", loadProfile)
  document.addEventListener("click", handleDocumentClick)
})

onBeforeUnmount(() => {
  window.removeEventListener("storage", loadProfile)
  document.removeEventListener("click", handleDocumentClick)
})
</script>

<template>
  <header class="topbar">
    <div class="brand">
      <span class="brand-dot"></span>
      <div>
        <p v-if="kicker" class="brand-kicker">{{ kicker }}</p>
        <h1>{{ title }}</h1>
        <p v-if="subtitle" class="brand-subtitle">{{ subtitle }}</p>
      </div>
    </div>
    <div class="profile menu">
      <button class="profile-trigger" type="button" @click="toggleMenu">
        <span class="avatar">
          <img v-if="avatarUrl" :src="avatarUrl" :alt="displayName" />
          <span v-else>{{ avatarText }}</span>
        </span>
        <span class="profile-meta">
          <span class="profile-name">{{ displayName }}</span>
          <span class="profile-role">{{ roleLabel }}</span>
        </span>
      </button>
      <div class="menu-panel" :class="{ open: isMenuOpen }">
        <button class="menu-item" type="button" @click="goToChildAccount">Tambah Akun Anak</button>
        <button class="menu-item" type="button" @click="goToRewards">Kelola Reward</button>
        <button class="menu-item" type="button" @click="goToFamilySettings">Pengaturan Keluarga</button>
        <button class="menu-item danger" type="button" @click="handleLogout">Logout</button>
      </div>
    </div>
  </header>
</template>

<style scoped>
.topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 32px;
  gap: 16px;
}

.brand {
  display: flex;
  align-items: center;
  gap: 16px;
}

.brand-dot {
  width: 16px;
  height: 16px;
  border-radius: 999px;
  background: linear-gradient(140deg, #ffb677, #ffd7a8);
  box-shadow: 0 0 0 6px #fff3e5;
}

.brand-kicker {
  font-size: 0.85rem;
  text-transform: uppercase;
  letter-spacing: 2px;
  color: #8a7d6c;
  margin: 0 0 4px;
}

.brand h1 {
  font-family: "Baloo 2", cursive;
  font-size: 2.4rem;
  margin: 0;
}

.brand-subtitle {
  margin: 8px 0 0;
  color: #5b5e6a;
  max-width: 520px;
}

.profile {
  display: flex;
  align-items: center;
  gap: 12px;
  background: #ffffffcc;
  padding: 10px 16px;
  border-radius: 20px;
  box-shadow: 0 10px 30px rgba(61, 64, 90, 0.08);
}

.menu {
  position: relative;
}

.menu-panel {
  position: absolute;
  right: 0;
  top: calc(100% + 10px);
  background: #ffffff;
  border-radius: 14px;
  padding: 8px;
  min-width: 200px;
  box-shadow: 0 18px 40px rgba(31, 36, 55, 0.18);
  opacity: 0;
  transform: translateY(-8px);
  pointer-events: none;
  transition: opacity 0.2s ease, transform 0.2s ease;
  z-index: 5;
}

.menu-panel.open {
  opacity: 1;
  transform: translateY(0);
  pointer-events: auto;
}

.menu-item {
  width: 100%;
  border: none;
  background: transparent;
  text-align: left;
  padding: 10px 12px;
  border-radius: 10px;
  cursor: pointer;
  font-size: 0.92rem;
}

.menu-item:hover {
  background: #f3f0ff;
}

.menu-item.danger {
  color: #b1341f;
}

.menu-item.danger:hover {
  background: #ffe8e1;
}

.avatar {
  width: 42px;
  height: 42px;
  border-radius: 14px;
  background: linear-gradient(160deg, #c3c9ff, #ffc6dd);
  color: #2c2f45;
  display: grid;
  place-items: center;
  font-weight: 700;
  overflow: hidden;
}

.avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.profile-trigger {
  display: inline-flex;
  align-items: center;
  gap: 12px;
  background: transparent;
  border: none;
  padding: 0;
  cursor: pointer;
}

.profile-meta {
  line-height: 1.1;
  background: transparent;
  border: none;
  padding: 0;
  text-align: left;
  display: flex;
  flex-direction: column;
  gap: 2px;
  cursor: pointer;
}

.profile-name {
  margin: 0;
  font-weight: 700;
}

.profile-role {
  margin: 0;
  font-size: 0.85rem;
  color: #6c6f7a;
}

@media (max-width: 960px) {
  .topbar {
    flex-direction: column;
    align-items: flex-start;
  }
}

@media (max-width: 720px) {
  .topbar {
    flex-direction: row;
    align-items: center;
  }

  .brand-kicker {
    display: none;
  }

  .brand h1 {
    font-size: 1.6rem;
  }

  .brand-subtitle {
    display: none;
  }

  .profile {
    padding: 6px;
    background: transparent;
    box-shadow: none;
  }

  .profile-trigger {
    gap: 0;
  }

  .profile-meta {
    display: none;
  }
}
</style>
