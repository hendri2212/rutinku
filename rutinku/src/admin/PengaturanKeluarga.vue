<script setup>
import { computed, onMounted, ref } from "vue"
import { useRouter } from "vue-router"
import AdminTopbar from "./components/AdminTopbar.vue"
import { authFetch, isAuthRedirectError } from "../shared/auth"

const router = useRouter()
const apiBase = import.meta.env.VITE_API_BASE_URL || "http://localhost:8080"

const familyName = ref("")
const timezone = ref("Asia/Jakarta")
const familyId = ref(null)
const createdAt = ref("")
const updatedAt = ref("")

const isLoading = ref(false)
const isSaving = ref(false)
const errorMessage = ref("")
const successMessage = ref("")

const timezoneOptions = [
  "Asia/Jakarta",
  "Asia/Makassar",
  "Asia/Jayapura",
  "Asia/Singapore",
  "Asia/Kuala_Lumpur",
]

const formattedCreatedAt = computed(() => {
  if (!createdAt.value) return "-"
  const date = new Date(createdAt.value)
  if (Number.isNaN(date.getTime())) return "-"
  return date.toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" })
})

const formattedUpdatedAt = computed(() => {
  if (!updatedAt.value) return "-"
  const date = new Date(updatedAt.value)
  if (Number.isNaN(date.getTime())) return "-"
  return date.toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" })
})

const loadFamily = async () => {
  isLoading.value = true
  errorMessage.value = ""
  successMessage.value = ""

  try {
    const response = await authFetch({
      portal: "admin",
      apiBase,
      router,
      path: "/api/family",
    })

    if (!response.ok) {
      const payload = await response.json().catch(() => ({}))
      throw new Error(payload.error || "Gagal memuat data keluarga.")
    }

    const payload = await response.json()
    familyId.value = payload.id || null
    familyName.value = payload.name || ""
    timezone.value = payload.timezone || "Asia/Jakarta"
    createdAt.value = payload.created_at || ""
    updatedAt.value = payload.updated_at || ""
  } catch (err) {
    if (isAuthRedirectError(err)) return
    errorMessage.value = err instanceof Error ? err.message : "Gagal memuat data keluarga."
  } finally {
    isLoading.value = false
  }
}

const submitUpdate = async () => {
  errorMessage.value = ""
  successMessage.value = ""

  if (!familyName.value.trim()) {
    errorMessage.value = "Nama keluarga wajib diisi."
    return
  }

  isSaving.value = true
  try {
    const response = await authFetch({
      portal: "admin",
      apiBase,
      router,
      path: "/api/family",
      init: {
        method: "PUT",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          name: familyName.value.trim(),
          timezone: timezone.value,
        }),
      },
    })

    if (!response.ok) {
      const payload = await response.json().catch(() => ({}))
      throw new Error(payload.error || "Gagal memperbarui data keluarga.")
    }

    const payload = await response.json()
    familyName.value = payload.name || familyName.value
    timezone.value = payload.timezone || timezone.value
    updatedAt.value = payload.updated_at || updatedAt.value
    successMessage.value = "Pengaturan keluarga berhasil diperbarui."
  } catch (err) {
    if (isAuthRedirectError(err)) return
    errorMessage.value =
      err instanceof Error ? err.message : "Gagal memperbarui data keluarga."
  } finally {
    isSaving.value = false
  }
}

const goBack = async () => {
  await router.push({ name: "admin-dashboard" })
}

onMounted(() => {
  loadFamily()
})
</script>

<template>
  <div class="page">
    <AdminTopbar kicker="Management Keluarga" title="Pengaturan Keluarga" />

    <main class="content">
      <section class="form-panel">
        <div class="panel-header">
          <div>
            <p class="panel-eyebrow">Family Settings</p>
            <h2>Perbarui data utama keluarga</h2>
            <p class="panel-subtitle">
              Data ini digunakan untuk identitas keluarga dan acuan jadwal harian.
            </p>
          </div>
        </div>

        <form class="family-form" @submit.prevent="submitUpdate">
          <p v-if="errorMessage" class="form-alert error">{{ errorMessage }}</p>
          <p v-if="successMessage" class="form-alert success">{{ successMessage }}</p>

          <div class="field">
            <label for="family-name">Nama Keluarga</label>
            <input
              id="family-name"
              v-model="familyName"
              type="text"
              placeholder="Contoh: Keluarga Dika"
              :disabled="isLoading"
            />
          </div>

          <div class="field">
            <label for="timezone">Timezone</label>
            <select id="timezone" v-model="timezone" :disabled="isLoading">
              <option v-for="zone in timezoneOptions" :key="zone" :value="zone">
                {{ zone }}
              </option>
            </select>
          </div>

          <div class="form-actions">
            <button class="btn btn-light" type="button" @click="goBack">Kembali</button>
            <button class="btn btn-dark" type="submit" :disabled="isSaving || isLoading">
              {{ isSaving ? "Menyimpan..." : "Simpan Perubahan" }}
            </button>
          </div>
        </form>
      </section>

      <aside class="side-panel">
        <div class="side-card">
          <h3>Info Keluarga</h3>
          <dl class="meta-list">
            <div>
              <dt>ID Keluarga</dt>
              <dd>{{ familyId || "-" }}</dd>
            </div>
            <div>
              <dt>Dibuat</dt>
              <dd>{{ formattedCreatedAt }}</dd>
            </div>
            <div>
              <dt>Terakhir Diubah</dt>
              <dd>{{ formattedUpdatedAt }}</dd>
            </div>
          </dl>
        </div>
      </aside>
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

.page {
  min-height: 100vh;
  padding: 32px 48px 64px;
}

.content {
  display: grid;
  grid-template-columns: minmax(0, 1.45fr) minmax(280px, 1fr);
  gap: 22px;
}

.form-panel,
.side-card {
  background: #ffffff;
  border-radius: 24px;
  padding: 24px;
  box-shadow: 0 20px 44px rgba(31, 36, 55, 0.08);
}

.panel-header {
  margin-bottom: 16px;
}

.panel-eyebrow {
  margin: 0 0 6px;
  text-transform: uppercase;
  letter-spacing: 1.6px;
  font-size: 0.77rem;
  color: #8a7d6c;
}

h2 {
  margin: 0;
  font-family: "Baloo 2", cursive;
  font-size: 1.9rem;
}

.panel-subtitle {
  margin: 8px 0 0;
  color: #5b5e6a;
}

.family-form {
  display: grid;
  gap: 14px;
}

.field {
  display: grid;
  gap: 8px;
}

label {
  font-weight: 700;
  font-size: 0.9rem;
}

input,
select {
  border: 1px solid #d8dbe7;
  border-radius: 12px;
  padding: 11px 12px;
  font: inherit;
}

input:focus,
select:focus {
  outline: none;
  border-color: #7a78ff;
  box-shadow: 0 0 0 3px rgba(122, 120, 255, 0.15);
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 10px;
}

.btn {
  border: none;
  border-radius: 999px;
  padding: 10px 18px;
  font-weight: 700;
  cursor: pointer;
}

.btn:disabled {
  cursor: not-allowed;
  opacity: 0.65;
}

.btn-light {
  background: #f1f4ff;
  color: #334088;
}

.btn-dark {
  background: #1f2a44;
  color: #ffffff;
}

.form-alert {
  margin: 0;
  border-radius: 10px;
  padding: 10px 12px;
  font-size: 0.92rem;
}

.form-alert.error {
  background: #ffe8e3;
  color: #b03622;
}

.form-alert.success {
  background: #e7faea;
  color: #1f7a34;
}

.side-panel {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.side-card h3 {
  margin: 0;
  font-family: "Baloo 2", cursive;
  font-size: 1.4rem;
}

.meta-list {
  margin: 16px 0 0;
  display: grid;
  gap: 14px;
}

.meta-list div {
  display: grid;
  gap: 4px;
}

dt {
  font-size: 0.84rem;
  color: #6f7282;
}

dd {
  margin: 0;
  font-weight: 700;
}

@media (max-width: 960px) {
  .page {
    padding: 24px;
  }

  .content {
    grid-template-columns: 1fr;
  }
}
</style>
