import { loadTemplate } from "../utils/templateLoader.js";

export async function renderNotFound() {
    return await loadTemplate("not-found");
}

