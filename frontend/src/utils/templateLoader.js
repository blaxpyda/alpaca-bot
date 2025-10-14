const templateCache = new Map();

export default async function loadTemplate(templateName) {
    // Check if the template is already cached
    if (templateCache.has(templateName)) {
        return templateCache.get(templateName);
    }

    try {
        const response = await fetch(`src/templates/${templateName}.html`);
        if (!response.ok) {
            throw new Error(`Failed to load template: ${templateName}`);
        }

        const html = await response.text();

        // Cache the loaded template
        templateCache.set(templateName, html);

        return html;
    } catch (error) {
        console.error(error);
        return `<div>Error loading template: ${templateName}</div>`;
    }
}

export { loadTemplate };

// Optional: Function to clear the cache if needed
export function clearTemplateCache() {
    templateCache.clear();
}