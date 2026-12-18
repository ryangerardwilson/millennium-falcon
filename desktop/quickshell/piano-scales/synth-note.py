#!/usr/bin/env python3
"""Cache Acoustic Grand piano tones for the Piano Scales overlay."""

from __future__ import annotations

import argparse
import array
import ctypes
import math
import random
import wave
from pathlib import Path

SR = 48000
DURATION = 0.92
HOLD = 0.34
FADE = 0.08
TARGET_PEAK = 0.84
SF2_CANDIDATES = (
    "/usr/share/soundfonts/FluidR3_GM.sf2",
    "/usr/share/soundfonts/FluidR3_GS.sf2",
)
LIB_CANDIDATES = (
    "libfluidsynth.so.3",
    "libfluidsynth.so.2",
    "libfluidsynth.so",
)


def midi_to_hz(midi: int) -> float:
    return 440.0 * (2.0 ** ((midi - 69) / 12.0))


def fade_and_normalize(samples: list[float]) -> array.array:
    n = len(samples)
    fade_n = min(n, int(SR * FADE))
    peak = 1e-9
    for i, sample in enumerate(samples):
        if i > n - fade_n:
            sample *= (n - i) / fade_n
            samples[i] = sample
        if abs(sample) > peak:
            peak = abs(sample)
    gain = TARGET_PEAK / peak
    out = array.array("h")
    for sample in samples:
        value = max(-1.0, min(1.0, sample * gain))
        out.append(int(value * 32767))
    return out


def synthesize_additive(midi: int) -> array.array:
    """Hammered-string additive piano, used only when FluidR3 is missing."""
    f0 = midi_to_hz(midi)
    n = int(SR * DURATION)
    nyquist = SR * 0.48
    stiffness = 0.00018 * max(0.35, min(2.4, 220.0 / f0))
    partials = []
    k = 1
    while True:
        freq = k * f0 * math.sqrt(1.0 + stiffness * k * k)
        if freq >= nyquist or k > 28:
            break
        amp = (1.0 / (k ** 1.18)) * (1.12 if k % 2 else 0.78)
        amp *= math.exp(-0.045 * k)
        decay = 1.7 + 0.62 * k + (f0 / 650.0)
        partials.append((freq, amp, decay))
        k += 1
    rng = random.Random(midi * 409)
    samples = [0.0] * n
    for i in range(n):
        t = i / SR
        attack = 1.0 - math.exp(-t / 0.0035)
        hammer = 0.0
        if t < 0.012:
            hammer = rng.uniform(-1.0, 1.0) * (1.0 - t / 0.012) * 0.12 * math.exp(-t * 80.0)
        s = hammer
        for freq, amp, decay in partials:
            s += amp * math.sin(2.0 * math.pi * freq * t) * math.exp(-decay * t)
        s += 0.22 * math.sin(2.0 * math.pi * f0 * 1.0013 * t) * math.exp(-2.4 * t)
        samples[i] = s * attack
    return fade_and_normalize(samples)


class FluidPiano:
    def __init__(self) -> None:
        self.lib = None
        self.settings = None
        self.synth = None
        self._log_cb = None
        for name in LIB_CANDIDATES:
            try:
                self.lib = ctypes.CDLL(name)
                break
            except OSError:
                continue
        if self.lib is None:
            raise FileNotFoundError("libfluidsynth")
        sf2 = next((Path(path) for path in SF2_CANDIDATES if Path(path).is_file()), None)
        if sf2 is None:
            raise FileNotFoundError("FluidR3 soundfont")
        lib = self.lib
        lib.new_fluid_settings.restype = ctypes.c_void_p
        lib.new_fluid_synth.argtypes = [ctypes.c_void_p]
        lib.new_fluid_synth.restype = ctypes.c_void_p
        lib.delete_fluid_settings.argtypes = [ctypes.c_void_p]
        lib.delete_fluid_synth.argtypes = [ctypes.c_void_p]
        lib.fluid_settings_setnum.argtypes = [ctypes.c_void_p, ctypes.c_char_p, ctypes.c_double]
        lib.fluid_settings_setstr.argtypes = [ctypes.c_void_p, ctypes.c_char_p, ctypes.c_char_p]
        lib.fluid_synth_sfload.argtypes = [ctypes.c_void_p, ctypes.c_char_p, ctypes.c_int]
        lib.fluid_synth_sfload.restype = ctypes.c_int
        lib.fluid_synth_program_change.argtypes = [ctypes.c_void_p, ctypes.c_int, ctypes.c_int]
        lib.fluid_synth_noteon.argtypes = [ctypes.c_void_p, ctypes.c_int, ctypes.c_int, ctypes.c_int]
        lib.fluid_synth_noteoff.argtypes = [ctypes.c_void_p, ctypes.c_int, ctypes.c_int]
        lib.fluid_synth_all_sounds_off.argtypes = [ctypes.c_void_p, ctypes.c_int]
        lib.fluid_synth_write_s16.argtypes = [
            ctypes.c_void_p, ctypes.c_int, ctypes.c_void_p, ctypes.c_int, ctypes.c_int,
            ctypes.c_void_p, ctypes.c_int, ctypes.c_int,
        ]
        lib.fluid_synth_set_gain.argtypes = [ctypes.c_void_p, ctypes.c_float]
        if hasattr(lib, "fluid_set_log_function"):
            log_fn = ctypes.CFUNCTYPE(None, ctypes.c_int, ctypes.c_char_p, ctypes.c_void_p)

            def _quiet(_level: int, _message: bytes, _data: int) -> None:
                return None

            self._log_cb = log_fn(_quiet)
            lib.fluid_set_log_function.argtypes = [ctypes.c_int, log_fn, ctypes.c_void_p]
            for level in range(5):
                lib.fluid_set_log_function(level, self._log_cb, None)
        self.settings = lib.new_fluid_settings()
        lib.fluid_settings_setnum(self.settings, b"synth.sample-rate", float(SR))
        lib.fluid_settings_setstr(self.settings, b"audio.driver", b"file")
        self.synth = lib.new_fluid_synth(self.settings)
        sfid = lib.fluid_synth_sfload(self.synth, str(sf2).encode(), 1)
        if sfid < 0:
            raise RuntimeError("sfload failed")
        lib.fluid_synth_set_gain(self.synth, 1.15)
        lib.fluid_synth_program_change(self.synth, 0, 0)

    def close(self) -> None:
        if self.lib and self.synth:
            self.lib.delete_fluid_synth(self.synth)
        if self.lib and self.settings:
            self.lib.delete_fluid_settings(self.settings)
        self.synth = None
        self.settings = None

    def render(self, midi: int) -> array.array:
        lib = self.lib
        synth = self.synth
        lib.fluid_synth_all_sounds_off(synth, 0)
        hold_frames = int(SR * HOLD)
        tail_frames = int(SR * (DURATION - HOLD))
        hold_buf = (ctypes.c_short * (hold_frames * 2))()
        tail_buf = (ctypes.c_short * (tail_frames * 2))()
        lib.fluid_synth_noteon(synth, 0, midi, 104)
        lib.fluid_synth_write_s16(synth, hold_frames, hold_buf, 0, 2, hold_buf, 1, 2)
        lib.fluid_synth_noteoff(synth, 0, midi)
        lib.fluid_synth_write_s16(synth, tail_frames, tail_buf, 0, 2, tail_buf, 1, 2)
        samples = []
        for buf, frames in ((hold_buf, hold_frames), (tail_buf, tail_frames)):
            for i in range(frames):
                samples.append((int(buf[i * 2]) + int(buf[i * 2 + 1])) / 65536.0)
        return fade_and_normalize(samples)


def write_wav(path: Path, samples: array.array) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    tmp = path.with_suffix(".tmp.wav")
    with wave.open(str(tmp), "w") as handle:
        handle.setnchannels(1)
        handle.setsampwidth(2)
        handle.setframerate(SR)
        handle.writeframes(samples.tobytes())
    tmp.replace(path)


def cache_dir(explicit: str | None) -> Path:
    if explicit:
        return Path(explicit)
    return Path.home() / ".cache" / "piano-scales"


def render_note(midi: int, piano: FluidPiano | None) -> array.array:
    if piano is not None:
        return piano.render(midi)
    return synthesize_additive(midi)


def ensure_note(midi: int, cache: Path, piano: FluidPiano | None) -> Path:
    path = cache / f"{midi}.wav"
    if not path.is_file() or path.stat().st_size < 1000:
        write_wav(path, render_note(midi, piano))
    return path


def open_piano() -> FluidPiano | None:
    try:
        return FluidPiano()
    except (OSError, FileNotFoundError, RuntimeError):
        return None


def main() -> int:
    parser = argparse.ArgumentParser(description="Cache Acoustic Grand tones for Piano Scales overlay")
    parser.add_argument("--midi", type=int, help="MIDI note number to synthesize")
    parser.add_argument("--warm", action="store_true", help="pre-build the keyboard range")
    parser.add_argument("--cache", default="", help="tone cache directory")
    args = parser.parse_args()
    cache = cache_dir(args.cache or None)
    piano = open_piano()
    try:
        if args.warm:
            for midi in range(60, 97):
                ensure_note(midi, cache, piano)
            return 0
        if args.midi is None or args.midi < 0 or args.midi > 127:
            return 2
        ensure_note(args.midi, cache, piano)
        return 0
    finally:
        if piano is not None:
            piano.close()


if __name__ == "__main__":
    raise SystemExit(main())
