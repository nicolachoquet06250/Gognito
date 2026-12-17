import { createApp } from 'vue'
import App from './App.vue'
import { creerRouter } from './router'
import './style.css'

createApp(App).use(creerRouter()).mount('#app')
