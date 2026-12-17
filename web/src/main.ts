import "@/styles/theme.css"

import { createPinia } from "pinia"
import PrimeVue from "primevue/config"
import { createApp } from "vue"

import App from "./App.vue"
import { router } from "./router"
import { primevueOptions } from "./styles/primevue"

createApp(App).use(createPinia()).use(PrimeVue, primevueOptions).use(router).mount("#app")
