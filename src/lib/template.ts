export interface Template {
    html: string
    model: string
    name: string
    settings : string
}

export interface TemplateSettings {
    globalCss?: string
    pageSize : 'A4' | 'A5',
    orientation : 'portrait' | 'landscape'
}

export function loadFromLocalStorage() : Template | undefined {
    const cached = localStorage.getItem('template');
    if (!cached) {
        return undefined;
    }

    const parsed = JSON.parse(cached);
    return {
        html: parsed.html,
        model: parsed.model,
        name: parsed.name,
        settings: parsed.settings ||JSON.stringify({
            pageSize: 'A4',
            orientation: 'portrait',
        }, null, 2),
    }
}

export function prepHtml(html: string, globalCss: string | undefined, variables: Record<string, any>) : string {
    const globalCssValue = globalCss ? globalCss : '';
    html = html.replace("{{globalCss}}", globalCssValue);
    if (variables) {
        for (const [key, value] of Object.entries(variables)) {
            html = html.replace(`{{${key}}}`, value);
        }
    }
    return html;
}