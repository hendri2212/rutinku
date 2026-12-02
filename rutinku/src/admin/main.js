import { createApp } from "vue"
import { createPinia } from "pinia"

import AppAdmin from "./AppAdmin.vue"
import router from "./router"

const app = createApp(AppAdmin)

app.use(createPinia())
app.use(router)

app.mount("#app")
