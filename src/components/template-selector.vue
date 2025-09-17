<template>
    <div style="display: flex; gap: .2rem; align-items: center; margin-top: auto;">
        <select v-model="selected">
            <option v-for="template in templates" :key="template">{{ template }}</option>
        </select>
        <button style="font-size: 10px;" v-if="selected" @click="loadTemplate" :disabled="loading">Load</button>
        <button style="font-size: 10px;" @click="clearTemplate" :disabled="loading">Clear</button>
    </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue';
const templates = ref<string[]>([]);
const selected = ref<string | undefined>(undefined);
const loading = ref<boolean>(false);

const emit = defineEmits<{
    (e: 'load', t: {name: string, html: string, model: string, settings: string}): void
}>();

watch(selected, () => {
    console.log('selected', selected.value)
})

onMounted(() => {
    fetch('http://localhost:3333')
        .then(res => res.json())
        .then(data => {
            templates.value = data;
        })
})

function clearTemplate() {
    localStorage.removeItem('template');
    location.reload();
}

function loadTemplate() {
    loading.value = true;
    fetch('http://localhost:3333/' + selected.value)
        .then(res => res.json())
        .then(data => {
            console.log('data', data);
            if (data.html) {
                const settings = data.settings ? JSON.stringify(data.settings, null, 2) : undefined;
                const payload = { html: data.html, model: JSON.stringify(data.model, null, 2), name: selected.value, css : data.css, settings: settings }
                console.log('payload', payload);
                localStorage.setItem('template',   JSON.stringify(payload));
                emit('load', payload);
            }
        })
        .finally(() => {
            selected.value = undefined;
            loading.value = false;
        })
}

</script>