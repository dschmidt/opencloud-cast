<template>
  <span v-if="entries.length" class="cast-button ext:inline-flex">
    <oc-button
      :id="buttonId"
      v-oc-tooltip="label"
      :aria-label="label"
      :appearance="session ? 'filled' : 'raw'"
      class="ext:p-1"
      data-testid="cast-button"
    >
      <slot name="trigger" :session="session">
        <oc-icon name="cast" :fill-type="session ? 'fill' : 'line'" />
      </slot>
    </oc-button>
    <oc-drop
      :toggle="`#${buttonId}`"
      :title="label"
      mode="click"
      padding-size="small"
      close-on-click
    >
      <oc-list data-testid="cast-targets">
        <li>
          <oc-button
            appearance="raw"
            justify-content="left"
            class="ext:w-full ext:p-2"
            :aria-current="!session"
            @click="playHere"
          >
            <oc-icon name="computer" :fill-type="session ? 'line' : 'fill'" />
            <span v-text="localLabel || $gettext('This device')" />
          </oc-button>
        </li>
        <li v-for="{ provider, target } in entries" :key="`${provider.name}/${target.id}`">
          <oc-button
            appearance="raw"
            justify-content="left"
            class="ext:w-full ext:p-2"
            :aria-current="session?.target.id === target.id"
            @click="playOn(provider, target)"
          >
            <oc-icon
              name="speaker"
              :fill-type="session?.target.id === target.id ? 'fill' : 'line'"
            />
            <span v-text="target.name" />
          </oc-button>
        </li>
      </oc-list>
    </oc-drop>
  </span>
</template>

<script setup lang="ts">
import {
  castProviderExtensionPoint,
  type CastKind,
  type CastProvider,
  type CastTarget
} from '@opencloud-eu/cast-pkg'
import { useExtensionRegistry, useMessages } from '@opencloud-eu/web-pkg'
import { computed, unref, useId } from 'vue'
import { useGettext } from 'vue3-gettext'

const props = defineProps<{
  /** what the app wants to play, devices that cannot play it are left out */
  kind: CastKind
  /** how the app names playing on this device */
  localLabel?: string
}>()

const { $gettext } = useGettext()
const { showErrorMessage } = useMessages()
const extensionRegistry = useExtensionRegistry()
const buttonId = `cast-button-${useId()}`
const label = computed(() => $gettext('Play on another device'))

const providers = computed(() =>
  extensionRegistry.requestExtensions(castProviderExtensionPoint).map(({ provider }) => provider)
)
const entries = computed(() =>
  unref(providers).flatMap((provider) =>
    unref(provider.targets)
      .filter(({ kinds }) => kinds.includes(props.kind))
      .map((target) => ({ provider, target }))
  )
)
const session = computed(
  () => unref(providers).find((provider) => unref(provider.session))?.session.value ?? null
)

async function playHere() {
  await Promise.all(unref(providers).map((provider) => unref(provider.session)?.end()))
}

async function playOn(provider: CastProvider, target: CastTarget) {
  try {
    await playHere()
    await provider.connect(target)
  } catch (error) {
    console.error(error)
    showErrorMessage({
      title: $gettext('"%{name}" could not be reached', { name: target.name }),
      errors: [error as Error]
    })
  }
}
</script>
