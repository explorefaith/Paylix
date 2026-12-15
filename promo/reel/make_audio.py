#!/usr/bin/env python3
"""Synthesize the SwipPay reel soundtrack (stdlib only): felt-piano-ish arpeggio
melody + soft pad, pencil scratches, paper whooshes, phone blip, stamp thud."""
import wave, struct, math, random, os

SR = 44100
DUR = 21.0
N = int(SR * DUR)
random.seed(7)

# mono float buffers
mel = [0.0] * N
pad = [0.0] * N
sfx = [0.0] * N

def add(buf, start, samples, gain=1.0):
    i0 = int(start * SR)
    for i, s in enumerate(samples):
        j = i0 + i
        if 0 <= j < N:
            buf[j] += s * gain

def env_decay(n, tau):
    return [math.exp(-i / (SR * tau)) for i in range(n)]

def piano(freq, dur=2.2, bright=0.35):
    n = int(SR * dur)
    out = []
    attack = int(SR * 0.004)
    for i in range(n):
        t = i / SR
        e = math.exp(-t * 2.6) * (1.0 if i >= attack else i / max(attack, 1))
        v = (math.sin(2 * math.pi * freq * t)
             + bright * math.sin(2 * math.pi * freq * 2 * t) * math.exp(-t * 5)
             + 0.18 * math.sin(2 * math.pi * freq * 3 * t) * math.exp(-t * 7))
        out.append(v * e)
    return out

def pad_chord(freqs, dur):
    n = int(SR * dur)
    out = [0.0] * n
    for f in freqs:
        ph = random.uniform(0, 6.28)
        for i in range(n):
            t = i / SR
            out[i] += math.sin(2 * math.pi * f * t + ph) / len(freqs)
    a = int(SR * 0.6); r = int(SR * 0.8)
    for i in range(n):
        g = 1.0
        if i < a: g = i / a
        if i > n - r: g = max(0.0, (n - i) / r)
        out[i] *= g
    return out

C4, D4, E4, F4, G4, A4, B4, C5, D5, E5 = 261.63, 293.66, 329.63, 349.23, 392.00, 440.00, 493.88, 523.25, 587.33, 659.25

# melody events: (start, freq, dur, gain) — sparse arpeggio, ~70bpm eighths with rests
events = [
    (0.45, C4, 2.2, .34), (2.10, E4, 2.2, .30), (3.75, G4, 2.2, .30), (5.40, E4, 2.2, .28),
    (7.05, A4, 2.2, .30), (8.70, G4, 2.2, .28), (10.35, E4, 2.2, .26), (12.05, C5, 2.4, .30),
    (13.70, G4, 2.2, .26), (15.20, E5, 2.6, .32), (16.90, D5, 2.2, .26), (18.00, C5, 2.8, .24),
]
for st, f, du, g in events:
    add(mel, st, piano(f, du), g)

bass_notes = [(0.45, 130.81), (3.75, 98.00), (7.05, 110.00), (10.35, 98.00), (13.70, 130.81), (17.20, 130.81)]
for st, f in bass_notes:
    add(pad, st, piano(f, 3.4, bright=0.12), 0.16)

# soft pad chords under melody (warm bed)
add(pad, 0.4, pad_chord([130.81, 164.81, 196.00], 7.0), 0.10)   # C
add(pad, 7.2, pad_chord([110.00, 130.81, 164.81], 6.6), 0.09)   # Am
add(pad, 13.8, pad_chord([98.00, 123.47, 146.83], 7.2), 0.09)   # G

def noise_burst(dur, seed):
    rnd = random.Random(seed)
    return [(rnd.random() * 2 - 1) for _ in range(int(SR * dur))]

def lowpass(samples, alpha):
    out = []; prev = 0.0
    for s in samples:
        prev = prev + alpha * (s - prev)
        out.append(prev)
    return out

def scratch(start, dur, gain, seed):
    raw = noise_burst(dur, seed)
    raw = lowpass(raw, 0.25)
    n = len(raw)
    env = [0.0] * n
    a = int(n * 0.15); r = int(n * 0.25)
    for i in range(n):
        g = 1.0
        if i < a: g = i / a
        if i > n - r: g = (n - i) / r
        env[i] = g * (0.6 + 0.4 * math.sin(i * 0.021 + seed))
    add(sfx, start, [raw[i] * env[i] for i in range(n)], gain)

def whoosh(start, dur, gain, seed):
    raw = lowpass(noise_burst(dur, seed), 0.08)
    n = len(raw)
    env = [math.sin(math.pi * i / max(n - 1, 1)) ** 1.5 if math.sin(math.pi * i / max(n - 1, 1)) > 0 else 0.0 for i in range(n)]
    add(sfx, start, [raw[i] * env[i] for i in range(n)] , gain)

# pencil scratches tracking brown strokes (starts/durations match reel.html ~±0.1s)
scratch(1.45, 0.55, 0.16, 11)   # real underline
scratch(4.05, 0.62, 0.15, 12)   # amount underline
scratch(5.35, 0.62, 0.15, 13)   # trxid underline
scratch(15.05, 0.55, 0.17, 14)  # pill underline
scratch(17.15, 0.42, 0.13, 15)  # otp strike
scratch(18.75, 0.5, 0.13, 16)   # logo P
scratch(19.15, 0.36, 0.13, 17)  # logo check
scratch(19.8, 0.22, 0.10, 18)   # example-data underline
# paper whooshes on transitions/morphs
whoosh(2.0, 0.5, 0.10, 21)
whoosh(8.3, 0.9, 0.12, 22)
whoosh(12.7, 0.6, 0.10, 23)
whoosh(16.1, 0.55, 0.09, 24)
whoosh(18.55, 0.45, 0.11, 25)
# phone blip when SMS read on-device (~beat 3 morph landing ~9.5s)
blip = [math.sin(2 * math.pi * 880 * (i / SR)) * math.exp(-i / (SR * 0.09)) for i in range(int(SR * 0.35))]
add(sfx, 9.45, blip, 0.10)
# tape peel ~2.05s (short high scratch)
scratch(2.02, 0.16, 0.10, 31)

# stamp thud at LAND=14.88: low sine thump + filtered noise tap
thud_n = int(SR * 0.55)
thud = []
for i in range(thud_n):
    t = i / SR
    v = math.sin(2 * math.pi * 62 * t) * math.exp(-t * 11) * 0.9
    v += math.sin(2 * math.pi * 124 * t) * math.exp(-t * 16) * 0.35
    thud.append(v)
add(sfx, 14.88, thud, 0.55)
tap = lowpass(noise_burst(0.12, 41), 0.35)
tap = [v * math.exp(-i / (SR * 0.03)) for i, v in enumerate(tap)]
add(sfx, 14.88, tap, 0.30)

# gentle duck: reduce music slightly around stamp
DUCK0, DUCK1 = int(14.6 * SR), int(15.5 * SR)
for i in range(max(0, DUCK0), min(N, DUCK1)):
    u = (i - DUCK0) / max(DUCK1 - DUCK0, 1)
    g = 1.0 - 0.35 * math.sin(math.pi * u)
    mel[i] *= g; pad[i] *= g

# mix + soft limit + fades (head 0.25s, tail 0.6s)
mix = [0.0] * N
for i in range(N):
    v = mel[i] * 0.85 + pad[i] + sfx[i]
    # tanh soft clip
    v = math.tanh(v * 1.15)
    mix[i] = v
fh = int(SR * 0.25); ft = int(SR * 0.7)
for i in range(fh):
    mix[i] *= i / fh
for i in range(ft):
    mix[N - 1 - i] *= i / ft

os.makedirs(os.path.dirname(os.path.abspath(__file__)), exist_ok=True)
out_path = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'audio', 'soundtrack.wav')
wf = wave.open(out_path, 'wb')
wf.setnchannels(1); wf.setsampwidth(2); wf.setframerate(SR)
frames = b''.join(struct.pack('<h', int(max(-1.0, min(1.0, v)) * 32767 * 0.62)) for v in mix)
wf.writeframes(frames); wf.close()
print('wrote', out_path, len(frames) // 2, 'samples @', SR, '=', DUR, 's')
