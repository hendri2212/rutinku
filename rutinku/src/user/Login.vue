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
    errorMessage.value = "Email keluarga dan PIN anak wajib diisi."
    return
  }

  isLoading.value = true
  try {
    const response = await fetch(`${apiBase}/api/login/child`, {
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

    setToken("user", data.token)
    const meResponse = await fetch(`${apiBase}/api/me`, {
      headers: { Authorization: `Bearer ${data.token}` },
    })
    if (meResponse.ok) {
      const profile = await meResponse.json()
      setProfile("user", profile)
    }
    await router.push({ name: "user-home" })
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : "Login gagal."
  } finally {
    isLoading.value = false
  }
}
</script>

<template>
  <div class="login-shell">
    <div class="bg-noise"></div>
    <section class="panel">
      <div class="panel-head">
        <p class="eyebrow">Login Anak</p>
        <h1>Halo, siap mulai rutinitas?</h1>
        <p class="subtitle">
          Masukkan email keluarga dan PIN kamu untuk melihat tugas hari ini.
        </p>
      </div>

      <form class="panel-form" @submit.prevent="submitLogin">
        <label class="field">
          <span>Email Keluarga</span>
          <input v-model="email" type="email" placeholder="parent@rutinku.id" autocomplete="email" />
        </label>
        <label class="field">
          <span>PIN Anak</span>
          <input v-model="pin" type="password" placeholder="••••••" inputmode="numeric" />
        </label>
        <p v-if="errorMessage" class="form-error">{{ errorMessage }}</p>
        <button class="btn-primary" type="submit" :disabled="isLoading">
          {{ isLoading ? "Memeriksa..." : "Masuk" }}
        </button>
      </form>

      <div class="panel-footer">
        <span>Butuh bantuan?</span>
        <a class="link" href="#">Hubungi orang tua</a>
      </div>
    </section>

    <section class="side">
      <div class="side-card">
        <p class="side-title">Rutinitas Seru</p>
        <p class="side-desc">
          Lihat tugas, kumpulkan poin, dan tukarkan reward favorit kamu.
        </p>
        <div class="side-badges">
          <span>5 tugas hari ini</span>
          <span>+120 poin</span>
          <span>2 reward aktif</span>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
@import url("https://fonts.googleapis.com/css2?family=Fredoka:wght@400;500;600&family=Rubik:wght@400;500;700&display=swap");

.login-shell {
  min-height: 100vh;
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
  background: linear-gradient(145deg, #fff6d8 0%, #e6f8ff 40%, #ffe6f1 100%);
  font-family: "Rubik", sans-serif;
  position: relative;
  overflow: hidden;
}

.bg-noise {
  position: absolute;
  inset: 0;
  background-image: radial-gradient(rgba(255, 255, 255, 0.5) 1px, transparent 1px);
  background-size: 18px 18px;
  opacity: 0.6;
}

.panel,
.side {
  position: relative;
  z-index: 1;
  padding: 56px 48px;
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.panel {
  background: rgba(255, 255, 255, 0.6);
  backdrop-filter: blur(12px);
}

.eyebrow {
  text-transform: uppercase;
  letter-spacing: 0.18em;
  font-size: 0.8rem;
  color: #c1692f;
  margin: 0 0 8px;
}

.panel h1 {
  font-family: "Fredoka", sans-serif;
  font-size: clamp(1.8rem, 2.6vw, 2.6rem);
  margin: 0 0 12px;
}

.subtitle {
  margin: 0;
  color: #6d5a4c;
  line-height: 1.5;
}

.panel-form {
  margin-top: 28px;
  display: grid;
  gap: 18px;
}

.field {
  display: grid;
  gap: 8px;
  font-size: 0.9rem;
}

.field input {
  border: 1px solid #efd8c9;
  border-radius: 14px;
  padding: 12px 14px;
  font-size: 1rem;
  font-family: "Rubik", sans-serif;
}

.form-error {
  margin: 0;
  color: #b1341f;
  font-size: 0.9rem;
}

.btn-primary {
  border: none;
  background: #1f1a17;
  color: #fff;
  padding: 12px 18px;
  border-radius: 14px;
  font-size: 1rem;
  font-weight: 600;
  cursor: pointer;
}

.btn-primary:disabled {
  opacity: 0.7;
  cursor: not-allowed;
}

.panel-footer {
  margin-top: 22px;
  display: flex;
  gap: 8px;
  font-size: 0.9rem;
  color: #6d5a4c;
}

.link {
  color: #c1692f;
  text-decoration: none;
  font-weight: 600;
}

.side {
  background: radial-gradient(circle at top, #fff 0%, #ffe7c1 60%, #ffd1e1 100%);
  align-items: center;
}

.side-card {
  background: #fff;
  border-radius: 24px;
  padding: 32px;
  max-width: 320px;
  box-shadow: 0 20px 45px rgba(24, 23, 21, 0.15);
  text-align: left;
}

.side-title {
  font-family: "Fredoka", sans-serif;
  font-size: 1.4rem;
  margin: 0 0 8px;
}

.side-desc {
  margin: 0;
  color: #6d5a4c;
}

.side-badges {
  display: grid;
  gap: 10px;
  margin-top: 18px;
  font-size: 0.9rem;
}

.side-badges span {
  display: inline-flex;
  padding: 8px 12px;
  background: #fff4dd;
  border-radius: 999px;
  width: fit-content;
}

@media (max-width: 720px) {
  .panel,
  .side {
    padding: 48px 24px;
  }
}
</style>
