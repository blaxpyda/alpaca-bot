import './style.css'
import Router from './router.js'

// Initialize router and setup application
async function initApp() {
  const router = new Router();
  await router.setupApp();
  router.init();
}

initApp();
