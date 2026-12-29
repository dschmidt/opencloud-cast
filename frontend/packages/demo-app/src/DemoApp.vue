<template>
  <main class="cast-demo ext:p-6 ext:mx-auto" data-testid="cast-demo">
    <div class="ext:flex ext:items-center ext:justify-between ext:mb-1">
      <h1 class="ext:text-xl ext:font-semibold">Micro Radio Demo</h1>
      <component
        :is="button.content"
        v-for="button in buttons"
        :key="button.id"
        kind="audio"
        local-label="This browser"
      />
    </div>
    <p class="ext:text-role-on-surface-variant ext:mb-6">
      An app that plays a stream. It knows the contract of OpenCloud Cast and nothing about devices.
    </p>

    <section
      class="ext:p-3 ext:rounded-lg ext:border ext:border-role-outline-variant"
      aria-label="Player"
    >
      <form class="ext:flex ext:items-end ext:gap-3" @submit.prevent="press">
        <oc-button
          appearance="filled"
          submit="submit"
          class="cast-demo-toggle"
          :aria-label="isPlaying ? 'Pause' : 'Play'"
          :disabled="!isAddress"
          data-testid="cast-demo-toggle"
        >
          <oc-icon :name="isPlaying ? 'pause' : 'play'" fill-type="fill" />
        </oc-button>
        <oc-text-input
          v-model="address"
          class="ext:grow"
          label="Address of a stream"
          placeholder="https://radio.example/stream.mp3"
          data-testid="cast-demo-address"
        />
      </form>
      <p
        class="ext:text-sm ext:text-role-on-surface-variant ext:mt-3"
        data-testid="cast-demo-status"
      >
        {{ statusText }}
      </p>
    </section>
  </main>
</template>

<script setup lang="ts">
import { castButtonExtensionPoint } from '@opencloud-eu/cast-pkg'
import { useExtensionRegistry } from '@opencloud-eu/web-pkg'
import { computed, ref, unref } from 'vue'
import { useCastPlayer } from './useCastPlayer'

// an app renders the extension point with CustomComponentTarget, which only a newer OpenCloud
// Web hands the props of the button, so this one renders the component itself
const extensionRegistry = useExtensionRegistry()
const buttons = computed(() => extensionRegistry.requestExtensions(castButtonExtensionPoint))

const { device, media, status, play, toggle } = useCastPlayer()

const address = ref('')
const isAddress = computed(() => /^https?:\/\/\S+$/.test(unref(address).trim()))
const press = () => {
  const wanted = unref(address).trim()
  if (!unref(isAddress)) {
    return
  }
  return unref(media)?.url === wanted ? toggle() : play(wanted)
}

const isPlaying = computed(() => unref(status) === 'playing' || unref(status) === 'loading')
const statusText = computed(() => {
  const where = unref(device) ?? 'This browser'
  return {
    idle: `Ready to play on: ${where}`,
    loading: `Loading on: ${where}`,
    playing: `Playing on: ${where}`,
    paused: `Paused on: ${where}`,
    failed: unref(device)
      ? `Could not play on: ${where}`
      : 'OpenCloud Web keeps this browser from addresses of other hosts. A device can play it.'
  }[unref(status)]
})
</script>

<style>
.cast-demo {
  max-width: 640px;
}
.cast-demo-toggle {
  height: 2.5rem;
}
</style>
