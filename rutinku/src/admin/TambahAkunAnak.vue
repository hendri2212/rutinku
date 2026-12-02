<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from "vue"
import { useRouter } from "vue-router"
import AdminTopbar from "./components/AdminTopbar.vue"
import { authFetch, isAuthRedirectError } from "../shared/auth"

const router = useRouter()

const childName = ref("")
const childNickname = ref("")
const childPin = ref("")
const childPinConfirm = ref("")
const childStatus = ref("ACTIVE")
const avatarFile = ref(null)
const avatarPreview = ref("")

const isSubmitting = ref(false)
const isLoadingChildren = ref(false)
const errorMessage = ref("")
const successMessage = ref("")
const childrenErrorMessage = ref("")
const children = ref([])
const pinDialog = ref(null)
const selectedChild = ref(null)
const newPin = ref("")
const newPinConfirm = ref("")
const isSavingPin = ref(false)
const pinErrorMessage = ref("")
const pinSuccessMessage = ref("")

const apiBase = import.meta.env.VITE_API_BASE_URL || "http://localhost:8080"

const displayName = computed(() => {
  const nickname = childNickname.value.trim()
  if (nickname) return nickname
  return childName.value.trim()
})

const previewName = computed(() => displayName.value || "Nama Anak")

const previewInitials = computed(() => {
  const name = displayName.value || childName.value.trim()
  if (!name) return "NA"
  const parts = name.split(" ").filter(Boolean)
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase()
  return `${parts[0][0]}${parts[1][0]}`.toUpperCase()
})

const childCountLabel = computed(() => {
  if (children.value.length === 0) return "Belum ada akun anak"
  if (children.value.length === 1) return "1 akun anak"
  return `${children.value.length} akun anak`
})

const getInitials = (name) => {
  const value = String(name || "").trim()
  if (!value) return "NA"
  const parts = value.split(" ").filter(Boolean)
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase()
  return `${parts[0][0]}${parts[1][0]}`.toUpperCase()
}

const loadChildren = async () => {
  isLoadingChildren.value = true
  childrenErrorMessage.value = ""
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
  } catch (err) {
    if (isAuthRedirectError(err)) return
    childrenErrorMessage.value =
      err instanceof Error ? err.message : "Gagal memuat daftar anak."
  } finally {
    isLoadingChildren.value = false
  }
}

const handleAvatarChange = (event) => {
  const file = event.target.files?.[0] || null
  avatarFile.value = file
  if (avatarPreview.value) {
    URL.revokeObjectURL(avatarPreview.value)
    avatarPreview.value = ""
  }
  if (file) {
    avatarPreview.value = URL.createObjectURL(file)
  }
}

const resetForm = () => {
  childName.value = ""
  childNickname.value = ""
  childPin.value = ""
  childPinConfirm.value = ""
  childStatus.value = "ACTIVE"
  avatarFile.value = null
  if (avatarPreview.value) {
    URL.revokeObjectURL(avatarPreview.value)
    avatarPreview.value = ""
  }
}

const submitChild = async () => {
  errorMessage.value = ""
  successMessage.value = ""

  if (!childName.value.trim()) {
    errorMessage.value = "Nama anak wajib diisi."
    return
  }
  if (!childPin.value || childPin.value.length < 4 || childPin.value.length > 6) {
    errorMessage.value = "PIN harus 4-6 digit."
    return
  }
  if (childPin.value !== childPinConfirm.value) {
    errorMessage.value = "Konfirmasi PIN belum sama."
    return
  }

  isSubmitting.value = true
  try {
    const response = await authFetch({
      portal: "admin",
      apiBase,
      router,
      path: "/api/children",
      init: {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          display_name: childName.value.trim(),
          nickname: childNickname.value.trim() || null,
          pin: childPin.value,
          status: childStatus.value,
        }),
      },
    })

    if (!response.ok) {
      const payload = await response.json().catch(() => ({}))
      throw new Error(payload.error || "Gagal menambahkan akun anak.")
    }

    successMessage.value = "Akun anak berhasil ditambahkan."
    resetForm()
    await loadChildren()
  } catch (err) {
    if (isAuthRedirectError(err)) return
    errorMessage.value = err instanceof Error ? err.message : "Gagal menambahkan akun anak."
  } finally {
    isSubmitting.value = false
  }
}

const cancel = async () => {
  await router.push({ name: "admin-dashboard" })
}

const goToCreateTask = async (childId) => {
  await router.push({
    name: "admin-tambah-tugas",
    query: { child_id: String(childId) },
  })
}

const openPinDialog = (child) => {
  selectedChild.value = child
  pinSuccessMessage.value = ""
  pinDialog.value.showModal()
}

const resetPinForm = () => {
  selectedChild.value = null
  newPin.value = ""
  newPinConfirm.value = ""
  pinErrorMessage.value = ""
}

const updateChildPin = async () => {
  if (isSavingPin.value) return
  pinErrorMessage.value = ""

  if (!/^[0-9]{4,6}$/.test(newPin.value)) {
    pinErrorMessage.value = "PIN harus 4-6 digit."
    return
  }
  if (newPin.value !== newPinConfirm.value) {
    pinErrorMessage.value = "Konfirmasi PIN belum sama."
    return
  }

  const child = selectedChild.value
  isSavingPin.value = true
  try {
    const response = await authFetch({
      portal: "admin",
      apiBase,
      router,
      path: `/api/children/${child.id}/pin`,
      init: {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ pin: newPin.value }),
      },
    })

    if (!response.ok) {
      const payload = await response.json().catch(() => ({}))
      throw new Error(payload.error || "Gagal mengubah PIN anak.")
    }

    pinSuccessMessage.value = `PIN ${child.display_name} berhasil diubah.`
    pinDialog.value?.close()
  } catch (err) {
    if (isAuthRedirectError(err)) return
    pinErrorMessage.value = err instanceof Error ? err.message : "Gagal mengubah PIN anak."
  } finally {
    isSavingPin.value = false
  }
}

onBeforeUnmount(() => {
  if (avatarPreview.value) {
    URL.revokeObjectURL(avatarPreview.value)
  }
})

onMounted(() => {
  loadChildren()
})
</script>

<template>
  <div class="page">
    <AdminTopbar kicker="Management Keluarga" title="Tambah Akun Anak" />

    <main class="content">
      <section class="form-panel">
        <div class="panel-header">
          <div>
            <p class="panel-eyebrow">Akun Baru</p>
            <h2>Daftarkan akun anak dengan cepat</h2>
            <p class="panel-subtitle">
              Isi data dasar anak untuk mulai menerima tugas, poin, dan reward.
            </p>
          </div>
        </div>

        <form class="child-form" @submit.prevent="submitChild">
          <p v-if="errorMessage" class="form-alert error">{{ errorMessage }}</p>
          <p v-if="successMessage" class="form-alert success">{{ successMessage }}</p>
          <div class="field-grid">
            <div class="field">
              <label for="child-name">Nama Anak</label>
              <input
                id="child-name"
                v-model="childName"
                type="text"
                placeholder="Contoh: Dika"
              />
            </div>
            <div class="field">
              <label for="child-nickname">Nama Panggilan</label>
              <input
                id="child-nickname"
                v-model="childNickname"
                type="text"
                placeholder="Contoh: Dik"
              />
            </div>
          </div>

          <div class="field-grid">
            <div class="field">
              <label for="child-pin">PIN Anak</label>
              <input
                id="child-pin"
                v-model="childPin"
                type="password"
                placeholder="••••••"
                inputmode="numeric"
              />
              <p class="field-help">Gunakan 4-6 digit agar mudah diingat anak.</p>
            </div>
            <div class="field">
              <label for="child-pin-confirm">Konfirmasi PIN</label>
              <input
                id="child-pin-confirm"
                v-model="childPinConfirm"
                type="password"
                placeholder="••••••"
                inputmode="numeric"
              />
              <p class="field-help">&nbsp;</p>
            </div>
          </div>

          <div class="field-grid">
            <div class="field">
              <label for="child-avatar">Avatar</label>
              <input id="child-avatar" type="file" accept="image/*" @change="handleAvatarChange" />
              <p class="field-help">Opsional, hanya untuk preview lokal.</p>
            </div>
            <div class="field">
              <label for="child-status">Status</label>
              <select id="child-status" v-model="childStatus">
                <option>ACTIVE</option>
                <option>SUSPENDED</option>
              </select>
              <p class="field-help">&nbsp;</p>
            </div>
          </div>

          <div class="form-actions">
            <button class="btn btn-light" type="button" @click="cancel">Batal</button>
            <button class="btn btn-dark" type="submit" :disabled="isSubmitting">
              {{ isSubmitting ? "Menyimpan..." : "Simpan Akun" }}
            </button>
          </div>
        </form>
      </section>

      <aside class="side-panel">
        <div class="side-card">
          <h3>Preview</h3>
          <div class="preview">
            <div class="preview-avatar">
              <img v-if="avatarPreview" :src="avatarPreview" alt="Avatar anak" />
              <span v-else>{{ previewInitials }}</span>
            </div>
            <div>
              <p class="preview-name">{{ previewName }}</p>
              <p class="preview-role">
                {{ childStatus === "SUSPENDED" ? "Akun Ditangguhkan" : "Child Account" }}
              </p>
            </div>
          </div>
          <p class="preview-note">
            Setelah dibuat, anak bisa login dengan PIN dan melihat tugasnya sendiri.
          </p>
        </div>

        <div class="side-card">
          <div class="side-card-header">
            <div>
              <h3>Daftar Anak</h3>
              <p class="side-card-subtitle">{{ childCountLabel }}</p>
            </div>
            <button class="mini-action" type="button" @click="loadChildren" :disabled="isLoadingChildren">
              {{ isLoadingChildren ? "Memuat..." : "Refresh" }}
            </button>
          </div>

          <p role="status" :class="{ 'form-alert success': pinSuccessMessage }">
            {{ pinSuccessMessage }}
          </p>
          <p v-if="childrenErrorMessage" class="list-feedback error">{{ childrenErrorMessage }}</p>
          <p v-else-if="isLoadingChildren" class="list-feedback">Memuat data anak...</p>
          <p v-else-if="children.length === 0" class="list-feedback">
            Belum ada akun anak di keluarga ini.
          </p>

          <div v-else class="child-list">
            <article v-for="child in children" :key="child.id" class="child-item">
              <div class="child-avatar">
                <img v-if="child.avatar_url" :src="child.avatar_url" :alt="child.display_name" />
                <span v-else>{{ getInitials(child.display_name) }}</span>
              </div>
              <div class="child-info">
                <p class="child-name">{{ child.display_name }}</p>
                <p class="child-meta">
                  {{ child.status === "SUSPENDED" ? "Ditangguhkan" : "Aktif" }}
                </p>
              </div>
              <div class="child-actions">
                <button class="mini-action" type="button" @click="openPinDialog(child)">
                  Ubah PIN
                </button>
                <button class="mini-action" type="button" @click="goToCreateTask(child.id)">
                  Buat Tugas
                </button>
              </div>
            </article>
          </div>
        </div>
      </aside>
    </main>

    <dialog
      ref="pinDialog"
      class="pin-dialog"
      aria-labelledby="pin-dialog-title"
      @close="resetPinForm"
      @cancel="isSavingPin && $event.preventDefault()"
    >
      <h2 id="pin-dialog-title">Ubah PIN {{ selectedChild?.display_name }}</h2>
      <form class="pin-form" @submit.prevent="updateChildPin">
        <p v-if="pinErrorMessage" class="form-alert error" role="alert">{{ pinErrorMessage }}</p>
        <div class="field">
          <label for="new-child-pin">PIN Baru</label>
          <input
            id="new-child-pin"
            v-model="newPin"
            type="password"
            inputmode="numeric"
            autocomplete="new-password"
            aria-describedby="new-pin-hint"
            :disabled="isSavingPin"
            autofocus
          />
          <p id="new-pin-hint" class="field-help">Gunakan 4–6 digit.</p>
        </div>
        <div class="field">
          <label for="new-child-pin-confirm">Konfirmasi PIN Baru</label>
          <input
            id="new-child-pin-confirm"
            v-model="newPinConfirm"
            type="password"
            inputmode="numeric"
            autocomplete="new-password"
            :disabled="isSavingPin"
          />
        </div>
        <div class="form-actions">
          <button class="btn btn-light" type="button" :disabled="isSavingPin" @click="pinDialog.close()">
            Batal
          </button>
          <button class="btn btn-dark" type="submit" :disabled="isSavingPin">
            {{ isSavingPin ? "Menyimpan..." : "Simpan PIN" }}
          </button>
        </div>
      </form>
    </dialog>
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
  display: flex;
  flex-direction: column;
  gap: 28px;
}

.content {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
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
  gap: 20px;
}

.panel-eyebrow {
  text-transform: uppercase;
  letter-spacing: 2px;
  font-size: 0.85rem;
  color: #ff8f5f;
  font-weight: 700;
  margin: 0 0 8px;
}

.panel-subtitle {
  margin: 0;
  color: #5b5e6a;
}

.child-form {
  margin-top: 24px;
  display: grid;
  gap: 20px;
}

.field-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 20px;
}

.field {
  display: grid;
  gap: 8px;
}

.field input,
.field select {
  border: 1px solid #e6e2f2;
  border-radius: 14px;
  padding: 12px 14px;
  font-size: 1rem;
  font-family: "Nunito", sans-serif;
}

.field-help {
  margin: 0;
  font-size: 0.85rem;
  color: #6b6a7a;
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

.form-actions {
  display: flex;
  gap: 12px;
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

.btn:disabled {
  cursor: not-allowed;
  opacity: 0.7;
  transform: none;
}

.btn-light {
  background: #f2f3ff;
  color: #3b3f57;
}

.btn:hover {
  transform: translateY(-1px);
}

.side-panel {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.side-card {
  background: #ffffff;
  padding: 24px;
  border-radius: 24px;
  box-shadow: 0 14px 30px rgba(30, 34, 66, 0.08);
}

.side-card-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}

.side-card-subtitle {
  margin: 4px 0 0;
  font-size: 0.85rem;
  color: #6c6f7a;
}

.mini-action {
  border: none;
  background: #f2f3ff;
  color: #3b3f57;
  border-radius: 999px;
  padding: 8px 12px;
  font-weight: 700;
  cursor: pointer;
}

.mini-action:disabled {
  cursor: wait;
  opacity: 0.75;
}

.preview {
  display: flex;
  align-items: center;
  gap: 12px;
  margin: 16px 0 12px;
}

.preview-avatar {
  width: 48px;
  height: 48px;
  border-radius: 16px;
  background: linear-gradient(160deg, #c3c9ff, #ffc6dd);
  color: #2c2f45;
  display: grid;
  place-items: center;
  font-weight: 700;
  overflow: hidden;
}

.preview-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.preview-avatar span {
  display: block;
}

.preview-name {
  margin: 0;
  font-weight: 700;
}

.preview-role {
  margin: 0;
  font-size: 0.85rem;
  color: #6c6f7a;
}

.preview-note {
  margin: 0;
  color: #5b5e6a;
  font-size: 0.9rem;
}

.list-feedback {
  margin: 0;
  color: #5b5e6a;
  font-size: 0.92rem;
}

.list-feedback.error {
  color: #b84141;
}

.child-list {
  display: grid;
  gap: 12px;
}

.child-item {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
  padding: 12px;
  border-radius: 16px;
  background: #f9fafc;
}

.child-avatar {
  width: 42px;
  height: 42px;
  border-radius: 14px;
  background: linear-gradient(160deg, #c3c9ff, #ffc6dd);
  color: #2c2f45;
  display: grid;
  place-items: center;
  font-weight: 700;
  overflow: hidden;
  flex-shrink: 0;
}

.child-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.child-info {
  min-width: 90px;
  flex: 1;
  overflow-wrap: anywhere;
}

.child-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.pin-dialog {
  width: min(380px, calc(100% - 32px));
  box-sizing: border-box;
  border: none;
  border-radius: 24px;
  padding: 24px;
  color: inherit;
}

.pin-dialog::backdrop {
  background: rgba(31, 34, 48, 0.45);
}

.pin-dialog h2 {
  margin: 0 0 16px;
  overflow-wrap: anywhere;
}

.pin-form {
  display: grid;
  gap: 16px;
}

.pin-form input {
  min-width: 0;
}

.child-name {
  margin: 0;
  font-weight: 700;
}

.child-meta {
  margin: 2px 0 0;
  font-size: 0.85rem;
  color: #6c6f7a;
}

@media (max-width: 1100px) {
  .content {
    grid-template-columns: 1fr;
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
