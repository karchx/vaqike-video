## Vaqike transcoder

```
[Input: Disk / S3 Presigned URL]
        │
        ▼ (AVFormatContext / AVIO)
   [Demuxer] ──(AVPacket)──► [Video Decoder] & [Audio Decoder]
                                    │
                       (AVFrame clonado - refcounted)
                         ┌──────────┼──────────┐
                         ▼          ▼          ▼
                    [Q_1080p]   [Q_720p]   [Q_360p]  (Bounded Queues)
                         │          │          │
                         ▼          ▼          ▼
                    [Scaler]    [Scaler]   [Scaler]
                         │          │          │
                         ▼          ▼          ▼
                    [Encoder]   [Encoder]  [Encoder]
                         │          │          │
                         └──────────┼──────────┘
                                    ▼
                        [HLS / DASH Segmenter Muxer]
                         ├── master.m3u8
                         ├── stream_0/data001.m4s
                         └── stream_1/data001.m4s
```
