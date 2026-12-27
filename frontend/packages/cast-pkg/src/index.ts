/**
 * The contract between OpenCloud Cast and the apps that play on other devices.
 *
 * An app that plays media only needs this file: it renders the button of
 * {@link castButtonExtensionPoint} and talks to the session it gets back. It
 * never learns which kind of device plays. A provider, like one for Google
 * Cast or for the speakers of the backend, registers itself at
 * {@link castProviderExtensionPoint}.
 *
 * The contract only grows: fields get added, none change their meaning. A
 * change that breaks apps gets a new extension point ID.
 */
import type { CustomComponentExtension, Extension, ExtensionPoint } from '@opencloud-eu/web-pkg'
import type { Component, Ref } from 'vue'

/** what an app wants to play, a device that cannot play it is not offered */
export type CastKind = 'audio' | 'video' | 'image'

/** a device, or a group of devices that play together */
export interface CastTarget {
  /** unique within its provider */
  id: string
  name: string
  kinds: CastKind[]
}

/** what plays, by reference: a provider never gets a URL from an app */
export interface CastMedia {
  /** the ID of a file in OpenCloud */
  fileId: string
  mimeType: string
  title?: string
  artist?: string
  album?: string
  durationMs?: number
}

export interface CastQueueEntry {
  /** unique within the queue, the same file can be in it twice */
  id: string
  media: CastMedia
}

export type CastRepeat = 'off' | 'all' | 'one'

export interface CastPlayerState {
  status: 'idle' | 'loading' | 'playing' | 'paused'
  /** changes whenever the queue does */
  queueVersion: number
  currentEntryId?: string
  /** where the entry was at the time `at`, and how fast it moves since then */
  position: { ms: number; at: number; rate: number }
  repeat: CastRepeat
  shuffle: boolean
  /** 0 to 1, missing when the device does not tell or allow it */
  volume?: number
  error?: string
}

/** remote control for a device that plays a queue on its own */
export interface RemotePlayer {
  state: Readonly<Ref<CastPlayerState>>
  queue: Readonly<Ref<CastQueueEntry[]>>
  setQueue(entries: CastQueueEntry[], startEntryId?: string): Promise<void>
  add(entries: CastQueueEntry[], beforeEntryId?: string): Promise<void>
  move(entryId: string, beforeEntryId?: string): Promise<void>
  remove(entryIds: string[]): Promise<void>
  skipTo(entryId: string): Promise<void>
  play(): Promise<void>
  pause(): Promise<void>
  seekTo(ms: number): Promise<void>
  next(): Promise<void>
  previous(): Promise<void>
  setRepeat(repeat: CastRepeat): Promise<void>
  setShuffle(shuffle: boolean): Promise<void>
  setVolume(volume: number): Promise<void>
}

/** the connection to one target */
export interface CastSession {
  target: CastTarget
  /** shows one picture or video, for targets with a screen */
  show?(media: CastMedia): Promise<void>
  /** plays a queue, for targets that can */
  player?: RemotePlayer
  end(): Promise<void>
}

export interface CastProvider {
  /** shown above its targets when there is more than one provider */
  name: string
  state: Readonly<Ref<'unavailable' | 'available' | 'connecting' | 'connected'>>
  targets: Readonly<Ref<CastTarget[]>>
  session: Readonly<Ref<CastSession | null>>
  connect(target: CastTarget): Promise<CastSession>
  /** settings of the connected target, like the rooms of a multiroom system */
  panel?: Component
}

export interface CastProviderExtension extends Extension {
  type: 'castProvider'
  provider: CastProvider
}

/** what a provider registers at */
export const castProviderExtensionPoint: ExtensionPoint<CastProviderExtension> = {
  id: 'opencloud-cast.provider',
  extensionType: 'castProvider',
  multiple: true
}

/** the props an app passes to the button */
export interface CastButtonProps {
  kind: CastKind
  /** how the app names playing on this device, like "This browser" */
  localLabel?: string
}

/**
 * The button with the menu of devices. An app renders it with
 * `<custom-component-target :extension-point="castButtonExtensionPoint" :component-props="{ kind: 'audio' }" />`.
 * Nothing shows without OpenCloud Cast, or while no device can play the kind.
 */
export const castButtonExtensionPoint: ExtensionPoint<CustomComponentExtension> = {
  id: 'opencloud-cast.button',
  extensionType: 'customComponent',
  multiple: false
}
