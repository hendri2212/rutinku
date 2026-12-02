import { createApp } from "vue"
import { createPinia } from "pinia"

import AppUser from "./AppUser.vue"
import router from "./router"

const app = createApp(AppUser)

app.use(createPinia())
app.use(router)

app.mount("#app")
