---
sidebar_position: 2
slug: /devices
title: Devices
---

# Devices

What you can play on, and what each kind of device does.

## Working

| | Speakers of an [OwnTone](https://owntone.github.io/owntone-server/) | Speakers of an [MPD](https://www.musicpd.org/) | Chromecast |
|---|---|---|---|
| Found by | the server | the server | your browser |
| Reach it from outside your home | ✅ | ✅ | ❌ |
| Music from OpenCloud | ✅ | ✅ | ✅ |
| Play, pause, seek | ✅ | ✅ | ✅ |
| Several rooms in sync | ✅ AirPlay speakers, Chromecasts and the sound card of its host | ✅ the outputs of the MPD | ❌ |
| Volume | per room | one for all rooms | of the device |
| Goes on with the next track by itself | ✅ | ✅ | ❌ the app hands it over |

Internet radio plays on the speakers of an OwnTone. On the other devices nobody
has tried it yet.

A Chromecast needs a browser that can cast, such as Chrome or Edge.

## Not there yet

| | |
|---|---|
| Pictures and videos | A Chromecast takes them, but no app sends them yet. Speakers take audio only. |
| Playing on while no app is open | The app hands the device one track and the next. With the page closed, playback ends with those. |
| Covers on the speakers of the server | [#13](https://github.com/dschmidt/opencloud-cast/issues/13) |
| Rights per device | Whoever may use the devices may use all of them. |
| Several OwnTone or MPD servers | The service knows one of each. |
