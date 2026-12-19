## ADDED Requirements

### Requirement: The Tesseract theme ships the Mono Dark intro and loop

The theme directory `theme/` SHALL contain `backgrounds/0-mono-dark.png`, `backgrounds/intros/0-mono-dark.mp4`, and `backgrounds/loops/0-mono-dark.mp4`. Both videos SHALL be silent H.264 at 3840x2160. The intro SHALL end on the still. The loop SHALL start and end on the still. `install.sh` and `tesseract apply theme` SHALL copy those files with the rest of the theme.

#### Scenario: The shipped theme carries the motion files

- **GIVEN** the tesseract checkout
- **WHEN** `theme/backgrounds` is read
- **THEN** it MUST hold `0-mono-dark.png`, `intros/0-mono-dark.mp4`, and `loops/0-mono-dark.mp4`

#### Scenario: The clips are silent 4K video

- **WHEN** either motion file is read
- **THEN** it MUST be an MP4 with a video stream and no audio stream
- **AND** the video MUST be 3840x2160
