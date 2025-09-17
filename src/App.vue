<script setup lang="ts">
import { onMounted, ref, shallowRef, watch, Transition, onUnmounted, KeepAlive, computed } from 'vue';
import codemirror from './components/editor/codemirror.vue';
import icon from './components/icon.vue';
import { editorStarterTemplates } from './components/editor/templates';
import templateselector from './components/template-selector.vue';
import savetemplate from './components/save-template.vue';
import editInPlace from './components/editor/edit-in-place.vue';
import { debounce } from './components/editor/editor.utils';
import { parser } from './go-template';
import { Tree } from '@lezer/common';
import { loadFromLocalStorage, prepHtml } from './lib/template';

const html = ref<string | undefined>(editorStarterTemplates.basicStarter.html);
const model = ref<string | undefined>(editorStarterTemplates.basicStarter.model);
const name = ref<string | undefined>(`${new Date().getTime()}`);
const settings = ref<string | undefined>(editorStarterTemplates.basicStarter.settings);
const preview = ref<string | undefined>(editorStarterTemplates.basicStarter.html);
const globalCss = ref<string | undefined>('');
const globalCssName = ref<string | undefined>(undefined);
const query = new URLSearchParams(window.location.search);



const editor = ref<string>(query.get('editor') || "html");
const output = ref<string>(query.get('output') || "pdf");


const error = ref<string | undefined>(undefined);
const loading = ref<boolean>(true);

const pdfUrl = ref<string | undefined>(undefined);

const fetching = ref<boolean>(false);
const editingName = ref<boolean>(false);

const variables = computed(() => {
  if (settings.value) {
    try {
      return JSON.parse(settings.value).variables;
    } catch (error) {
      error.value = "settings error:: " + error;
    }
  }
  return {};
})

function saveToCache() {
  localStorage.setItem('template', JSON.stringify({ html: html.value, model: model.value, name: name.value, settings: settings.value }));
  if (settings.value) {
    try {
      const currentSettings = JSON.parse(settings.value);
      if (currentSettings.globalCss !== globalCssName.value) {
        globalCss.value = currentSettings.globalCss;
      }
    } catch (error) {
      error.value = "settings error:: " + error;
    }
  }
}


watch(html, () => {
  saveToCache();
  setTimeout(() => {
    fetchPreview();
  }, 200);
})

watch(model, () => {
  saveToCache();
})

watch(name, () => {
  saveToCache();
})

watch(settings, () => {
  saveToCache();
})

watch(globalCssName, () => {
  if (globalCssName.value) {
    fetch('http://localhost:3333/styles/' + globalCssName.value)
      .then(res => res.text())
      .then(data => {
        globalCss.value = data;
        updatePreview();
      })
      .catch(error => {
        error.value = "error fetching global css:: " + error;
      })
  }
})

async function fetchPreview() {
  updatePreview();
}

const loadingCss = ref<boolean>(false);

async function updatePreview() {
  if (fetching.value) {
    return;
  }
  fetching.value = true;
  error.value = undefined;
  try {

    
    const req = await fetch('http://localhost:3333', {
      method: 'POST',
      body: JSON.stringify({ 
        html: prepHtml(html.value, globalCss.value, variables.value),
        model: JSON.parse(model.value), output: output.value,
        settings: settings.value ? JSON.parse(settings.value) : undefined },

      ),
    });

    if (output.value === "pdf") {
      if (pdfUrl.value) {
        URL.revokeObjectURL(pdfUrl.value);
      }
      const blob = await req.blob();
      pdfUrl.value = URL.createObjectURL(blob);
    } else {
      preview.value = await req.text();
    }

  } catch (e) {
    error.value = e.message;
  }
  fetching.value = false;
}

function reload(t: { name: string, html: string, model: string, settings: string }): void {
  console.log('reload', t);
  html.value = t.html;
  model.value = t.model;
  name.value = t.name;
  console.log('reload', t.settings);
  settings.value = t.settings || editorStarterTemplates.basicStarter.settings;
  location.reload();
}

onMounted(() => {

  const cached = loadFromLocalStorage();
  if (!cached) {
    return;
  }
  html.value = cached.html;
  model.value = cached.model;
  name.value = cached.name;
  settings.value = cached.settings ? cached.settings : editorStarterTemplates.basicStarter.settings;
  loading.value = false;
  
  try {
    const currentSettings = JSON.parse(settings.value);

    globalCssName.value = currentSettings.globalCss;
  } catch (error) {
    error.value = "settings error:: " + error;
    settings.value = editorStarterTemplates.basicStarter.settings;
  }

  if(!globalCssName.value) {
    updatePreview();
  }

});

window.addEventListener('hashchange', () => {
  console.log('hash change', window.location.hash)
})

function handleChangeEditor(e: Event) {
  e.preventDefault();
  const src = e.target as HTMLElement
  let target = (src.hasAttribute('href') ? src : src.parentElement) as HTMLAnchorElement;
  target = (target.getAttribute('href') ? target : target.parentElement) as HTMLAnchorElement;
  if (target.href) {
    editor.value = target.href.split('editor=')[1];
    updateLocation()
  }
}

function updateLocation() {
  const pathname = window.location.pathname.split('?')[0];
  const newurl = window.location.protocol + "//" + window.location.host + pathname + '?editor=' + editor.value + '&output=' + output.value;
  window.history.pushState({ path: newurl }, '', newurl);
}

function changeOutputType() {
  const newValue = output.value === "pdf" ? "html" : "pdf";
  output.value = newValue;
  updateLocation();
  updatePreview();
}
function stopEditingName(e: string): void {
  console.log('stop editing name', e);
  name.value = e;
  editingName.value = false;
}

function syncGlobalCss() {
  if (globalCssName.value) {
    loadingCss.value = true;
    fetch('http://localhost:3333/styles/' + globalCssName.value, {
      method: 'POST',
      body: JSON.stringify({ styles: globalCss.value }),
    })
      .then(res => res.text())
      .catch(error => {
        error.value = "error fetching global css:: " + error;
      })
      .finally(() => {
        loadingCss.value = false;
      })

  }
}

onUnmounted(() => {
  if (pdfUrl.value) {
    URL.revokeObjectURL(pdfUrl.value);
  }
})

</script>

<template>
  <header style="display: flex; justify-content: space-between; align-items: center; gap: 1rem;">
    <div style="display: flex; justify-content: center; align-items: center;">
      <h1
        style="font-weight: black; font-size: 16px; padding: 8px 12px ; display: flex; gap: 8px; align-items: center;">
        <icon name="html" />
        Template editor
      </h1>
      <editInPlace :name="name" @stop="stopEditingName" @start="editingName = true" />
    </div>
    <div style="display: flex; gap: 1rem;  align-items: center;">
      <button style="font-size: 10px; white-space: nowrap; display: flex;" :disabled="editingName || loadingCss"
        @click="syncGlobalCss" v-if="globalCssName">
        <icon name="refresh" v-if="loadingCss" animate></icon>
        save css
      </button>
      <templateselector v-show="!editingName" @load="reload" />
      <savetemplate :disabled="editingName" :name="name"  :css="globalCss" :variables="variables" />
    </div>
  </header>

  <main style="display: flex;  gap: 1rem; justify-content: space-between;">
    <div class="editors">
      <aside style="display: flex; flex-direction: column; gap: 1rem;">
        <a href="?editor=html" class="icon-link" v-on:click="handleChangeEditor" tabindex="-1">
          <icon name="html"></icon>
        </a>
        <a href="?editor=json" class="icon-link" v-on:click="handleChangeEditor" tabindex="-1">
          <icon name="json"></icon>
        </a>
        <a href="?editor=css" class="icon-link" v-on:click="handleChangeEditor" tabindex="-1" v-if="globalCssName">
          <icon name="css"></icon>
        </a>
        <a href="?editor=settings" class="icon-link" v-on:click="handleChangeEditor" tabindex="-1">
          <icon name="settings"></icon>
        </a>
      </aside>
      <div style="width: 50vw; min-height: 80vh;" v-if="!loading">
        <codemirror v-model:doc="html" lang="html" v-if="editor === 'html'" />
        <codemirror v-model:doc="model" lang="json" v-if="editor === 'json'" />
        <div  v-if="editor === 'css'">
          <codemirror v-model:doc="globalCss" lang="css" v-if="globalCss" />
          <div>
            loading global css...
          </div>
        </div>
        <codemirror v-model:doc="settings" lang="json" v-if="editor === 'settings'" />
      </div>
    </div>
    <div style="width: 45vw; height: 100%;  position: relative;">
      <div
        style="width: 45vw; height: 100%; display: flex; flex-direction: row; gap: 4px;  position: fixed; top: 46px;  z-index: 1;">

        <div style="flex-grow: 1;  ">
          <div v-if="error" style="color: red;">{{ error }}</div>
          <div v-if="html" style="padding: 0; ">
            <iframe :src="pdfUrl" style="width: 100%; min-height: 900px;" v-if="output === 'pdf'"></iframe>
            <div v-else v-html="preview" style="max-height: 90vh; overflow-y: auto;"></div>
          </div>
        </div>
        <div
          style="display: flex; flex-direction: column;  width: 40px; gap: 1rem; align-items: center; padding-right: 4px; ">
          <button @click="updatePreview" aria-label="Refresh Preview">
            <icon name="refresh"></icon>
          </button>
          <button role="switch"
            :style="{ cursor: 'pointer', background: output === 'pdf' ? undefined : 'none', border: output === 'pdf' ? undefined : 'none', fontSize: '12px', color: output === 'pdf' ? undefined : 'inherit' }"
            aria-label="PDF" v-on:click="changeOutputType">
            pdf
          </button>
        </div>
      </div>
    </div>
  </main>
</template>

<style scoped>
.editors {
  display: flex;
  max-width: 55vw;
  overflow: hidden;
}

.icon-link {
  text-decoration: none;
  color: inherit;
  cursor: pointer;
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
