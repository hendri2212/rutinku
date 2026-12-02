<script setup>
import { computed, onMounted, ref, watch } from "vue"
import { useRoute, useRouter } from "vue-router"
import { authFetch, isAuthRedirectError } from "../shared/auth"

const route = useRoute()
const router = useRouter()
const apiBase = import.meta.env.VITE_API_BASE_URL || "http://localhost:8080"

const isLoading = ref(false)
const errorMessage = ref("")
const taskDetail = ref(null)

const statusIsDone = computed(() => taskDetail.value?.status === "DONE")

const taskTypeLabel = computed(() => {
  if (taskDetail.value?.type === "PUBLIC") return "Tugas Bersama"
  return "Tugas Pribadi"
})

const priorityLabel = computed(() => {
  const priority = Number(taskDetail.value?.priority || 0)
  if (priority >= 3) return "Kritis"
  if (priority === 2) return "Mendesak"
  if (priority === 1) return "Penting"
  return "Normal"
})

const loadTaskDetail = async () => {
  errorMessage.value = ""

  isLoading.value = true
  try {
    const taskId = encodeURIComponent(String(route.params.id))
    const kind = encodeURIComponent(String(route.query.kind || ""))
    const response = await authFetch({
      portal: "user",
      apiBase,
      router,
      path: `/api/tasks/detail/${taskId}?kind=${kind}`,
    })

    if (!response.ok) {
      const payload = await response.json().catch(() => ({}))
      throw new Error(payload.error || "Gagal memuat detail tugas.")
    }

    taskDetail.value = await response.json()
  } catch (err) {
    if (isAuthRedirectError(err)) return
    errorMessage.value =
      err instanceof Error ? err.message : "Gagal memuat detail tugas."
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  loadTaskDetail()
})

watch(
  () => [route.params.id, route.query.kind],
  () => {
    loadTaskDetail()
  },
)
</script>

<template>
  <header class="detail-header">
    <div class="detail-title">
      <p class="detail-kicker">Detail Tugas</p>
      <h1>{{ taskDetail?.title || "Memuat tugas..." }}</h1>
    </div>
    <span class="status-pill" :class="{ done: statusIsDone }">
      {{ taskDetail?.status_label || "Memuat" }}
    </span>
  </header>

  <main class="detail-grid">
    <section class="card" v-if="errorMessage">
      <p class="feedback error">{{ errorMessage }}</p>
    </section>

    <template v-else-if="isLoading && !taskDetail">
      <section class="card">
        <p class="feedback">Memuat detail tugas...</p>
      </section>
    </template>

    <template v-else-if="taskDetail">
      <section class="card">
        <div class="card-header">
          <h3>Informasi</h3>
          <span class="badge">{{ taskTypeLabel }}</span>
        </div>
        <div class="info-list">
          <div>
            <p class="info-label">Waktu</p>
            <p class="info-value">{{ taskDetail.time_label || "-" }}</p>
          </div>
          <div>
            <p class="info-label">Prioritas</p>
            <p class="info-value">{{ priorityLabel }}</p>
          </div>
          <div>
            <p class="info-label">Catatan</p>
            <p class="info-value">
              {{ taskDetail.description || "Ikuti instruksi yang diberikan orang tua." }}
            </p>
          </div>
        </div>
      </section>

      <section class="card highlight">
        <div class="card-header">
          <h3>Status Tugas</h3>
          <span class="badge light">{{ taskDetail.status_label }}</span>
        </div>
        <p class="reward-note">
          Setelah tugas ditandai selesai, statusnya akan diperbarui di daftar tugas utama.
        </p>
        <button class="btn btn-dark" type="button" disabled>
          Fitur tandai selesai menyusul
        </button>
      </section>
    </template>
  </main>
</template>

<style scoped>
@import url("https://fonts.googleapis.com/css2?family=Baloo+2:wght@600;700&family=Nunito:wght@400;600;700&display=swap");

:global(body) {
  font-family: "Nunito", "Helvetica Neue", Arial, sans-serif;
  background: radial-gradient(circle at top, #fff6e5 0%, #f8f4ff 45%, #eef4ff 100%);
  color: #1b1c1f;
}

.detail-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 28px;
}

.detail-kicker {
  margin: 0 0 6px;
  text-transform: uppercase;
  letter-spacing: 2px;
  color: #8a7d6c;
  font-size: 0.8rem;
}

.detail-title h1 {
  font-family: "Baloo 2", cursive;
  margin: 0;
  font-size: 2rem;
}

.detail-title {
  flex: 1;
  min-width: 0;
}

.status-pill {
  background: #ffe7d8;
  color: #a85c35;
  padding: 8px 14px;
  border-radius: 999px;
  font-weight: 700;
  font-size: 0.9rem;
  flex-shrink: 0;
}

.status-pill.done {
  background: #d8f5e2;
  color: #2a7a57;
}

.detail-grid {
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

.info-list {
  display: grid;
  gap: 16px;
}

.info-label {
  margin: 0 0 6px;
  color: #6d7282;
  font-size: 0.85rem;
}

.info-value {
  margin: 0;
  font-weight: 600;
}

.badge.light {
  background: #ffffffb8;
  color: #2a2231;
}

.reward-note {
  color: #6d7282;
  margin: 0 0 16px;
}

.feedback {
  margin: 0;
  padding: 14px;
  border-radius: 16px;
  background: #f9fafc;
  color: #5f6170;
}

.feedback.error {
  background: #ffe7e7;
  color: #b84141;
}

.btn {
  border: none;
  border-radius: 999px;
  padding: 10px 18px;
  font-weight: 700;
  font-size: 0.95rem;
  cursor: pointer;
}

.btn-dark {
  background: #fff;
  color: #1f1a17;
}

.btn:disabled {
  opacity: 0.7;
  cursor: not-allowed;
}

@media (max-width: 960px) {
  .detail-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
    margin-bottom: 20px;
  }

  .detail-kicker {
    margin-bottom: 4px;
    font-size: 0.72rem;
    letter-spacing: 1.5px;
  }

  .detail-title h1 {
    font-size: 1.55rem;
    line-height: 1.15;
  }

  .status-pill {
    padding: 6px 10px;
    font-size: 0.8rem;
  }
}
</style>
