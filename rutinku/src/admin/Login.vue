<script setup>
import { ref } from "vue"
import { useRouter } from "vue-router"
import { setProfile, setToken } from "../shared/auth"

const router = useRouter()
const email = ref("")
const pin = ref("")
const isLoading = ref(false)
const errorMessage = ref("")

const apiBase = import.meta.env.VITE_API_BASE_URL || "http://localhost:8080"

const submitLogin = async () => {
  errorMessage.value = ""
  if (!email.value || !pin.value) {
    errorMessage.value = "Email dan PIN wajib diisi."
    return
  }

  isLoading.value = true
  try {
    const response = await fetch(`${apiBase}/api/login/admin`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email: email.value, password: pin.value }),
    })

    if (!response.ok) {
      const payload = await response.json().catch(() => ({}))
      throw new Error(payload.error || "Login gagal.")
    }

    const data = await response.json()
    if (!data?.token) {
      throw new Error("Token tidak ditemukan.")
    }

    setToken("admin", data.token)
    const meResponse = await fetch(`${apiBase}/api/me`, {
      headers: { Authorization: `Bearer ${data.token}` },
    })
    if (meResponse.ok) {
      const profile = await meResponse.json()
      setProfile("admin", profile)
    }
    await router.push({ name: "admin-dashboard" })
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : "Login gagal."
  } finally {
    isLoading.value = false
  }
}
</script>

<template>
  <div class="login-shell">
    <div class="ambient">
      <span></span>
      <span></span>
      <span></span>
    </div>

    <section class="login-left">
      <div class="brand">
        <div class="brand-mark">
          <span></span>
        </div>
        <div>
          <p class="brand-kicker">Admin Orang Tua</p>
          <h1>Rutin Ku</h1>
        </div>
      </div>

      <div class="headline">
        <h2>Masuk untuk mengatur rutinitas harian keluarga.</h2>
        <p>
          Buat jadwal, pantau progres anak, dan kelola reward dengan sekali masuk.
          Semua ringkas, hangat, dan mudah.
        </p>
      </div>

      <div class="login-notes">
        <div class="note-card">
          <p class="note-title">Ringkasan Hari Ini</p>
          <p class="note-value">6 tugas • 2 reward aktif</p>
        </div>
        <div class="note-card">
          <p class="note-title">Streak Keluarga</p>
          <p class="note-value">5 hari konsisten</p>
        </div>
      </div>
    </section>

    <section class="login-right">
      <div class="form-card">
        <div class="form-header">
          <p class="form-eyebrow">Selamat datang kembali</p>
          <h3>Login Admin</h3>
          <p class="form-subtitle">Gunakan email orang tua dan PIN admin.</p>
        </div>

        <form class="form-body" @submit.prevent="submitLogin">
          <label class="field">
            <span>Email</span>
            <input
              v-model="email"
              type="email"
              placeholder="parent@rutinku.id"
              autocomplete="email"
            />
          </label>
          <label class="field">
            <span>PIN Admin</span>
            <input
              v-model="pin"
              type="password"
              placeholder="••••••"
              inputmode="numeric"
              autocomplete="current-password"
            />
          </label>
          <p v-if="errorMessage" class="form-error">{{ errorMessage }}</p>
          <div class="form-row">
            <label class="checkbox">
              <input type="checkbox" />
              <span>Ingat saya</span>
            </label>
            <a class="link" href="#">Lupa PIN?</a>
          </div>
          <button class="btn-primary" type="submit" :disabled="isLoading">
            {{ isLoading ? "Memproses..." : "Masuk" }}
          </button>
        </form>

        <div class="form-footer">
          <p>Belum punya akun keluarga?</p>
          <RouterLink class="link" :to="{ name: 'admin-register' }">Buat keluarga baru</RouterLink>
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

.login-shell {
  min-height: 100vh;
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
  gap: 0;
  background: radial-gradient(circle at top left, #fff3d9 0%, #f7f0ff 35%, #f0f9ff 100%);
  position: relative;
  overflow: hidden;
  font-family: "Manrope", sans-serif;
  color: #1f1a17;
}

.ambient span {
  position: absolute;
  border-radius: 999px;
  filter: blur(0px);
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

.login-left,
.login-right {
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
  margin-top: 48px;
  max-width: 520px;
}

.headline h2 {
  font-size: clamp(1.8rem, 2.4vw, 2.6rem);
  margin: 0 0 12px;
  line-height: 1.2;
}

.headline p {
  margin: 0;
  color: #4f4742;
  font-size: 1rem;
  line-height: 1.6;
}

.login-notes {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 16px;
  margin-top: 40px;
}

.note-card {
  background: rgba(255, 255, 255, 0.65);
  border-radius: 18px;
  padding: 16px;
  box-shadow: 0 12px 24px rgba(31, 26, 23, 0.08);
}

.note-title {
  margin: 0;
  font-size: 0.8rem;
  text-transform: uppercase;
  letter-spacing: 0.16em;
  color: #7b6f66;
}

.note-value {
  margin: 8px 0 0;
  font-size: 1.1rem;
  font-weight: 700;
}

.login-right {
  background: rgba(255, 255, 255, 0.5);
  backdrop-filter: blur(12px);
}

.form-card {
  background: #fffaf2;
  border-radius: 28px;
  padding: 40px;
  max-width: 420px;
  margin: 0 auto;
  box-shadow: 0 24px 60px rgba(31, 26, 23, 0.18);
  animation: rise 0.8s ease both;
}

.form-header h3 {
  margin: 6px 0 8px;
  font-size: 1.8rem;
}

.form-eyebrow {
  margin: 0;
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 0.22em;
  color: #9b836b;
}

.form-subtitle {
  margin: 0;
  color: #5b5047;
}

.form-body {
  margin-top: 24px;
  display: grid;
  gap: 18px;
}

.form-error {
  margin: 0;
  color: #b1341f;
  font-size: 0.9rem;
}

.field {
  display: grid;
  gap: 8px;
  font-size: 0.9rem;
}

.field input {
  border: 1px solid #e6d6c7;
  border-radius: 12px;
  padding: 12px 14px;
  font-size: 1rem;
  font-family: "Manrope", sans-serif;
  background: #fff;
}

.form-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 0.9rem;
}

.checkbox {
  display: flex;
  align-items: center;
  gap: 8px;
}

.btn-primary {
  border: none;
  background: #1f1a17;
  color: #fff;
  padding: 12px 18px;
  border-radius: 12px;
  font-size: 1rem;
  font-weight: 600;
  cursor: pointer;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.btn-primary:disabled {
  cursor: not-allowed;
  opacity: 0.7;
  box-shadow: none;
  transform: none;
}

.btn-primary:hover {
  transform: translateY(-1px);
  box-shadow: 0 12px 24px rgba(31, 26, 23, 0.2);
}

.link {
  color: #c25b33;
  text-decoration: none;
  font-weight: 600;
}

.form-footer {
  margin-top: 18px;
  display: flex;
  justify-content: space-between;
  font-size: 0.9rem;
  color: #5b5047;
}

@keyframes float {
  0%,
  100% {
    transform: translateY(0px);
  }
  50% {
    transform: translateY(18px);
  }
}

@keyframes rise {
  from {
    opacity: 0;
    transform: translateY(18px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@media (max-width: 720px) {
  .login-left,
  .login-right {
    padding: 48px 24px;
  }

  .form-footer {
    flex-direction: column;
    gap: 6px;
  }
}
</style>
