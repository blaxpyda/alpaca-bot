import { loadTemplate } from '../utils/templateLoader.js';

export async function renderDashboard() {

    // Load html content
    const html = await loadTemplate('dashboard');

    // Return the HTML content to be rendered
    setTimeout(() => {
        setupMenuToggle();
    }, 0);

    return html;


}


function setupMenuToggle() {
    // Account submenu toggle
    const accountBtn = document.getElementById('account-btn');
    const accountSubmenu = document.getElementById('account-submenu');
    const accountArrow = document.getElementById('account-arrow');

    if (!accountBtn) {
        console.error("Account button not found in the DOM.");
        return;
    }

    accountBtn.addEventListener('click', () => {
        const isOpen = !accountSubmenu.classList.contains('hidden');
        accountSubmenu.classList.toggle('hidden', isOpen);
        accountArrow.classList.toggle('rotate-90', isOpen);
    });

    // Community submenu toggle
    const communityBtn = document.getElementById('community-btn');
    const communitySubmenu = document.getElementById('community-submenu');
    const communityArrow = document.getElementById('community-arrow');

    if (!communityBtn) {
        console.error("Community button not found in the DOM.");
        return;
    }

    communityBtn.addEventListener('click', () => {
        const isOpen = !communitySubmenu.classList.contains('hidden');
        communitySubmenu.classList.toggle('hidden', isOpen);
        communityArrow.classList.toggle('rotate-90', isOpen);
    });
}

