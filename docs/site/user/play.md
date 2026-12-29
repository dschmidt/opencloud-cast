---
sidebar_position: 1
slug: /play
title: Play on another device
---

# Play on another device

An app that can play elsewhere shows the cast button,
[OpenCloud Music](https://github.com/dschmidt/opencloud-music) for example.
Its menu lists the devices you can play on.

![The menu of the cast button: a device of the server with its rooms](../screenshot.png)

## Pick a device

1. Click the cast button.
2. Pick a device. What plays goes on there, at the position it was at.
3. To come back, pick **This browser**. Playback waits there, paused.

The button is filled while something plays elsewhere.

## Which devices you see

| In the menu | What it is |
|---|---|
| **Provided by the server** | The speakers your admin set up. You reach them from everywhere, also from outside your home. |
| **In this network** | The Chromecasts your browser finds. **Chromecast…** opens the list of your browser. |

## Rooms

A device of the server can have several rooms that play in sync. Under the device
you picked, each room has a switch and a volume of its own. Switch rooms on and
off while the music plays.

The speakers belong to everybody who may use them: when someone else plays on a
device, it plays their music. Your player notices and waits.

## Troubleshooting

### There is no cast button

The button stays away while there is no device to play on:

- For the speakers of the server, your admin has to add you to the group that may
  use them.
- For a Chromecast, you need a browser that can cast, such as Chrome or Edge, and
  a Chromecast in the same network.

### No room is switched on, so nothing is to be heard

The device plays, but into no room. Switch one on in the menu.

### "…" could not be reached

The device did not answer. It may be switched off, or the server cannot reach it.
The menu asks again when you open it.

### A Chromecast shows nothing or stops at once

A Chromecast fetches the file from OpenCloud by itself. So it has to reach your
OpenCloud by its address, with a certificate it trusts.
