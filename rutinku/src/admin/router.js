import { createRouter, createWebHashHistory, createWebHistory } from "vue-router"
import Dashboard from "./Dashboard.vue"
import Kalender from "./Kalender.vue"
import TambahAkunAnak from "./TambahAkunAnak.vue"
import Login from "./Login.vue"
import Register from "./Register.vue"
import TambahTugas from "./TambahTugas.vue"
import PengaturanKeluarga from "./PengaturanKeluarga.vue"
import { hasToken } from "../shared/auth"

const router = createRouter({
  history: import.meta.env.DEV ? createWebHashHistory() : createWebHistory(),
  routes: [
    {
      path: "/",
      name: "admin-dashboard",
      component: Dashboard,
    },
    {
      path: "/login",
      name: "admin-login",
      component: Login,
    },
    {
      path: "/register",
      name: "admin-register",
      component: Register,
    },
    {
      path: "/tambah-tugas",
      name: "admin-tambah-tugas",
      component: TambahTugas,
    },
    {
      path: "/tambah-akun-anak",
      name: "admin-tambah-akun-anak",
      component: TambahAkunAnak,
    },
    {
      path: "/kalender",
      name: "admin-kalender",
      component: Kalender,
    },
    {
      path: "/pengaturan-keluarga",
      name: "admin-pengaturan-keluarga",
      component: PengaturanKeluarga,
    },
  ],
})

router.beforeEach((to) => {
  const tokenExists = hasToken("admin")
  if ((to.name === "admin-login" || to.name === "admin-register") && tokenExists) {
    return { name: "admin-dashboard" }
  }
  if (to.name !== "admin-login" && to.name !== "admin-register" && !tokenExists) {
    return { name: "admin-login" }
  }
  return true
})

export default router
