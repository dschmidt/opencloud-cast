<template>
  <span v-if="entries.length" class="cast-button ext:inline-flex">
    <slot name="button" :id="buttonId" :label="label" :session="session">
      <oc-button
        :id="buttonId"
        v-oc-tooltip="label"
        :aria-label="label"
        :aria-pressed="!!session"
        appearance="raw"
        class="ext:p-2"
        :class="{ 'ext:text-role-primary': !!session }"
        data-testid="cast-button"
      >
        <oc-icon name="cast" :fill-type="session ? 'fill' : 'line'" size="small" />
      </oc-button>
    </slot>
    <oc-drop
      ref="drop"
      :drop-id="`${buttonId}-drop`"
      :toggle="`#${buttonId}`"
      :title="label"
      mode="click"
      padding-size="small"
      class="cast-menu"
      @show-drop="refresh"
    >
      <div ref="list" class="cast-menu-list" data-testid="cast-targets">
        <h2 class="cast-menu-title" v-text="title" />
        <button
          type="button"
          class="cast-menu-target"
          :class="{ 'cast-menu-current': !session }"
          :aria-pressed="!session"
          @click="pickHere()"
        >
          <span class="cast-menu-radio" />
          <oc-icon name="computer" fill-type="line" size="small" />
          <span class="cast-menu-name" v-text="localLabel || $gettext('This device')" />
        </button>
        <template v-for="group in groups" :key="group.provider.name">
          <h3 class="cast-menu-provider">
            <oc-icon :name="group.provider.icon ?? 'cloud'" fill-type="line" size="xsmall" />
            <span v-text="group.provider.name" />
          </h3>
          <div
            v-for="target in group.targets"
            :key="target.id"
            class="cast-menu-card"
            :class="{ 'cast-menu-current': isCurrent(target) }"
          >
            <button
              type="button"
              class="cast-menu-target"
              :aria-pressed="isCurrent(target)"
              :aria-busy="connectingTo === target"
              @click="playOn(group.provider, target)"
            >
              <span
                class="cast-menu-radio"
                :class="{ 'cast-menu-radio-busy': connectingTo === target }"
              />
              <oc-icon :name="targetIcon" fill-type="line" size="small" />
              <span class="cast-menu-name">
                <span v-text="target.name" />
                <span
                  v-if="target.description"
                  class="cast-menu-description"
                  v-text="target.description"
                />
              </span>
            </button>
            <component
              :is="group.provider.panel"
              v-if="isCurrent(target) && group.provider.panel && session"
              :session="session"
            />
          </div>
        </template>
      </div>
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
import {
  computed,
  onBeforeUnmount,
  onMounted,
  shallowRef,
  unref,
  useId,
  useTemplateRef,
  watch
} from 'vue'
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
const buttonId = `cast-button-${useId().replace(/[^a-z0-9]/gi, '')}`
const isAudio = computed(() => props.kind === 'audio')
const label = computed(() =>
  unref(isAudio) ? $gettext('Play on another device') : $gettext('Show on another device')
)
const title = computed(() => (unref(isAudio) ? $gettext('Play on') : $gettext('Show on')))
const targetIcon = computed(() => (unref(isAudio) ? 'speaker' : 'tv-2'))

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
const groups = computed(() =>
  unref(providers)
    .map((provider) => ({
      provider,
      targets: unref(provider.targets).filter(({ kinds }) => kinds.includes(props.kind))
    }))
    .filter(({ targets }) => targets.length)
)
const session = computed(
  () => unref(providers).find((provider) => unref(provider.session))?.session.value ?? null
)
const isCurrent = (target: CastTarget) => unref(session)?.target.id === target.id
/** the target that was picked and is not connected yet: a device can take seconds */
const connectingTo = shallowRef<CastTarget>()

// the drop is placed once, so it has to be told when its content grows
const drop = useTemplateRef<{ update?: () => Promise<void> }>('drop')
const list = useTemplateRef<HTMLElement>('list')
const observer = new ResizeObserver(() => unref(drop)?.update?.())
watch(list, (element) => {
  observer.disconnect()
  if (element) {
    observer.observe(element)
  }
})
onBeforeUnmount(() => observer.disconnect())

const refresh = () => Promise.all(unref(providers).map((provider) => provider.refresh?.()))
// an app can render the button once its user signed in: a provider may find its devices only then
const refreshWhenBack = () => {
  if (document.visibilityState === 'visible') {
    refresh()
  }
}
onMounted(() => {
  refresh()
  document.addEventListener('visibilitychange', refreshWhenBack)
})
onBeforeUnmount(() => document.removeEventListener('visibilitychange', refreshWhenBack))

let attempt: AbortController | undefined

function giveUpConnecting() {
  attempt?.abort()
  attempt = undefined
  connectingTo.value = undefined
}

async function pickHere() {
  giveUpConnecting()
  await playHere()
}

async function playHere(except?: CastProvider) {
  await Promise.all(
    unref(providers)
      .filter((provider) => provider !== except)
      .map((provider) => unref(provider.session)?.end())
  )
}

async function playOn(provider: CastProvider, target: CastTarget) {
  giveUpConnecting()
  if (isCurrent(target) && !target.picker) {
    return
  }
  const { signal } = (attempt = new AbortController())
  connectingTo.value = target
  try {
    // nothing ends before the target is connected: a picker can be closed, and playback moves
    // straight from one device to the next
    const session = await provider.connect(target, { signal, kind: props.kind })
    if (signal.aborted) {
      // a provider that does not follow the signal
      if (unref(provider.session) === session) {
        await session.end()
      }
      return
    }
    await playHere(provider)
  } catch (error) {
    // the user closed the device picker of the browser, or picked something else meanwhile
    if (['NotAllowedError', 'AbortError'].includes((error as Error).name)) {
      return
    }
    console.error(error)
    showErrorMessage({
      title: $gettext('"%{name}" could not be reached', { name: target.name }),
      errors: [error as Error]
    })
  } finally {
    if (attempt?.signal === signal) {
      attempt = undefined
      connectingTo.value = undefined
    }
  }
}
</script>

<style>
.cast-menu {
  width: 360px;
}
.cast-menu-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.cast-menu-title {
  margin: 4px 12px 8px;
  font-size: 16px;
  font-weight: 600;
}
/* below this width OpenCloud Web shows the menu as a drawer, which has a title of its own */
@media (max-width: 639px) {
  .cast-menu-title {
    display: none;
  }
}
.cast-menu-provider {
  display: flex;
  align-items: center;
  gap: 8px;
  min-height: 36px;
  margin: 0;
  padding: 8px 4px 0 12px;
  font-size: 13px;
  font-weight: 500;
  color: var(--oc-role-on-surface-variant);
}
.cast-menu-card,
.cast-menu-list > .cast-menu-target {
  border-radius: 10px;
}
.cast-menu-current {
  background: var(--oc-role-surface-container);
}
.cast-menu-target {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  min-height: 48px;
  padding: 4px 12px;
  border: 0;
  background: none;
  color: inherit;
  font: inherit;
  text-align: start;
  cursor: pointer;
}
.cast-menu-list > .cast-menu-current.cast-menu-target {
  background: var(--oc-role-surface-container);
}
.cast-menu-radio {
  display: grid;
  flex: none;
  place-items: center;
  width: 20px;
  height: 20px;
  border: 2px solid var(--oc-role-outline);
  border-radius: 50%;
}
.cast-menu-radio::after {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  content: '';
}
.cast-menu-radio-busy {
  border-top-color: transparent;
  animation: cast-menu-spin 0.8s linear infinite;
}
@keyframes cast-menu-spin {
  to {
    transform: rotate(360deg);
  }
}
@media (prefers-reduced-motion: reduce) {
  .cast-menu-radio-busy {
    animation-duration: 3s;
  }
}
[aria-pressed='true'] > .cast-menu-radio {
  border-color: var(--oc-role-tertiary);
}
[aria-pressed='true'] > .cast-menu-radio::after {
  background: var(--oc-role-tertiary);
}
.cast-menu-name {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
  font-weight: 500;
  overflow-wrap: anywhere;
}
.cast-menu-description {
  font-size: 13px;
  font-weight: 400;
  color: var(--oc-role-on-surface-variant);
}
</style>
