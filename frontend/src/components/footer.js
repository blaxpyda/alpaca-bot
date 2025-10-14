import { loadTemplate } from '../utils/templateLoader.js';

export async function renderFooter() {
    return await loadTemplate('footer');
}

export function setupFooter() {
    // Any footer-specific JavaScript can go here

    // Handler footer links
    const footerNavlinks = document.querySelectorAll('footer [data-navigo]');
    footerNavlinks.forEach(link => {
        link.addEventListener('click', (event) => {
            event.preventDefault();
            const href = link.getAttribute('href');
            if (href) {
                window.router.router.navigate(href);
            }
        });
    });

}