# Video Conversion

The video shown in the main readme file is in `avif` format, a format that
is supported by GitHub, Codeberg, etc. It is also incredibly compact.

When updating the video file, use following command for conversion to `avif`:

```bash
ffmpeg -i turingo-viewer.webm -vcodec libaom-av1 -vf scale=-1:720 -crf 30 turingo-viewer-30.avif
```
