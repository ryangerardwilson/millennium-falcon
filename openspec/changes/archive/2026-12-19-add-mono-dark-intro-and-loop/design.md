## Context

The live still is a 3840x2160 greyscale PNG. The mark sits in a box from about (960, 199) to (2875, 1959). Stroke pixels average about 56, and the brightest pixel is 58. Omarchy matches an intro and a loop by the still's stem: `intros/0-mono-dark` and `loops/0-mono-dark.mp4`. A loop with an audio track, or one that is not MP4 or Matroska, plays as its own background instead of replacing the still.

## Decisions

- Draw both clips from the still itself, so the mark, the grey, and the black field stay the ones already on screen.
- Intro: 6 seconds at 24 fps. The mark reveals from its center, lifts a little, and the last second holds the still so the handoff does not flash.
- Loop: 8 seconds at 24 fps. The strokes breathe between the still and a slightly brighter grey, and the first and last frames are the still.
- Encode H.264, yuv420p, no audio, 3840x2160. The loop is `.mp4`.
- Keep the generator out of the repo. The committed assets are the videos.

## Risks

- yuv420p shifts the dim greys a little. Holding the still at the end of the intro, and starting and ending the loop on the still, keeps that shift off the handoff.
- On battery Omarchy shows the still instead of the loop. That is Omarchy's rule, not a missing file.
