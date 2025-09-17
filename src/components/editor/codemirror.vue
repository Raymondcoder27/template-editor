<template>
    <div class="editor" ref="editor" style="height: 100%; max-width: 100%; width: 100%; max-height: 90vh; overflow-y: auto;">

    </div>
    <p v-if="focused">{Editing ...}</p>
</template>

<script lang="ts" setup>
import { EditorState } from '@codemirror/state';
import { EditorView, keymap, placeholder } from '@codemirror/view';
import { basicSetup } from 'codemirror';
import { computed, onMounted, onUnmounted, ref, Ref, shallowRef, useTemplateRef, WritableComputedRef } from 'vue';
import {vsCodeDark as darkTheme } from '@fsegurai/codemirror-theme-vscode-dark';
import { html } from '@codemirror/lang-html';
import { json } from '@codemirror/lang-json';
import { css } from '@codemirror/lang-css';
import { abbreviationTracker, expandAbbreviation } from '@emmetio/codemirror6-plugin';
import { vscodeKeymap } from "@replit/codemirror-vscode-keymap";

const props = defineProps<{
     lang : 'html' | 'json' | 'css'
}>();

const model = defineModel<string>("doc")

const editor = useTemplateRef('editor');
const view = shallowRef<EditorView>(new EditorView());

const focused: WritableComputedRef<boolean> = computed({
    get: () => view.value.hasFocus,
    set: f => {
        if (f) {
            view.value.focus();
        }
    },
});


const extensions = [
    basicSetup,
    keymap.of(vscodeKeymap),
    placeholder('start editing template...'),
    darkTheme,
    props.lang === 'html' ? html({}) :  props.lang === 'css' ? css() :json(),
    abbreviationTracker(),
]

onMounted(() => {
    view.value = new EditorView({
        state: EditorState.create({ doc: model.value, extensions: extensions }),
        
        parent: editor.value,
        dispatch: (tr) => {
            view.value.update([tr]);
            if (tr.docChanged) {
                model.value = view.value.state.doc.toString();
                
            }
        },
    });
});

onUnmounted(() => {
    view.value.destroy();
});

</script>