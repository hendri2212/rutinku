import { createRouter, createWebHistory } from "vue-router"
import Home from "./Home.vue"
import Login from "./Login.vue"
import TaskDetail from "./TaskDetail.vue"
import { hasToken } from "../shared/auth"

const router = createRouter({
  history: createWebHistory("/"),
  routes: [
    {
      path: "/",
      name: "user-home",
      component: Home,
    },
    {
      path: "/login",
      name: "user-login",
      component: Login,
    },
    {
      path: "/task/:id",
      name: "task-detail",
      component: TaskDetail,
      props: true,
    },
  ],
})

router.beforeEach((to) => {
  const tokenExists = hasToken("user")
  if (to.name === "user-login" && tokenExists) {
    return { name: "user-home" }
  }
  if (to.name !== "user-login" && !tokenExists) {
    return { name: "user-login" }
  }
  return true
})

export default router
