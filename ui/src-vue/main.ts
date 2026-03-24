import { createApp } from 'vue'
import { createPinia } from 'pinia'

import App from './app'
import '../src/index.css'

const app = createApp(App)
app.use(createPinia())
app.mount('#root')
