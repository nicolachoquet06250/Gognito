import { createApp } from 'vue'
import App from './App.vue'
import { creerRouter } from './router'
import './style.css'
import { enregistrerOutilsWebMCP } from './webmcp'

createApp(App).use(creerRouter()).mount('#app')

// Outils WebMCP (phase 7) : même catalogue que le serveur MCP.
// Silencieux si le navigateur ne supporte pas WebMCP.
void enregistrerOutilsWebMCP()
