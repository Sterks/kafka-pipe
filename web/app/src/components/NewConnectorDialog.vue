<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '@/lib/api'
import type { Template } from '@/lib/types'
import Button from '@/components/ui/Button.vue'

const emit = defineEmits<{ close: []; created: [name: string] }>()

const templates = ref<Template[]>([])
const selectedClass = ref('')
const yaml = ref('')
const busy = ref(false)
const error = ref<string | null>(null)

onMounted(async () => {
  try {
    templates.value = await api.templates()
    if (templates.value.length) applyTemplate(templates.value[0].class)
  } catch (e) {
    error.value = api.errorMessage(e)
  }
})

function applyTemplate(cls: string) {
  selectedClass.value = cls
  const t = templates.value.find((x) => x.class === cls)
  if (t) yaml.value = t.yaml
}

async function create() {
  busy.value = true
  error.value = null
  try {
    const r = await api.create(yaml.value)
    emit('created', r.name)
  } catch (e) {
    error.value = api.errorMessage(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <Teleport to="body">
    <div class="fixed inset-0 z-[400] flex items-center justify-center bg-black/50 p-4" @click.self="emit('close')">
      <div class="flex max-h-[88vh] w-full max-w-2xl flex-col rounded-lg border border-border bg-card shadow-2xl">
        <div class="flex items-center gap-2 border-b border-border px-5 py-3.5">
          <h2 class="text-base font-semibold">New connector</h2>
          <div class="flex-1" />
          <button class="text-muted-foreground hover:text-foreground" @click="emit('close')">✕</button>
        </div>

        <div class="flex flex-wrap gap-1.5 px-5 pt-4">
          <button
            v-for="t in templates"
            :key="t.class"
            class="rounded-md border px-2.5 py-1 text-xs font-medium transition-colors"
            :class="selectedClass === t.class
              ? 'border-primary bg-primary/15 text-primary'
              : 'border-border text-muted-foreground hover:text-foreground'"
            :title="t.description"
            @click="applyTemplate(t.class)"
          >
            {{ t.label }}
          </button>
        </div>

        <div class="flex-1 overflow-auto px-5 py-4">
          <textarea
            v-model="yaml"
            spellcheck="false"
            class="num h-[340px] w-full resize-none rounded-sm border border-border bg-background p-3 text-[13px] leading-relaxed focus:border-ring focus:outline-none focus:ring-2 focus:ring-primary/20"
          />
          <div v-if="error" class="mt-2 rounded-sm bg-status-error/10 px-3 py-2 text-[13px] text-status-error">
            {{ error }}
          </div>
          <p class="mt-2 text-xs text-muted-foreground">
            Секреты можно вынести в env: <span class="num">${PG_PASSWORD}</span> или <span class="num">${VAR:-default}</span>.
          </p>
        </div>

        <div class="flex items-center gap-2 border-t border-border px-5 py-3">
          <div class="flex-1" />
          <Button :disabled="busy" @click="emit('close')">Cancel</Button>
          <Button variant="primary" :disabled="busy || !yaml.trim()" @click="create">Create</Button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
