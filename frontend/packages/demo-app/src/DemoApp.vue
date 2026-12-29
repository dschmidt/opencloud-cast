<template>
  <main class="cast-demo ext:p-6 ext:mx-auto" data-testid="cast-demo">
    <h1 class="ext:text-xl ext:font-semibold ext:mb-1">An app that plays a stream</h1>
    <p class="ext:text-role-on-surface-variant ext:mb-6">
      It knows the contract of OpenCloud Cast and nothing about devices.
    </p>

    <section
      class="ext:flex ext:items-center ext:gap-3 ext:p-3 ext:rounded-lg ext:border ext:border-role-outline-variant"
      aria-label="Player"
    >
      <oc-button
        appearance="raw"
        class="ext:p-2"
        :aria-label="isPlaying ? 'Pause' : 'Play'"
        :disabled="!media"
        data-testid="cast-demo-toggle"
        @click="toggle"
      >
        <oc-icon :name="isPlaying ? 'pause' : 'play'" fill-type="fill" />
      </oc-button>
      <div class="ext:grow ext:min-w-0">
        <div class="ext:truncate" data-testid="cast-demo-title">
          {{ media?.title ?? 'Nothing plays' }}
        </div>
        <div class="ext:text-sm ext:text-role-on-surface-variant" data-testid="cast-demo-status">
          {{ statusText }}
        </div>
      </div>
      <component
        :is="button.content"
        v-for="button in buttons"
        :key="button.id"
        kind="audio"
        local-label="This browser"
      />
    </section>

    <form class="ext:flex ext:items-end ext:gap-2 ext:mt-6" @submit.prevent="start">
      <oc-text-input
        v-model="address"
        class="ext:grow"
        label="Address of a stream"
        placeholder="https://radio.example/stream.mp3"
        data-testid="cast-demo-address"
      />
      <oc-button
        appearance="filled"
        submit="submit"
        :disabled="!isAddress"
        data-testid="cast-demo-play"
      >
        <oc-icon name="play" fill-type="fill" size="small" />
        <span>Play</span>
      </oc-button>
    </form>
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
const start = () => unref(isAddress) && play(unref(address).trim())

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
</style>
