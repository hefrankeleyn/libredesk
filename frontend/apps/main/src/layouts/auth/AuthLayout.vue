<template>
  <div class="h-screen overflow-y-auto overscroll-contain bg-secondary">
    <div class="flex min-h-full flex-col">
      <main class="flex flex-1 items-start justify-center px-4 pb-10 pt-[15vh] sm:px-6">
        <div class="auth-content w-full max-w-sm">
          <slot />
        </div>
      </main>
      <footer class="flex justify-center px-4 pb-6">
        <img v-if="logo" :src="logo" :alt="siteName" class="h-6 w-auto max-w-full object-contain" />
        <PoweredBy v-else />
      </footer>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import PoweredBy from '@shared-ui/components/PoweredBy.vue'
import { useAppSettingsStore } from '@main/stores/appSettings'

const settings = useAppSettingsStore()
const logo = computed(() => settings.public_config?.['app.logo_url'])
const siteName = computed(() => settings.public_config?.['app.site_name'] || '')
</script>

<style scoped>
.auth-content > :deep(*) {
  border-radius: calc(var(--radius) + 0.25rem);
}
</style>
