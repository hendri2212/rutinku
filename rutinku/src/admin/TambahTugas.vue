<script setup>
import { computed, onMounted, ref } from "vue"
import { useRoute, useRouter } from "vue-router"
import AdminTopbar from "./components/AdminTopbar.vue"
import { authFetch, isAuthRedirectError } from "../shared/auth"

const router = useRouter()
const route = useRoute()

const apiBase = import.meta.env.VITE_API_BASE_URL || "http://localhost:8080"

const children = ref([])
const rewards = ref([])
const isLoadingChildren = ref(false)
const isLoadingRewards = ref(false)
const isSubmitting = ref(false)
const errorMessage = ref("")
const successMessage = ref("")

const taskType = ref("PERSONAL")
const taskStatus = ref("ACTIVE")
const taskTitle = ref("")
const taskDescription = ref("")
const taskAssignedChildId = ref("")
const taskDueAt = ref("")
const taskPriority = ref("0")
const requiresApproval = ref(true)
const allowChildUploadProof = ref(true)
const maxProofPhotos = ref("3")

const rewardMode = ref("NONE")
const earnPoints = ref("0")
const directRewardId = ref("")
const directRewardQty = ref("1")

const taskAttachments = ref([])

const scheduleType = ref("NONE")
const scheduleStartDate = ref("")
const scheduleEndDate = ref("")
const scheduleRRule = ref("")

const activeTemplates = [
  {
    title: "Rapikan tempat tidur",
    description: "Rapikan bantal, selimut, dan sprei setelah bangun tidur.",
    type: "PERSONAL",
    priority: "1",
    requiresApproval: true,
  },
  {
    title: "Cuci piring setelah makan",
    description: "Letakkan piring di sink dan bilas sampai bersih.",
    type: "PUBLIC",
    priority: "0",
    requiresApproval: true,
  },
  {
    title: "Siapkan tas sekolah",
    description: "Periksa buku, alat tulis, dan botol minum sebelum tidur.",
    type: "PERSONAL",
    priority: "2",
    requiresApproval: false,
  },
]

const childLabel = computed(() => {
  if (!taskAssignedChildId.value) return "Belum dipilih"
  const selectedChild = children.value.find(
    (child) => String(child.id) === String(taskAssignedChildId.value),
  )
  return selectedChild?.display_name || "Belum dipilih"
})

const scheduleLabel = computed(() => {
  if (scheduleType.value === "NONE") return "Tanpa jadwal"
  return scheduleType.value.replaceAll("_", " ")
})

const rewardLabel = computed(() => rewardMode.value)
const needsPoints = computed(() => rewardMode.value === "POINTS" || rewardMode.value === "BOTH")
const needsDirectReward = computed(() => rewardMode.value === "DIRECT" || rewardMode.value === "BOTH")

const dueAtLabel = computed(() => {
  if (!taskDueAt.value) return "Tanpa deadline"
  return new Date(taskDueAt.value).toLocaleString("id-ID", {
    dateStyle: "medium",
    timeStyle: "short",
  })
})

const canSelectChild = computed(() => taskType.value === "PERSONAL")

const loadChildren = async () => {
  isLoadingChildren.value = true
  try {
    const response = await authFetch({
      portal: "admin",
      apiBase,
      router,
      path: "/api/children",
    })

    if (!response.ok) {
      const payload = await response.json().catch(() => ({}))
      throw new Error(payload.error || "Gagal memuat daftar anak.")
    }

    const payload = await response.json()
    children.value = Array.isArray(payload) ? payload : []

    if (route.query.child_id) {
      const presetChildId = String(route.query.child_id)
      const childExists = children.value.some((child) => String(child.id) === presetChildId)
      if (childExists) {
        taskAssignedChildId.value = presetChildId
      }
    }
  } catch (err) {
    if (isAuthRedirectError(err)) return
    errorMessage.value = err instanceof Error ? err.message : "Gagal memuat daftar anak."
  } finally {
    isLoadingChildren.value = false
  }
}

const loadRewards = async () => {
  isLoadingRewards.value = true
  try {
    const response = await authFetch({
      portal: "admin",
      apiBase,
      router,
      path: "/api/rewards/catalog",
    })

    if (!response.ok) {
      const payload = await response.json().catch(() => ({}))
      throw new Error(payload.error || "Gagal memuat katalog reward.")
    }

    const payload = await response.json()
    rewards.value = Array.isArray(payload) ? payload : []
  } catch (err) {
    if (isAuthRedirectError(err)) return
    errorMessage.value = err instanceof Error ? err.message : "Gagal memuat katalog reward."
  } finally {
    isLoadingRewards.value = false
  }
}

const toISODateTime = (value) => {
  if (!value) return null
  const parsed = new Date(value)
  if (Number.isNaN(parsed.getTime())) return null
  return parsed.toISOString()
}

const resetForm = () => {
  taskType.value = "PERSONAL"
  taskStatus.value = "ACTIVE"
  taskTitle.value = ""
  taskDescription.value = ""
  taskAssignedChildId.value = ""
  taskDueAt.value = ""
  taskPriority.value = "0"
  requiresApproval.value = true
  allowChildUploadProof.value = true
  maxProofPhotos.value = "3"
  rewardMode.value = "NONE"
  earnPoints.value = "0"
  directRewardId.value = ""
  directRewardQty.value = "1"
  taskAttachments.value = []
  scheduleType.value = "NONE"
  scheduleStartDate.value = ""
  scheduleEndDate.value = ""
  scheduleRRule.value = ""
}

const applyTemplate = (template) => {
  taskTitle.value = template.title
  taskDescription.value = template.description
  taskType.value = template.type
  taskPriority.value = template.priority
  requiresApproval.value = template.requiresApproval
  if (template.type === "PUBLIC") {
    taskAssignedChildId.value = ""
  }
}

const addAttachment = () => {
  taskAttachments.value.push({
    kind: "INSTRUCTION",
    storage_key: "",
    public_url: "",
    mime_type: "",
    size_bytes: "",
    width: "",
    height: "",
  })
}

const removeAttachment = (index) => {
  taskAttachments.value.splice(index, 1)
}

const cancel = async () => {
  await router.push({ name: "admin-dashboard" })
}

const submitTask = async () => {
  errorMessage.value = ""
  successMessage.value = ""

  if (!taskTitle.value.trim()) {
    errorMessage.value = "Judul tugas wajib diisi."
    return
  }

  if (taskType.value === "PERSONAL" && !taskAssignedChildId.value) {
    errorMessage.value = "Tugas PERSONAL wajib memilih anak."
    return
  }

  const points = Number(earnPoints.value || 0)
  const qty = Number(directRewardQty.value || 1)
  if (needsPoints.value && points <= 0) {
    errorMessage.value = "Mode reward points/both wajib punya earn points > 0."
    return
  }
  if (!needsPoints.value && points !== 0) {
    errorMessage.value = "Mode reward tanpa points harus earn points = 0."
    return
  }
  if (needsDirectReward.value && !directRewardId.value) {
    errorMessage.value = "Mode reward direct/both wajib memilih direct reward."
    return
  }
  if (!needsDirectReward.value && directRewardId.value) {
    errorMessage.value = "Direct reward hanya boleh diisi untuk mode DIRECT/BOTH."
    return
  }
  if (needsDirectReward.value && qty <= 0) {
    errorMessage.value = "Jumlah direct reward harus lebih dari 0."
    return
  }

  for (let index = 0; index < taskAttachments.value.length; index += 1) {
    const item = taskAttachments.value[index]
    if (!String(item.storage_key || "").trim()) {
      errorMessage.value = `Attachment #${index + 1} wajib punya storage key.`
      return
    }
  }

  const normalizedAttachments = taskAttachments.value.map((item) => ({
    kind: item.kind,
    storage_key: String(item.storage_key || "").trim(),
    public_url: String(item.public_url || "").trim() || null,
    mime_type: String(item.mime_type || "").trim() || null,
    size_bytes: String(item.size_bytes || "").trim() === "" ? null : Number(item.size_bytes),
    width: String(item.width || "").trim() === "" ? null : Number(item.width),
    height: String(item.height || "").trim() === "" ? null : Number(item.height),
  }))

  const payload = {
    type: taskType.value,
    title: taskTitle.value.trim(),
    description: taskDescription.value.trim() || null,
    assigned_child_id:
      taskType.value === "PERSONAL" ? Number(taskAssignedChildId.value) : null,
    requires_approval: requiresApproval.value,
    allow_child_upload_proof: allowChildUploadProof.value,
    max_proof_photos: Number(maxProofPhotos.value || 3),
    due_at_local: taskDueAt.value || null,
    priority: Number(taskPriority.value),
    status: taskStatus.value,
    reward_mode: rewardMode.value,
    earn_points: points,
    direct_reward_id: needsDirectReward.value ? Number(directRewardId.value) : null,
    direct_reward_qty: needsDirectReward.value ? qty : 1,
    attachments: normalizedAttachments,
    schedule:
      scheduleType.value === "NONE"
        ? null
        : {
            schedule_type: scheduleType.value,
            rrule: scheduleRRule.value.trim() || null,
            start_date: toISODateTime(scheduleStartDate.value),
            end_date: toISODateTime(scheduleEndDate.value),
          },
  }

  isSubmitting.value = true
  try {
    const response = await authFetch({
      portal: "admin",
      apiBase,
      router,
      path: "/api/tasks",
      init: {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify(payload),
      },
    })

    if (!response.ok) {
      const result = await response.json().catch(() => ({}))
      throw new Error(result.error || "Gagal membuat tugas.")
    }

    const result = await response.json()
    successMessage.value = `Tugas berhasil dibuat dengan ID ${result.id}.`
    resetForm()
  } catch (err) {
    if (isAuthRedirectError(err)) return
    errorMessage.value = err instanceof Error ? err.message : "Gagal membuat tugas."
  } finally {
    isSubmitting.value = false
  }
}

onMounted(() => {
  loadChildren()
  loadRewards()
})
</script>

<template>
  <div class="page">
    <AdminTopbar kicker="Dashboard Orang Tua" title="Tambah Tugas" />

    <main class="content">
      <section class="form-panel">
        <div class="panel-header">
          <div>
            <p class="panel-eyebrow">Task Builder</p>
            <h2>Buat tugas baru untuk keluarga</h2>
            <p class="panel-subtitle">
              Isi detail tugas dengan ringkas agar anak langsung paham apa yang perlu dikerjakan.
            </p>
          </div>
        </div>

        <form class="task-form" @submit.prevent="submitTask">
          <p v-if="errorMessage" class="form-alert error">{{ errorMessage }}</p>
          <p v-if="successMessage" class="form-alert success">{{ successMessage }}</p>

          <div class="field-grid">
            <div class="field">
              <label for="type">Tipe Tugas</label>
              <select
                id="type"
                v-model="taskType"
                @change="taskType === 'PUBLIC' ? (taskAssignedChildId = '') : null"
              >
                <option value="PERSONAL">PERSONAL</option>
                <option value="PUBLIC">PUBLIC</option>
              </select>
              <p class="field-help">PERSONAL wajib pilih anak, PUBLIC tidak boleh ter-assign.</p>
            </div>
            <div class="field">
              <label for="status">Status</label>
              <select id="status" v-model="taskStatus">
                <option value="ACTIVE">ACTIVE</option>
                <option value="ARCHIVED">ARCHIVED</option>
              </select>
              <p class="field-help">&nbsp;</p>
            </div>
          </div>

          <div class="field">
            <label for="judul">Judul Tugas</label>
            <input id="judul" v-model="taskTitle" type="text" placeholder="Contoh: Rapikan tempat tidur" />
          </div>

          <div class="field">
            <label for="deskripsi">Deskripsi</label>
            <textarea
              id="deskripsi"
              v-model="taskDescription"
              rows="3"
              placeholder="Jelaskan instruksi tugas dengan singkat."
            />
          </div>

          <div class="field-grid">
            <div class="field">
              <label for="assigned-child">Tugaskan ke Anak</label>
              <select id="assigned-child" v-model="taskAssignedChildId" :disabled="!canSelectChild">
                <option value="">{{ isLoadingChildren ? "Memuat..." : "Pilih anak" }}</option>
                <option v-for="child in children" :key="child.id" :value="String(child.id)">
                  {{ child.display_name }}
                </option>
              </select>
              <p class="field-help">
                {{ canSelectChild ? "Wajib untuk PERSONAL." : "Otomatis kosong untuk PUBLIC." }}
              </p>
            </div>
            <div class="field">
              <label for="due-at">Deadline</label>
              <input id="due-at" v-model="taskDueAt" type="datetime-local" />
              <p class="field-help">&nbsp;</p>
            </div>
            <div class="field">
              <label for="priority">Prioritas</label>
              <select id="priority" v-model="taskPriority">
                <option value="0">0 - Normal</option>
                <option value="1">1 - Penting</option>
                <option value="2">2 - Mendesak</option>
                <option value="3">3 - Kritis</option>
              </select>
              <p class="field-help">&nbsp;</p>
            </div>
          </div>

          <div class="field">
            <label class="checkbox-field">
              <input v-model="requiresApproval" type="checkbox" />
              Butuh persetujuan orang tua
            </label>
          </div>

          <div class="field-grid">
            <div class="field">
              <label for="reward-mode">Mode Reward</label>
              <select id="reward-mode" v-model="rewardMode">
                <option value="NONE">NONE</option>
                <option value="POINTS">POINTS</option>
                <option value="DIRECT">DIRECT</option>
                <option value="BOTH">BOTH</option>
              </select>
              <p class="field-help">NONE tidak memberi poin/hadiah.</p>
            </div>
            <div class="field">
              <label for="earn-points">Earn Points</label>
              <input
                id="earn-points"
                v-model="earnPoints"
                type="number"
                min="0"
                :disabled="!needsPoints"
              />
              <p class="field-help">{{ needsPoints ? "Wajib > 0 untuk POINTS/BOTH." : "Harus 0 jika bukan mode points." }}</p>
            </div>
            <div class="field">
              <label for="direct-reward">Direct Reward</label>
              <select id="direct-reward" v-model="directRewardId" :disabled="!needsDirectReward">
                <option value="">{{ isLoadingRewards ? "Memuat..." : "Pilih reward" }}</option>
                <option v-for="reward in rewards" :key="reward.id" :value="String(reward.id)">
                  {{ reward.name }}
                </option>
              </select>
              <p class="field-help">{{ needsDirectReward ? "Wajib untuk DIRECT/BOTH." : "Kosongkan untuk NONE/POINTS." }}</p>
            </div>
            <div class="field">
              <label for="direct-qty">Qty Direct Reward</label>
              <input
                id="direct-qty"
                v-model="directRewardQty"
                type="number"
                min="1"
                :disabled="!needsDirectReward"
              />
              <p class="field-help">&nbsp;</p>
            </div>
          </div>

          <div class="field-grid">
            <div class="field">
              <label class="checkbox-field">
                <input v-model="allowChildUploadProof" type="checkbox" />
                Izinkan anak upload bukti
              </label>
            </div>
            <div class="field">
              <label for="max-proof">Maks Foto Bukti</label>
              <input id="max-proof" v-model="maxProofPhotos" type="number" min="1" max="20" />
              <p class="field-help">Default 3.</p>
            </div>
          </div>

          <div class="field">
            <div class="field-inline-head">
              <label>Lampiran Instruksi (Metadata)</label>
              <button class="btn btn-light" type="button" @click="addAttachment">Tambah Lampiran</button>
            </div>
            <div v-if="taskAttachments.length === 0" class="field-help">Tidak ada lampiran metadata.</div>
            <div v-for="(item, index) in taskAttachments" :key="index" class="attachment-card">
              <div class="field-grid">
                <div class="field">
                  <label :for="`attachment-kind-${index}`">Kind</label>
                  <select :id="`attachment-kind-${index}`" v-model="item.kind">
                    <option value="INSTRUCTION">INSTRUCTION</option>
                    <option value="BEFORE">BEFORE</option>
                    <option value="REFERENCE">REFERENCE</option>
                  </select>
                </div>
                <div class="field">
                  <label :for="`attachment-storage-${index}`">Storage Key</label>
                  <input :id="`attachment-storage-${index}`" v-model="item.storage_key" type="text" placeholder="tasks/xxx.jpg" />
                </div>
                <div class="field">
                  <label :for="`attachment-url-${index}`">Public URL</label>
                  <input :id="`attachment-url-${index}`" v-model="item.public_url" type="text" placeholder="https://..." />
                </div>
                <div class="field">
                  <label :for="`attachment-mime-${index}`">MIME Type</label>
                  <input :id="`attachment-mime-${index}`" v-model="item.mime_type" type="text" placeholder="image/jpeg" />
                </div>
                <div class="field">
                  <label :for="`attachment-size-${index}`">Size (bytes)</label>
                  <input :id="`attachment-size-${index}`" v-model="item.size_bytes" type="number" min="0" />
                </div>
                <div class="field">
                  <label :for="`attachment-width-${index}`">Width</label>
                  <input :id="`attachment-width-${index}`" v-model="item.width" type="number" min="0" />
                </div>
                <div class="field">
                  <label :for="`attachment-height-${index}`">Height</label>
                  <input :id="`attachment-height-${index}`" v-model="item.height" type="number" min="0" />
                </div>
              </div>
              <button class="btn btn-light" type="button" @click="removeAttachment(index)">Hapus Lampiran</button>
            </div>
          </div>

          <div class="field-grid">
            <div class="field">
              <label for="schedule-type">Jadwal</label>
              <select id="schedule-type" v-model="scheduleType">
                <option value="NONE">Tanpa jadwal</option>
                <option value="ONCE">ONCE</option>
                <option value="DAILY">DAILY</option>
                <option value="WEEKLY">WEEKLY</option>
                <option value="MONTHLY">MONTHLY</option>
                <option value="CUSTOM_CRON">CUSTOM_CRON</option>
              </select>
              <p class="field-help">&nbsp;</p>
            </div>
            <div class="field">
              <label for="schedule-start">Mulai</label>
              <input id="schedule-start" v-model="scheduleStartDate" type="datetime-local" :disabled="scheduleType === 'NONE'" />
              <p class="field-help">&nbsp;</p>
            </div>
            <div class="field">
              <label for="schedule-end">Selesai</label>
              <input id="schedule-end" v-model="scheduleEndDate" type="datetime-local" :disabled="scheduleType === 'NONE'" />
              <p class="field-help">&nbsp;</p>
            </div>
          </div>

          <div class="field" v-if="scheduleType !== 'NONE'">
            <label for="rrule">RRULE / Cron</label>
            <textarea
              id="rrule"
              v-model="scheduleRRule"
              rows="2"
              placeholder="Opsional. Contoh: FREQ=DAILY;INTERVAL=1"
            />
          </div>

          <div class="form-actions">
            <button class="btn btn-light" type="button" @click="cancel">Batalkan</button>
            <button class="btn btn-dark" type="submit" :disabled="isSubmitting">
              {{ isSubmitting ? "Menyimpan..." : "Simpan Tugas" }}
            </button>
          </div>
        </form>
      </section>

      <aside class="side-panel">
        <div class="preview-card">
          <div class="preview-header">
            <p class="preview-eyebrow">Pratinjau</p>
            <span class="badge">{{ taskType }}</span>
          </div>
          <h3>{{ taskTitle || "Judul tugas belum diisi" }}</h3>
          <p class="preview-time">{{ dueAtLabel }}</p>
          <p class="preview-desc">
            {{ taskDescription || "Deskripsi tugas akan muncul di sini." }}
          </p>
          <div class="preview-meta">
            <div>
              <p class="meta-label">Anak</p>
              <p class="meta-value">{{ childLabel }}</p>
            </div>
            <div>
              <p class="meta-label">Prioritas</p>
              <p class="meta-value">{{ taskPriority }}</p>
            </div>
            <div>
              <p class="meta-label">Jadwal</p>
              <p class="meta-value">{{ scheduleLabel }}</p>
            </div>
            <div>
              <p class="meta-label">Reward</p>
              <p class="meta-value">{{ rewardLabel }}</p>
            </div>
          </div>
        </div>

        <div class="tips-card">
          <h4>Panduan Pengisian</h4>
          <ul>
            <li>Tugas personal harus ditujukan ke satu anak tertentu.</li>
            <li>Tugas publik bisa dilihat bersama tanpa memilih anak lebih dulu.</li>
            <li>Jadwal hanya dipakai jika kamu memilih tipe pengulangan.</li>
          </ul>
        </div>

        <div class="template-card">
          <h4>Template Cepat</h4>
          <div class="template-list">
            <button
              v-for="template in activeTemplates"
              :key="template.title"
              class="template-item"
              type="button"
              @click="applyTemplate(template)"
            >
              <span class="template-title">{{ template.title }}</span>
              <span class="template-meta">{{ template.type }} • Priority {{ template.priority }}</span>
            </button>
          </div>
        </div>
      </aside>
    </main>
  </div>
</template>

<style scoped>
@import url("https://fonts.googleapis.com/css2?family=Baloo+2:wght@600;700&family=Nunito:wght@400;600;700&display=swap");

:global(body) {
  font-family: "Nunito", "Helvetica Neue", Arial, sans-serif;
  background: radial-gradient(circle at top, #fff3dc 0%, #f0f6ff 40%, #f7f0ff 100%);
  color: #1e1f26;
}

.page {
  min-height: 100vh;
  padding: 32px 48px 64px;
  display: flex;
  flex-direction: column;
  gap: 28px;
}

.btn {
  border: none;
  border-radius: 999px;
  padding: 10px 18px;
  font-weight: 700;
  font-size: 0.95rem;
  cursor: pointer;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.btn-dark {
  background: #1f2230;
  color: #fff;
  box-shadow: 0 14px 24px rgba(31, 34, 48, 0.25);
}

.btn-light {
  background: #f2f3ff;
  color: #3b3f57;
}

.btn:disabled {
  cursor: not-allowed;
  opacity: 0.7;
  transform: none;
}

.btn:hover {
  transform: translateY(-1px);
}

.content {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(260px, 1fr);
  gap: 28px;
}

.form-panel {
  background: #ffffff;
  border-radius: 28px;
  padding: 28px;
  box-shadow: 0 24px 60px rgba(33, 38, 70, 0.08);
}

.panel-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 24px;
}

.panel-eyebrow {
  margin: 0;
  font-size: 0.8rem;
  letter-spacing: 1px;
  text-transform: uppercase;
  color: #ff8f5f;
  font-weight: 700;
}

.panel-header h2 {
  margin: 6px 0 8px;
  font-family: "Baloo 2", cursive;
  font-size: 1.9rem;
}

.panel-subtitle {
  margin: 0;
  color: #5f6270;
}

.task-form {
  display: grid;
  gap: 18px;
}

.form-alert {
  margin: 0;
  padding: 10px 12px;
  border-radius: 12px;
  font-weight: 600;
  font-size: 0.9rem;
}

.form-alert.error {
  background: #ffe7e7;
  color: #b84141;
}

.form-alert.success {
  background: #e8f7ef;
  color: #2c7b51;
}

.field {
  display: grid;
  gap: 8px;
}

.field-inline-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.field-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
  gap: 16px;
}

.attachment-card {
  display: grid;
  gap: 12px;
  background: #f7f8ff;
  border: 1px solid #e0e1f1;
  border-radius: 14px;
  padding: 12px;
}

label {
  font-weight: 700;
  color: #2b2d3a;
}

.field-help {
  margin: 0;
  font-size: 0.8rem;
  color: #777a8a;
}

.checkbox-field {
  display: flex;
  align-items: center;
  gap: 10px;
  font-weight: 700;
}

input,
select,
textarea {
  border: 1px solid #e0e1f1;
  border-radius: 14px;
  padding: 12px 14px;
  font-family: inherit;
  font-size: 0.95rem;
  background: #f9f9ff;
  outline: none;
}

textarea {
  resize: vertical;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}

.side-panel {
  display: grid;
  gap: 20px;
  align-content: start;
}

.preview-card {
  background: linear-gradient(160deg, #ffe5c4, #ffe4f0);
  border-radius: 24px;
  padding: 20px;
  box-shadow: 0 18px 36px rgba(33, 38, 70, 0.12);
}

.preview-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.preview-eyebrow {
  margin: 0;
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 1px;
  font-weight: 700;
  color: #b35b2e;
}

.badge {
  background: #1f2230;
  color: #fff;
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 0.75rem;
  font-weight: 700;
}

.preview-card h3 {
  margin: 14px 0 6px;
  font-size: 1.4rem;
}

.preview-time {
  margin: 0 0 12px;
  color: #5d4a4a;
  font-weight: 600;
}

.preview-desc {
  margin: 0 0 18px;
  color: #5e5660;
}

.preview-meta {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  background: #ffffffb3;
  padding: 12px;
  border-radius: 16px;
}

.meta-label {
  margin: 0;
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 1px;
  color: #7b6a7b;
}

.meta-value {
  margin: 4px 0 0;
  font-weight: 700;
}

.tips-card,
.template-card {
  background: #ffffff;
  border-radius: 22px;
  padding: 18px;
  box-shadow: 0 16px 30px rgba(33, 38, 70, 0.08);
}

.tips-card h4,
.template-card h4 {
  margin: 0 0 12px;
  font-size: 1.05rem;
}

.tips-card ul {
  margin: 0;
  padding-left: 18px;
  color: #5f6170;
  display: grid;
  gap: 6px;
}

.template-list {
  display: grid;
  gap: 10px;
}

.template-item {
  border: none;
  background: #f6f4ff;
  border-radius: 16px;
  padding: 12px 14px;
  text-align: left;
  display: grid;
  gap: 4px;
  cursor: pointer;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.template-title {
  font-weight: 700;
}

.template-meta {
  font-size: 0.85rem;
  color: #6f6d7d;
}

.template-item:hover {
  transform: translateY(-2px);
  box-shadow: 0 12px 20px rgba(58, 46, 104, 0.12);
}

@media (max-width: 1100px) {
  .content {
    grid-template-columns: 1fr;
  }

  .form-actions {
    justify-content: flex-start;
  }
}

@media (max-width: 720px) {
  .page {
    padding: 24px;
  }

  .field-grid {
    grid-template-columns: 1fr;
  }

  .panel-header {
    flex-direction: column;
    align-items: flex-start;
  }
}
</style>
