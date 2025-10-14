import loadTemplate from '../utils/templateLoader.js';

export async function renderHeader() {
    return await loadTemplate('header');
}

export function setupHeader() {
    const headerToggle = document.getElementById('header-toggle');
    const headerMenu = document.getElementById('header-menu');

    if (headerToggle && headerMenu) {
        headerToggle.addEventListener('click', () => {
            headerMenu.classList.toggle('active');
            headerToggle.classList.toggle('active');
        });
    }

// close mobile menu when a link is clicked
const headerLinks = document.querySelectorAll('.header-link');
headerLinks.forEach(link => {
    link.addEventListener('click', () => {
        const headerMenu = document.getElementById('active');
        const headerToggle = document.getElementById('active');
    });
});

// update active links
updateActiveLink();
}

export function updateActiveLink() {
    const currentPath = window.location.pathname;
    const headerLinks = document.querySelectorAll('.header-link');

    headerLinks.forEach(link => {
        link.classList.remove('active');
        if (link.getAttribute('href') === currentPath || 
    (currentPath === '/' && link.getAttribute('href') === '/home')) {
            link.classList.add('active');
        }               
    });
}