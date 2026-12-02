<script setup>
import { ref } from "vue"
import { useRouter } from "vue-router"

const router = useRouter()

const familyName = ref("")
const parentName = ref("")
const email = ref("")
const pin = ref("")
const timezone = ref("Asia/Jakarta")
const isLoading = ref(false)
const errorMessage = ref("")
const successMessage = ref("")

const apiBase = import.meta.env.VITE_API_BASE_URL || "http://localhost:8080"

const submitRegister = async () => {
  errorMessage.value = ""
  successMessage.value = ""

  if (!familyName.value || !parentName.value || !email.value || !pin.value) {
    errorMessage.value = "Semua field wajib diisi."
    return
  }
  if (pin.value.length < 4 || pin.value.length > 6) {
    errorMessage.value = "PIN harus 4-6 digit."
    return
  }

  isLoading.value = true
  try {
    const response = await fetch(`${apiBase}/api/register/family`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        family_name: familyName.value.trim(),
        parent_name: parentName.value.trim(),
        email: email.value.trim(),
        pin: pin.value,
        timezone: timezone.value,
      }),
    })

    if (!response.ok) {
      const payload = await response.json().catch(() => ({}))
      throw new Error(payload.error || "Gagal membuat keluarga baru.")
    }

    successMessage.value = "Keluarga berhasil dibuat. Silakan login dengan akun orang tua."
    familyName.value = ""
    parentName.value = ""
    email.value = ""
    pin.value = ""
    setTimeout(() => {
      router.push({ name: "admin-login" })
    }, 800)
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : "Gagal membuat keluarga baru."
  } finally {
    isLoading.value = false
  }
}
</script>

<template>
  <div class="register-shell">
    <div class="ambient">
      <span></span>
      <span></span>
      <span></span>
    </div>

    <section class="register-left">
      <div class="brand">
        <div class="brand-mark">
          <span></span>
        </div>
        <div>
          <p class="brand-kicker">Buat Keluarga Baru</p>
          <h1>Rutin Ku</h1>
        </div>
      </div>

      <div class="headline">
        <h2>Mulai rutinitas keluarga dari satu akun parent.</h2>
        <p>
          Buat keluarga, daftarkan orang tua pertama, lalu lanjutkan menambah akun anak dan tugas harian.
        </p>
      </div>

      <div class="register-notes">
        <div class="note-card">
          <p class="note-title">1 Akun Parent</p>
          <p class="note-value">Sebagai admin keluarga</p>
        </div>
        <div class="note-card">
          <p class="note-title">PIN Cepat</p>
          <p class="note-value">4-6 digit untuk login</p>
        </div>
      </div>
    </section>

    <section class="register-right">
      <div class="form-card">
        <div class="form-header">
          <p class="form-eyebrow">Registrasi</p>
          <h3>Buat Keluarga Baru</h3>
          <p class="form-subtitle">Data ini akan membuat keluarga dan akun parent pertama.</p>
        </div>

        <form class="form-body" @submit.prevent="submitRegister">
          <label class="field">
            <span>Nama Keluarga</span>
            <input v-model="familyName" type="text" placeholder="Contoh: Keluarga Dika" />
          </label>
          <label class="field">
            <span>Nama Orang Tua</span>
            <input v-model="parentName" type="text" placeholder="Contoh: Bunda Rani" />
          </label>
          <label class="field">
            <span>Email Orang Tua</span>
            <input v-model="email" type="email" placeholder="parent@rutinku.id" autocomplete="email" />
          </label>
          <label class="field">
            <span>PIN Admin</span>
            <input v-model="pin" type="password" placeholder="••••••" inputmode="numeric" />
          </label>
          <label class="field">
            <span>Timezone</span>
            <select v-model="timezone">
              <option value="Asia/Jakarta">Asia/Jakarta</option>
              <option value="Asia/Makassar">Asia/Makassar</option>
              <option value="Asia/Jayapura">Asia/Jayapura</option>
            </select>
          </label>

          <p v-if="errorMessage" class="form-error">{{ errorMessage }}</p>
          <p v-if="successMessage" class="form-success">{{ successMessage }}</p>

          <button class="btn-primary" type="submit" :disabled="isLoading">
            {{ isLoading ? "Membuat..." : "Buat Keluarga" }}
          </button>
        </form>

        <div class="form-footer">
          <p>Sudah punya akun keluarga?</p>
          <RouterLink class="link" :to="{ name: 'admin-login' }">Masuk di sini</RouterLink>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
@import url("https://fonts.googleapis.com/css2?family=Manrope:wght@300;400;600;700;800&family=Playfair+Display:wght@600;700&display=swap");

:root {
  color-scheme: light;
}

.register-shell {
  min-height: 100vh;
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
  background: radial-gradient(circle at top left, #fff3d9 0%, #f7f0ff 35%, #f0f9ff 100%);
  position: relative;
  overflow: hidden;
  font-family: "Manrope", sans-serif;
  color: #1f1a17;
}

.ambient span {
  position: absolute;
  border-radius: 999px;
  opacity: 0.35;
  animation: float 12s ease-in-out infinite;
}

.ambient span:nth-child(1) {
  width: 280px;
  height: 280px;
  background: #ffd28f;
  top: -60px;
  left: -40px;
}

.ambient span:nth-child(2) {
  width: 220px;
  height: 220px;
  background: #b4c6ff;
  bottom: 40px;
  left: 30%;
  animation-delay: 2s;
}

.ambient span:nth-child(3) {
  width: 320px;
  height: 320px;
  background: #ffb3c7;
  top: 20%;
  right: -120px;
  animation-delay: 4s;
}

.register-left,
.register-right {
  padding: 64px 56px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  position: relative;
  z-index: 1;
}

.brand {
  display: flex;
  align-items: center;
  gap: 14px;
}

.brand-mark {
  width: 44px;
  height: 44px;
  border-radius: 14px;
  background: #1f1a17;
  display: grid;
  place-items: center;
}

.brand-mark span {
  display: block;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: #ffd28f;
}

.brand-kicker {
  font-size: 0.85rem;
  text-transform: uppercase;
  letter-spacing: 0.18em;
  margin: 0;
}

.brand h1 {
  font-family: "Playfair Display", serif;
  font-size: 2.4rem;
  margin: 2px 0 0;
}

.headline {
  margin-top: 44px;
  max-width: 520px;
}

.headline h2 {
  font-family: "Playfair Display", serif;
  font-size: clamp(2rem, 4vw, 3.8rem);
  line-height: 1.05;
  margin: 0 0 16px;
}

.headline p {
  font-size: 1.05rem;
  line-height: 1.7;
  color: #534c49;
  margin: 0;
}

.register-notes {
  display: flex;
  gap: 18px;
  margin-top: 38px;
  flex-wrap: wrap;
}

.note-card {
  padding: 18px 20px;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.64);
  backdrop-filter: blur(12px);
  box-shadow: 0 18px 30px rgba(72, 55, 38, 0.08);
}

.note-title,
.note-value {
  margin: 0;
}

.note-title {
  font-size: 0.85rem;
  text-transform: uppercase;
  letter-spacing: 0.15em;
  color: #7b6f68;
}

.note-value {
  margin-top: 8px;
  font-weight: 700;
  font-size: 1rem;
}

.form-card {
  width: min(100%, 460px);
  margin-left: auto;
  background: rgba(255, 255, 255, 0.78);
  border: 1px solid rgba(255, 255, 255, 0.72);
  border-radius: 28px;
  padding: 32px;
  box-shadow: 0 30px 70px rgba(43, 37, 31, 0.12);
  backdrop-filter: blur(14px);
}

.form-header h3 {
  margin: 8px 0 10px;
  font-size: 1.8rem;
}

.form-eyebrow {
  margin: 0;
  font-size: 0.78rem;
  text-transform: uppercase;
  letter-spacing: 0.2em;
  color: #8d7564;
  font-weight: 700;
}

.form-subtitle {
  margin: 0;
  color: #655b55;
  line-height: 1.6;
}

.form-body {
  margin-top: 24px;
  display: grid;
  gap: 16px;
}

.field {
  display: grid;
  gap: 8px;
}

.field span {
  font-size: 0.92rem;
  font-weight: 700;
}

.field input,
.field select {
  border: 1px solid #eadfd8;
  background: #fffdfa;
  border-radius: 16px;
  padding: 14px 16px;
  font-size: 1rem;
  font-family: inherit;
  color: #1f1a17;
}

.form-error,
.form-success {
  margin: 0;
  border-radius: 14px;
  padding: 12px 14px;
  font-size: 0.92rem;
  line-height: 1.5;
}

.form-error {
  background: #ffe9e6;
  color: #a53a2b;
}

.form-success {
  background: #e6f6ec;
  color: #2f7e53;
}

.btn-primary {
  border: none;
  border-radius: 16px;
  padding: 14px 16px;
  background: linear-gradient(135deg, #1f1a17, #3a2f28);
  color: #fff;
  font-size: 1rem;
  font-weight: 700;
  cursor: pointer;
}

.btn-primary:disabled {
  opacity: 0.7;
  cursor: wait;
}

.form-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: 22px;
  font-size: 0.95rem;
}

.form-footer p {
  margin: 0;
  color: #655b55;
}

.link {
  color: #3f59b7;
  font-weight: 700;
  text-decoration: none;
}

@keyframes float {
  0%,
  100% {
    transform: translateY(0px);
  }
  50% {
    transform: translateY(-16px);
  }
}

@media (max-width: 960px) {
  .register-left,
  .register-right {
    padding: 40px 24px;
  }

  .headline {
    margin-top: 28px;
  }

  .form-card {
    margin: 0;
    width: 100%;
  }
}
</style>
