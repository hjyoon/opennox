# Pixel references for the existing PNG goldens

`png_golden_pixels.json` covers six particle cases and 270 sprite and
blending cases. The original table used 225 distinct PNG MD5 hashes.

Go 1.27 changes DEFLATE output, so comparing compressed PNG bytes no longer
tests the renderer consistently. Before changing those comparisons, a
temporary copy of the historical PNG/DEFLATE encoding code, compiled with
Go 1.27.3, reproduces all 276 existing MD5 expectations exactly. Each verified
PNG is then decoded with the standard library. The table records its width,
height and SHA-256 of every pixel's `RGBA()` channels as big-endian uint16s
in row order. The MD5 of the original encoded PNG is the table key.

For the original table, each input PNG matched its encoded-byte expectation.
The same retained test main records the standard encoder failures and all
historical encoder successes.
The port artifacts retain the original encoded PNGs, temporary encoder
sources, provenance, both producer mains and complete results.

Evidence directory: `go1273-toolchain-transition` under the retained
`opennox-port-20261105` artifacts. See
`Go1273-historical-PNG-existing-hash-reference-qualified-v1.json` and
`PNG-existing-goldens-pixel-reference-frozen-v2.json`.

The 20 updated lighting cases use RGB555 pixels verified by running
GAME.EXE `004C7670` against the same encoded sprite data and background.
This covers the half-alpha material operation at `004C94D0` and the
RGBA4444 alpha operation at `004C97F0`. The reference comparison matched
all 1,236,940 framebuffer pixels. These cases use the MD5 keys of the
matched Go 1.27.4 PNGs.

The 26 updated unmodulated half-alpha cases use RGB555 pixels from the
MMX dispatcher at `004C7670` and its packed-color operation at `004C8570`.
The original executed with the same encoded `video.bag` images, positions,
materials, backgrounds and alpha values. All 30 half-alpha cases matched
across 1,865,896 framebuffer pixels. All nine blend settings also matched
for these same images, totaling 270 draws and 16,793,064 framebuffer
pixels. The 26 changed cases use the PNG MD5 keys and canonical pixel
digests of the matching Go 1.27.5 renders.
