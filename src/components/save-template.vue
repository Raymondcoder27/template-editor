<template>
    <div style="display: flex; gap: .2rem; align-items: center; margin-top: auto;">
        <button style="font-size: 10px;" :disabled="props.disabled" @click="saveCurrentTemplate">
            <!-- Sync (every {{ duration }} secs) -->
             Sync
        </button>
        <button style="font-size: 10px; white-space: nowrap; display: flex;" :disabled="props.disabled" @click="downloadHtml">
            <icon name="down"></icon> html
        </button>
    </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, defineProps } from 'vue';
import icon from './icon.vue';
import { prepHtml } from '@/lib/template';

const props = defineProps<{
    disabled?: boolean
    name: string
    css : string | undefined
    variables : Record<string, any>
}>();

const interval = ref<NodeJS.Timeout | undefined>(undefined);
const saving = ref<boolean>(false);

const duration = 60;

async function saveCurrentTemplate() {

    if (props.disabled) {
        return;
    }
    const cached = localStorage.getItem('template');


    if (!cached || !props.name) {
        return;
    }


    const cachedTemplate = JSON.parse(cached);

    saving.value = true;
    const req = await fetch('http://localhost:3333/'+props.name, {
        method: 'POST',
        body: JSON.stringify({ html: cachedTemplate.html, model: JSON.parse(cachedTemplate.model), output: 'pdf', css:cachedTemplate.css, name: props.name, settings:JSON.parse(cachedTemplate.settings) }),
    });
    const res = await req.text();
    if (req.status !== 200) {
        alert("failed to save template "+res);
    }
    saving.value = false;

}

async function downloadHtml() {
    const cached = localStorage.getItem('template');
    if (!cached) {
        return;
    }
    const cachedTemplate = JSON.parse(cached);
    const html = prepHtml(cachedTemplate.html, props.css, props.variables);
    const a = document.createElement('a');
    a.href = 'data:text/html;charset=utf-8,' + encodeURIComponent(html);
    a.download = props.name + '.html';
    a.click();
}


onMounted(() => {
    // interval.value = setInterval(saveCurrentTemplate, duration * 1000);
})

onUnmounted(() => {
    if (interval.value) {
        clearInterval(interval.value);
    }
})
</script>