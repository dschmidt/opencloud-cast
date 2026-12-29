<template>
  <main class="ext:p-4" data-testid="cast-demo">
    <h1 class="ext:text-lg ext:mb-4">An app that plays music</h1>
    <component
      :is="button.content"
      v-for="button in buttons"
      :key="button.id"
      kind="audio"
      local-label="This browser"
    />
  </main>
</template>

<script setup lang="ts">
import { castButtonExtensionPoint } from '@opencloud-eu/cast-pkg'
import { useExtensionRegistry } from '@opencloud-eu/web-pkg'
import { computed } from 'vue'

// an app renders the extension point with CustomComponentTarget, which only a newer OpenCloud
// Web hands the props of the button, so this one renders the component itself
const extensionRegistry = useExtensionRegistry()
const buttons = computed(() => extensionRegistry.requestExtensions(castButtonExtensionPoint))
</script>
