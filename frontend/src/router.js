import Navigo from 'navigo';
import { renderHome } from './pages/home.js';
import { renderDashboard } from './pages/dashboard.js';
import { renderTradingBot } from './pages/tradingBot.js';
import { renderNotFound } from './pages/notFound.js';
import { renderHeader, updateActiveLink } from './components/header.js';
import { renderFooter } from './components/footer.js';
import { setupHeader } from './components/header.js';
import { setupFooter } from './components/footer.js';

class Router {
    constructor() {
        this.router = new Navigo('/');
        this.contentElement = null;
    }

    init(){
        // Define routes
        this.router
            .on('/', () => this.renderPage(renderHome))
            .on('/dashboard', () => this.renderPage(renderDashboard))
            .on('/tradingbot', () => this.renderPage(renderTradingBot))
            .notFound(() => this.renderPage(renderNotFound));

    // start the router
    this.router.resolve();
}

    async renderPage(pageRenderer) {
        if (!this.contentElement) {
            this.contentElement = document.querySelector('#content');
        }

        // Add page transition
        this.contentElement.style.opacity = '0';

        setTimeout(async () => {
            this.contentElement.innerHTML = await pageRenderer();
            this.contentElement.style.opacity = '1';
            updateActiveLink();

            // scroll to top
            window.scrollTo(0, 0);
        }, 300);    
    }

    async setupApp() {
        const app = document.querySelector('#app');
        app.innerHTML = `
            ${await renderHeader()}
            <main id="content" class="main-content">
            <!-- Content will be loaded here -->
            </main>
            ${await renderFooter()}
        `;

        setupHeader();
        setupFooter();
        
    }
}

    export default Router;