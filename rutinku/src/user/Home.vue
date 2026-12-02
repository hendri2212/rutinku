<script setup>
import { computed, onMounted, ref } from "vue"
import { useRouter } from "vue-router"
import { authFetch, getProfile, isAuthRedirectError } from "../shared/auth"

const router = useRouter()
const apiBase = import.meta.env.VITE_API_BASE_URL || "http://localhost:8080"

const isLoadingTasks = ref(false)
const tasksError = ref("")
const mainTasks = ref([])
const tomorrowTasks = ref([])
const initialMainTaskLimit = 5
const visibleMainTaskCount = ref(initialMainTaskLimit)
const taskSummary = ref({
  total: 0,
  completed: 0,
  remaining: 0,
})

const userProfile = ref(null)

const greetingLabel = computed(() => {
  const dayName = new Date().toLocaleDateString("id-ID", { weekday: "long" })
  return `${dayName} Ceria`
})

const childName = computed(() => {
  const name = userProfile.value?.display_name
  return name || "Hebat"
})

const progressPercent = computed(() => {
  if (!taskSummary.value.total) return 0
  return Math.round((taskSummary.value.completed / taskSummary.value.total) * 100)
})

const progressLabel = computed(() => {
  return `${taskSummary.value.completed} / ${taskSummary.value.total} Tugas`
})

const progressNote = computed(() => {
  if (taskSummary.value.total === 0) return "Belum ada tugas untuk hari ini"
  if (taskSummary.value.remaining <= 0) return "Semua tugas selesai. Mantap!"
  if (taskSummary.value.remaining === 1) return "Tinggal 1 tugas lagi"
  return `Tinggal ${taskSummary.value.remaining} tugas lagi`
})

const taskCountBadge = computed(() => {
  if (mainTasks.value.length === 0) return "0 Tugas"
  if (mainTasks.value.length === 1) return "1 Tugas"
  return `${mainTasks.value.length} Tugas`
})

const tomorrowTaskCountBadge = computed(() => {
  if (tomorrowTasks.value.length === 0) return "0 Tugas"
  if (tomorrowTasks.value.length === 1) return "1 Tugas"
  return `${tomorrowTasks.value.length} Tugas`
})

const visibleMainTasks = computed(() =>
  mainTasks.value.slice(0, visibleMainTaskCount.value),
)

const hasMoreMainTasks = computed(
  () => mainTasks.value.length > visibleMainTaskCount.value,
)

const badgeClass = (taskType) => {
  if (taskType === "PUBLIC") return "school"
  return "morning"
}

const taskLink = (task) => ({
  name: "task-detail",
  params: { id: String(task.task_instance_id || task.task_id || task.id) },
  query: { kind: task.task_instance_id ? "instance" : "task" },
})

const loadMoreMainTasks = () => {
  visibleMainTaskCount.value += initialMainTaskLimit
}

const loadTasks = async () => {
  tasksError.value = ""
  userProfile.value = getProfile("user")

  isLoadingTasks.value = true
  try {
    const response = await authFetch({
      portal: "user",
      apiBase,
      router,
      path: "/api/tasks/home",
    })

    if (!response.ok) {
      const payload = await response.json().catch(() => ({}))
      throw new Error(payload.error || "Gagal memuat tugas utama.")
    }

    const payload = await response.json()
    mainTasks.value = Array.isArray(payload.items) ? payload.items : []
    tomorrowTasks.value = Array.isArray(payload.tomorrow_items) ? payload.tomorrow_items : []
    visibleMainTaskCount.value = initialMainTaskLimit
    taskSummary.value = {
      total: Number(payload.summary?.total || 0),
      completed: Number(payload.summary?.completed || 0),
      remaining: Number(payload.summary?.remaining || 0),
    }
  } catch (err) {
    if (isAuthRedirectError(err)) return
    tasksError.value =
      err instanceof Error ? err.message : "Gagal memuat tugas utama."
  } finally {
    isLoadingTasks.value = false
  }
}

onMounted(() => {
  loadTasks()
})
</script>

<template>
  <section class="hero">
    <div class="hero-card">
      <div class="hero-content">
        <p class="hero-eyebrow">Hari {{ greetingLabel }}</p>
        <h2>Yuk selesaikan misi hari ini, {{ childName }}!</h2>
        <p class="hero-subtitle">
          Selesaikan tugas satu per satu, lalu kumpulkan poin untuk hadiah favoritmu.
        </p>
      </div>
      <div class="hero-progress">
        <p class="progress-label">Progress Hari Ini</p>
        <p class="progress-value">{{ progressLabel }}</p>
        <div class="progress-bar">
          <span :style="{ width: `${progressPercent}%` }"></span>
        </div>
        <p class="progress-note">{{ progressNote }}</p>
      </div>
    </div>
  </section>

  <section class="grid">
    <div class="card">
      <div class="card-header">
        <h3>Tugas Utama</h3>
        <span class="badge">{{ taskCountBadge }}</span>
      </div>
      <p v-if="tasksError" class="task-feedback error">{{ tasksError }}</p>
      <p v-else-if="isLoadingTasks" class="task-feedback">Memuat tugas hari ini...</p>
      <p v-else-if="mainTasks.length === 0" class="task-feedback">
        Belum ada tugas untuk kamu hari ini.
      </p>
      <ul v-else class="task-list">
        <li v-for="task in visibleMainTasks" :key="`${task.task_id}-${task.task_instance_id || task.id}`">
          <router-link
            class="task-item task-link"
            :class="{ done: task.status === 'DONE' }"
            :to="taskLink(task)"
          >
            <span class="task-badge" :class="badgeClass(task.type)"></span>
            <div>
              <p class="task-title">{{ task.title }}</p>
              <p class="task-meta">{{ task.time_label }}</p>
            </div>
            <span class="task-status" :class="{ done: task.status === 'DONE' }">
              {{ task.status_label }}
            </span>
          </router-link>
        </li>
      </ul>
      <div v-if="hasMoreMainTasks && !isLoadingTasks && !tasksError" class="task-actions">
        <button class="btn btn-outline-dark" type="button" @click="loadMoreMainTasks">
          Lihat lebih banyak
        </button>
      </div>
    </div>

    <div class="card highlight">
      <div class="card-header">
        <h3>Hadiah Hari Ini</h3>
        <span class="badge light">Reward</span>
      </div>
      <div class="reward-box">
        <p class="reward-title">Main sepeda sore</p>
        <p class="reward-desc">Selesaikan semua tugas untuk membuka hadiah ini.</p>
        <div class="reward-progress">
          <span :style="{ width: `${progressPercent}%` }"></span>
        </div>
        <p class="reward-note">{{ progressNote }}</p>
      </div>
      <div class="mini-rewards">
        <div class="mini-card">
          <p>Sticker lucu</p>
          <span>+10 poin</span>
        </div>
        <div class="mini-card">
          <p>Waktu cerita</p>
          <span>+20 poin</span>
        </div>
      </div>
    </div>
  </section>

  <section class="grid">
    <div class="card">
      <div class="card-header">
        <h3>Rencana Besok</h3>
        <span class="badge">{{ tomorrowTaskCountBadge }}</span>
      </div>
      <p v-if="tasksError" class="task-feedback error">{{ tasksError }}</p>
      <p v-else-if="isLoadingTasks" class="task-feedback">Memuat rencana besok...</p>
      <p v-else-if="tomorrowTasks.length === 0" class="task-feedback">
        Belum ada rencana untuk besok.
      </p>
      <div v-else class="plan-list">
        <div v-for="task in tomorrowTasks" :key="`${task.task_id}-${task.task_instance_id || task.id}`" class="plan-item">
          <p>{{ task.title }}</p>
          <span>{{ task.time_label }}</span>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
@import url("https://fonts.googleapis.com/css2?family=Baloo+2:wght@600;700&family=Nunito:wght@400;600;700&display=swap");

:global(body) {
  font-family: "Nunito", "Helvetica Neue", Arial, sans-serif;
  background: radial-gradient(circle at top, #fff6e5 0%, #f8f4ff 45%, #eef4ff 100%);
  color: #1b1c1f;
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

.hero-progress {
  background: #f5f5ff;
  padding: 18px;
  border-radius: 20px;
  position: relative;
  z-index: 1;
}

.progress-label {
  margin: 0;
  color: #7577a0;
  font-weight: 600;
}

.progress-value {
  font-size: 1.6rem;
  margin: 6px 0;
  font-weight: 700;
}

.progress-bar {
  width: 100%;
  height: 10px;
  background: #e0e2f5;
  border-radius: 999px;
  overflow: hidden;
}

.progress-bar span {
  display: block;
  height: 100%;
  background: linear-gradient(90deg, #8ba1ff, #b8c3ff);
}

.progress-note {
  margin: 8px 0 0;
  font-size: 0.9rem;
  color: #8b8da6;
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

.badge {
  background: #f0f3ff;
  color: #5b6ccf;
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 0.8rem;
  font-weight: 700;
}

.badge.light {
  background: #ffffffb8;
  color: #2a2231;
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

.task-item.done {
  background: #f1f8f6;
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
  color: #1b1c1f;
  text-decoration: none;
}

.task-meta {
  margin: 2px 0 0;
  font-size: 0.85rem;
  color: #6d7282;
}

.task-status {
  font-size: 0.8rem;
  font-weight: 700;
  color: #6d7282;
}

.task-status.done {
  color: #2c8b68;
}

.task-link {
  color: inherit;
  text-decoration: none;
}

.task-actions {
  margin-top: 14px;
  display: flex;
  justify-content: center;
}

.reward-box {
  background: #ffffffb8;
  border-radius: 20px;
  padding: 16px;
}

.reward-title {
  margin: 0;
  font-weight: 700;
}

.reward-desc {
  margin: 6px 0 12px;
  font-size: 0.9rem;
}

.reward-progress {
  width: 100%;
  height: 10px;
  background: #ffffff80;
  border-radius: 999px;
  overflow: hidden;
}

.reward-progress span {
  display: block;
  height: 100%;
  background: #2a2231;
}

.reward-note {
  margin: 8px 0 0;
  font-size: 0.85rem;
}

.mini-rewards {
  display: grid;
  gap: 10px;
  margin-top: 14px;
}

.mini-card {
  background: #ffffffb8;
  border-radius: 16px;
  padding: 12px;
}

.mini-card p {
  margin: 0;
  font-weight: 700;
}

.mini-card span {
  display: inline-block;
  margin-top: 4px;
  font-size: 0.85rem;
}

.plan-list {
  display: grid;
  gap: 10px;
}

.plan-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px;
  border-radius: 16px;
  background: #f9fafc;
}

.plan-item p {
  margin: 0;
  font-weight: 700;
}

.plan-item span {
  font-size: 0.85rem;
  color: #6d7282;
}

.btn {
  border: none;
  border-radius: 999px;
  padding: 10px 18px;
  font-weight: 700;
  font-size: 0.95rem;
  cursor: pointer;
}

.btn:disabled {
  opacity: 0.7;
  cursor: not-allowed;
}

.btn-dark {
  background: #1f1a17;
  color: #fff;
}

.btn-outline-dark {
  background: transparent;
  color: #1f1a17;
  border: 1px solid #d8daea;
}

@media (max-width: 900px) {
  .hero-card {
    grid-template-columns: 1fr;
  }
}
</style>
