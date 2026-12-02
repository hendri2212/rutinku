<script setup>
import { computed, onMounted, ref } from "vue"
import { useRouter } from "vue-router"
import AdminTopbar from "./components/AdminTopbar.vue"
import { authFetch, isAuthRedirectError } from "../shared/auth"

const router = useRouter()
const apiBase = import.meta.env.VITE_API_BASE_URL || "http://localhost:8080"

const isLoadingTodayTasks = ref(false)
const todayTasksError = ref("")
const todayTasks = ref([])

const todayTaskCountLabel = computed(() => {
  if (todayTasks.value.length === 0) return "Belum ada tugas untuk hari ini"
  if (todayTasks.value.length === 1) return "1 tugas hari ini"
  return `${todayTasks.value.length} tugas hari ini`
})

const badgeClass = (taskType) => {
  if (taskType === "PUBLIC") return "school"
  return "morning"
}

const loadTodayTasks = async () => {
  todayTasksError.value = ""

  isLoadingTodayTasks.value = true
  try {
    const response = await authFetch({
      portal: "admin",
      apiBase,
      router,
      path: "/api/tasks/today",
    })

    if (!response.ok) {
      const payload = await response.json().catch(() => ({}))
      throw new Error(payload.error || "Gagal memuat tugas hari ini.")
    }

    const payload = await response.json()
    todayTasks.value = Array.isArray(payload.items) ? payload.items : []
  } catch (err) {
    if (isAuthRedirectError(err)) return
    todayTasksError.value =
      err instanceof Error ? err.message : "Gagal memuat tugas hari ini."
  } finally {
    isLoadingTodayTasks.value = false
  }
}

onMounted(() => {
  loadTodayTasks()
})
</script>

<template>
  <div class="app-shell">
    <AdminTopbar kicker="Dashboard Orang Tua" title="Rutin Ku" />

    <main class="dashboard">
      <section class="hero">
        <div class="hero-card">
          <div class="hero-content">
            <p class="hero-eyebrow">Selamat pagi!</p>
            <h2>Rutinitas ceria untuk anak-anak di rumah</h2>
            <p class="hero-subtitle">
              Buat tugas harian yang sederhana, menyenangkan, dan konsisten. Anak-anak melihat
              tugas, orang tua yang mengatur.
            </p>
            <div class="hero-actions">
              <RouterLink class="btn btn-dark" to="/tambah-tugas">Tambah Tugas</RouterLink>
              <RouterLink class="btn btn-outline-dark" to="/kalender">Lihat Kalender</RouterLink>
            </div>
          </div>
          <div class="hero-panel">
            <div class="stat">
              <p class="stat-label">Streak Mingguan</p>
              <p class="stat-value">5 Hari</p>
              <div class="pill-list">
                <span class="pill active"></span>
                <span class="pill active"></span>
                <span class="pill active"></span>
                <span class="pill active"></span>
                <span class="pill active"></span>
                <span class="pill"></span>
                <span class="pill"></span>
              </div>
            </div>
            <div class="stat">
              <p class="stat-label">Poin Minggu Ini</p>
              <p class="stat-value">120</p>
              <p class="stat-note">Target 150 poin</p>
            </div>
          </div>
        </div>
      </section>

      <section class="grid">
        <div class="card">
          <div class="card-header">
            <h3>Tugas Hari Ini</h3>
            <button class="btn btn-light btn-sm" type="button" @click="loadTodayTasks" :disabled="isLoadingTodayTasks">
              {{ isLoadingTodayTasks ? "Memuat..." : "Refresh" }}
            </button>
          </div>
          <p class="section-subtitle">{{ todayTaskCountLabel }}</p>
          <p v-if="todayTasksError" class="task-feedback error">{{ todayTasksError }}</p>
          <p v-else-if="isLoadingTodayTasks" class="task-feedback">Memuat tugas hari ini...</p>
          <p v-else-if="todayTasks.length === 0" class="task-feedback">
            Belum ada tugas yang dijadwalkan untuk hari ini.
          </p>
          <ul v-else class="task-list">
            <li v-for="task in todayTasks" :key="`${task.task_id}-${task.task_instance_id || task.id}`" class="task-item">
              <span class="task-badge" :class="badgeClass(task.type)"></span>
              <div>
                <p class="task-title">{{ task.title }}</p>
                <p class="task-meta">{{ task.time_label }}</p>
              </div>
              <span class="task-status" :class="{ done: task.status === 'DONE' }">
                {{ task.status_label }}
              </span>
            </li>
          </ul>
        </div>

        <div class="card highlight">
          <div class="card-header">
            <h3>Reward Jar</h3>
            <button class="btn btn-outline-light btn-sm">Atur Hadiah</button>
          </div>
          <div class="jar">
            <div class="jar-progress">
              <span style="width: 72%"></span>
            </div>
            <div class="jar-meta">
              <p>72% menuju hadiah: Main ke taman bermain</p>
              <p class="jar-points">+30 poin lagi</p>
            </div>
          </div>
          <div class="reward-list">
            <div class="reward-item">
              <p class="reward-title">Es krim weekend</p>
              <p class="reward-meta">40 poin</p>
            </div>
            <div class="reward-item">
              <p class="reward-title">Movie night</p>
              <p class="reward-meta">80 poin</p>
            </div>
          </div>
        </div>
      </section>

      <section class="grid">
        <div class="card">
          <div class="card-header">
            <h3>Agenda Pekan Ini</h3>
            <button class="btn btn-light btn-sm">Jadwal</button>
          </div>
          <div class="agenda">
            <div class="agenda-item">
              <span class="agenda-date">Sen</span>
              <div>
                <p class="agenda-title">Latihan renang</p>
                <p class="agenda-meta">16:00 - 17:00</p>
              </div>
            </div>
            <div class="agenda-item">
              <span class="agenda-date">Rab</span>
              <div>
                <p class="agenda-title">Baca bersama</p>
                <p class="agenda-meta">19:00 - 19:30</p>
              </div>
            </div>
            <div class="agenda-item">
              <span class="agenda-date">Sab</span>
              <div>
                <p class="agenda-title">Kunjungan ke nenek</p>
                <p class="agenda-meta">10:00 - 12:00</p>
              </div>
            </div>
          </div>
        </div>

        <div class="card">
          <div class="card-header">
            <h3>Panel Orang Tua</h3>
            <button class="btn btn-light btn-sm">Kelola</button>
          </div>
          <div class="parent-tools">
            <button class="tool">
              <p>Atur Jadwal</p>
              <span>Buat template harian</span>
            </button>
            <button class="tool">
              <p>Catatan Perkembangan</p>
              <span>Tulis komentar harian</span>
            </button>
            <RouterLink class="tool tool-link" to="/pengaturan-keluarga">
              <p>Pengaturan Keluarga</p>
              <span>Edit nama keluarga & timezone</span>
            </RouterLink>
          </div>
        </div>
      </section>
    </main>
  </div>
</template>

<style scoped>
@import url("https://fonts.googleapis.com/css2?family=Baloo+2:wght@600;700&family=Nunito:wght@400;600;700&display=swap");

:global(body) {
  font-family: "Nunito", "Helvetica Neue", Arial, sans-serif;
  background: radial-gradient(circle at top, #fff6e5 0%, #f8f4ff 45%, #eef4ff 100%);
  color: #1b1c1f;
}

.app-shell {
  min-height: 100vh;
  padding: 32px 48px 64px;
}


.dashboard {
  display: flex;
  flex-direction: column;
  gap: 28px;
}

.hero-card {
  display: grid;
  grid-template-columns: minmax(0, 1.6fr) minmax(0, 1fr);
  gap: 24px;
  background: #ffffff;
  padding: 28px;
  border-radius: 28px;
  box-shadow: 0 20px 50px rgba(31, 36, 55, 0.08);
  position: relative;
  overflow: hidden;
}

.hero-card::after {
  content: "";
  position: absolute;
  width: 240px;
  height: 240px;
  right: -80px;
  top: -90px;
  border-radius: 40%;
  background: linear-gradient(135deg, #ffe9c8, #ffe0f0);
  opacity: 0.7;
}

.hero-content {
  position: relative;
  z-index: 1;
}

.hero-eyebrow {
  font-weight: 700;
  color: #ff8f5f;
  letter-spacing: 1px;
  text-transform: uppercase;
  font-size: 0.8rem;
  margin: 0 0 8px;
}

.hero-content h2 {
  font-family: "Baloo 2", cursive;
  font-size: 2rem;
  margin: 0 0 12px;
}

.hero-subtitle {
  color: #5b5e6a;
  max-width: 520px;
  margin-bottom: 20px;
}

.hero-actions {
  display: flex;
  gap: 12px;
}

.hero-panel {
  display: flex;
  flex-direction: column;
  gap: 16px;
  position: relative;
  z-index: 1;
}

.stat {
  background: #f5f5ff;
  padding: 16px;
  border-radius: 20px;
}

.stat-label {
  margin: 0;
  color: #7577a0;
  font-weight: 600;
}

.stat-value {
  font-size: 1.8rem;
  margin: 4px 0;
  font-weight: 700;
}

.stat-note {
  margin: 0;
  color: #8b8da6;
  font-size: 0.9rem;
}

.pill-list {
  display: flex;
  gap: 6px;
  margin-top: 8px;
}

.pill {
  width: 18px;
  height: 6px;
  border-radius: 999px;
  background: #e0e2f5;
}

.pill.active {
  background: #8ba1ff;
}

.grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
  gap: 24px;
}

.card {
  background: #ffffff;
  padding: 20px 22px;
  border-radius: 24px;
  box-shadow: 0 14px 30px rgba(30, 34, 66, 0.08);
}

.card.highlight {
  background: linear-gradient(150deg, #ffbd73, #ff9cc6);
  color: #2a2231;
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.card-header h3 {
  margin: 0;
  font-size: 1.2rem;
  font-weight: 700;
}

.section-subtitle {
  margin: 0 0 14px;
  color: #6c6f7a;
  font-size: 0.9rem;
}

.task-feedback {
  margin: 0;
  padding: 14px;
  border-radius: 16px;
  background: #f9fafc;
  color: #5f6170;
}

.task-feedback.error {
  background: #ffe7e7;
  color: #b84141;
}

.task-list {
  list-style: none;
  padding: 0;
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.task-item {
  display: grid;
  grid-template-columns: auto 1fr auto;
  gap: 12px;
  align-items: center;
  padding: 12px;
  border-radius: 16px;
  background: #f9fafc;
}

.task-badge {
  width: 12px;
  height: 12px;
  border-radius: 999px;
}

.task-badge.morning {
  background: #ffbe7c;
}

.task-badge.school {
  background: #8cc6ff;
}

.task-badge.play {
  background: #a8e6cf;
}

.task-title {
  margin: 0;
  font-weight: 700;
}

.task-meta {
  margin: 0;
  font-size: 0.85rem;
  color: #6d7282;
}

.task-status {
  font-size: 0.8rem;
  padding: 6px 10px;
  border-radius: 999px;
  background: #ffe7d8;
  color: #a85c35;
  font-weight: 700;
}

.task-status.done {
  background: #d8f5e2;
  color: #2a7a57;
}

.jar {
  background: #ffffffc9;
  border-radius: 16px;
  padding: 16px;
  margin-bottom: 16px;
}

.jar-progress {
  width: 100%;
  height: 12px;
  background: #ffe3f1;
  border-radius: 999px;
  overflow: hidden;
}

.jar-progress span {
  display: block;
  height: 100%;
  background: linear-gradient(90deg, #ff9f87, #ffb6c6);
}

.jar-meta {
  margin-top: 12px;
}

.jar-meta p {
  margin: 0;
  font-weight: 600;
}

.jar-points {
  font-size: 0.9rem;
  opacity: 0.8;
}

.reward-list {
  display: grid;
  gap: 10px;
}

.reward-item {
  background: #ffffffb8;
  padding: 10px 12px;
  border-radius: 14px;
}

.reward-title {
  margin: 0;
  font-weight: 700;
}

.reward-meta {
  margin: 0;
  font-size: 0.85rem;
}

.agenda {
  display: grid;
  gap: 12px;
}

.agenda-item {
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 12px;
  align-items: center;
  background: #f9fafc;
  padding: 12px;
  border-radius: 16px;
}

.agenda-date {
  background: #f0f3ff;
  color: #5b6ccf;
  font-weight: 700;
  width: 46px;
  height: 46px;
  border-radius: 14px;
  display: grid;
  place-items: center;
}

.agenda-title {
  margin: 0;
  font-weight: 700;
}

.agenda-meta {
  margin: 0;
  font-size: 0.85rem;
  color: #6d7282;
}

.parent-tools {
  display: grid;
  gap: 12px;
}

.tool {
  border: none;
  background: #f7f4ff;
  border-radius: 16px;
  padding: 14px 16px;
  text-align: left;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.tool p {
  margin: 0 0 4px;
  font-weight: 700;
}

.tool span {
  font-size: 0.85rem;
  color: #6b6a7a;
}

.tool:hover {
  transform: translateY(-2px);
  box-shadow: 0 12px 20px rgba(58, 46, 104, 0.12);
}

.tool-link {
  display: block;
  text-decoration: none;
  color: inherit;
}

@media (max-width: 960px) {
  .app-shell {
    padding: 24px;
  }

  .hero-card {
    grid-template-columns: 1fr;
  }
}
</style>
