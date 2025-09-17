<template>
    <div style="font-weight: 800; font-size: 12px;">
        <input type="text" :value="props.name"  v-if="editing" @blur="stopEditing" />
        <p v-else @click="startEditing">{{ props.name }}</p>
    </div>
</template>

<script lang="ts" setup>    
import { ref, onMounted, onUnmounted, defineProps, defineEmits } from 'vue';

const props = defineProps<{
    name: string
}>();

const emits = defineEmits<{
    (e: 'start'): void
    (e: 'stop', v: string): void
}>();

const editing = ref<boolean>(false);

function startEditing() {
    editing.value = true;
    emits('start');
}

function stopEditing(e) {
    emits('stop', e.target.value);
    editing.value = false;
}

</script>