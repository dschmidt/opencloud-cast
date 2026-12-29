<template>
  <div class="cast-rooms" data-testid="cast-rooms">
    <div v-for="room in rooms" :key="room.id" class="cast-room">
      <div class="cast-room-main">
        <span class="cast-room-name">
          {{ room.name }}<span class="cast-room-kind" v-text="` · ${typeLabel(room)}`" />
        </span>
        <div class="cast-room-volume" :class="{ 'cast-room-volume-off': !room.selected }">
          <input
            type="range"
            min="0"
            max="100"
            :value="percent(room)"
            :disabled="!room.selected"
            :aria-label="$gettext('Volume of %{room}', { room: room.name })"
            @input="setVolume(room, Number(($event.target as HTMLInputElement).value))"
            @wheel.prevent="turn(room, $event)"
          />
          <span class="cast-room-note" v-text="`${percent(room)} %`" />
        </div>
      </div>
      <button
        type="button"
        role="switch"
        class="cast-room-switch"
        :aria-checked="room.selected"
        :aria-label="room.name"
        @click="change(room, { selected: !room.selected })"
      >
        <span />
      </button>
    </div>
    <p
      v-if="rooms.length && !rooms.some(({ selected }) => selected)"
      class="cast-room-drift"
      data-testid="cast-rooms-silent"
      v-text="$gettext('No room is switched on, so nothing is to be heard')"
    />
    <p
      v-if="drifting.length"
      class="cast-room-drift"
      data-testid="cast-rooms-drift"
      v-text="driftHint"
    />
  </div>
</template>

<script setup lang="ts">
import { useMessages } from '@opencloud-eu/web-pkg'
import { computed, onBeforeUnmount, reactive, unref } from 'vue'
import { useGettext } from 'vue3-gettext'
import type { Room, RoomChange, ServerTargetsSession } from './serverTargets'

const props = defineProps<{ session: ServerTargetsSession }>()

const { $gettext, $ngettext, current } = useGettext()
const { showErrorMessage } = useMessages()

const rooms = computed(() => unref(props.session.rooms))
const playing = computed(() => unref(rooms).filter(({ selected }) => selected))
const drifting = computed(() =>
  unref(playing).length > 1 ? unref(playing).filter(({ inSync }) => !inSync) : []
)
const driftHint = computed(() =>
  $ngettext(
    '%{rooms} does not play exactly in sync',
    '%{rooms} do not play exactly in sync',
    unref(drifting).length,
    { rooms: new Intl.ListFormat(current).format(unref(drifting).map(({ name }) => name)) }
  )
)

/** how long the last volume the user picked stands, in ms, before it goes to the device */
const SEND_AFTER_MS = 150
/** how long it stands after that, until what the device tells is the volume again */
const SETTLE_MS = 800
/** one notch of a mouse wheel, in the pixels a browser reports for it */
const WHEEL_NOTCH = 100
const WHEEL_STEP = 5
/** browsers that report lines instead of pixels report this many for one notch */
const LINES_PER_NOTCH = 3

/**
 * The volumes the user is picking, in percent. A wheel or a dragged slider picks many in a row,
 * and what the device tells in between is about one of the earlier ones.
 */
const picked = reactive(new Map<string, number>())
const turned = new Map<string, number>()
const timers = new Map<string, ReturnType<typeof setTimeout>>()

const percent = (room: Room) => picked.get(room.id) ?? Math.round(room.volume * 100)

function setVolume(room: Room, value: number) {
  const volume = Math.min(Math.max(Math.round(value), 0), 100)
  picked.set(room.id, volume)
  clearTimeout(timers.get(room.id))
  timers.set(
    room.id,
    setTimeout(async () => {
      await change(room, { volume: volume / 100 })
      if (picked.get(room.id) !== volume) {
        return
      }
      timers.set(
        room.id,
        setTimeout(() => picked.delete(room.id), SETTLE_MS)
      )
    }, SEND_AFTER_MS)
  )
}

/** a wheel goes in notches, a touchpad in many small steps that add up to one */
function turn(room: Room, { deltaY, deltaMode }: WheelEvent) {
  const pixels =
    deltaMode === WheelEvent.DOM_DELTA_PIXEL ? deltaY : (deltaY * WHEEL_NOTCH) / LINES_PER_NOTCH
  const sum = (turned.get(room.id) ?? 0) - pixels
  const steps = Math.trunc((sum / WHEEL_NOTCH) * WHEEL_STEP)
  turned.set(room.id, sum - (steps * WHEEL_NOTCH) / WHEEL_STEP)
  if (steps) {
    setVolume(room, percent(room) + steps)
  }
}

onBeforeUnmount(() => timers.forEach((timer) => clearTimeout(timer)))

const typeLabel = ({ type }: Room) =>
  ({ airplay: 'AirPlay', chromecast: 'Chromecast', local: $gettext('Sound card') })[type] ?? type

async function change(room: Room, change: RoomChange) {
  try {
    await props.session.changeRoom(room.id, change)
  } catch (error) {
    console.error(error)
    showErrorMessage({
      title: $gettext('"%{name}" could not be reached', { name: room.name }),
      errors: [error as Error]
    })
  }
}
</script>

<style>
.cast-rooms {
  display: flex;
  flex-direction: column;
  padding: 0 12px 8px 44px;
}
.cast-room {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 50px;
  padding: 6px 0;
  border-top: 1px solid var(--oc-role-outline-variant);
}
.cast-room-main {
  flex: 1;
  min-width: 0;
}
.cast-room-name {
  display: block;
  font-weight: 500;
  overflow-wrap: anywhere;
}
.cast-room-kind {
  white-space: nowrap;
}
.cast-room-kind,
.cast-room-note,
.cast-room-drift {
  font-size: 13px;
  font-weight: 400;
  color: var(--oc-role-on-surface-variant);
}
.cast-room-note {
  flex: none;
  min-width: 4ch;
  text-align: end;
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}
.cast-room-drift {
  margin: 0;
  padding: 8px 0 0;
  border-top: 1px solid var(--oc-role-outline-variant);
}
.cast-room-volume {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 4px;
}
.cast-room-volume-off {
  opacity: 0.4;
}
.cast-room-volume > input {
  flex: 1;
  min-width: 0;
  margin: 0;
  accent-color: var(--oc-role-tertiary);
}
.cast-room-switch {
  display: grid;
  flex: none;
  place-items: center;
  width: 44px;
  height: 44px;
  padding: 0;
  border: 0;
  background: none;
  cursor: pointer;
}
.cast-room-switch > span {
  display: flex;
  align-items: center;
  width: 40px;
  height: 24px;
  padding: 0 3px;
  border: 2px solid var(--oc-role-outline);
  border-radius: 12px;
}
.cast-room-switch > span::after {
  width: 14px;
  height: 14px;
  border-radius: 50%;
  background: var(--oc-role-outline);
  content: '';
}
.cast-room-switch[aria-checked='true'] > span {
  justify-content: flex-end;
  border-color: var(--oc-role-tertiary);
  background: var(--oc-role-tertiary);
}
.cast-room-switch[aria-checked='true'] > span::after {
  background: var(--oc-role-on-tertiary);
}
</style>
