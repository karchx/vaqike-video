#ifndef DEMUXER_H
#define DEMUXER_H

#include <string>
#include <stdexcept>

extern "C" {
    #include <libavcodec/avcodec.h>
    #include <libavformat/avformat.h>
    #include <libavutil/imgutils.h>
    #include <libswscale/swscale.h>
    #include <libavutil/opt.h>
}

class Demuxer {
public:
    explicit Demuxer(const std::string& filepath);
    ~Demuxer();

    // Delete constructors copy and assign
    Demuxer(const Demuxer&) = delete;
    Demuxer& operator=(const Demuxer&) = delete;

    bool ReadPacket(AVPacket* packet);

    int GetVideoStreamIndex() const;
    int GetAudioStreamIndex() const;
    int64_t GetDuration() const;
    AVRational GetTimeBase() const;
    AVRational GetAudioTimeBase() const;
    AVRational GetFrameRate() const;
    AVCodecParameters* GetVideoCodecParameters() const;
    AVCodecParameters* GetAudioCodecParameters() const;

private:
    AVFormatContext* fmt_ctx_ = nullptr;
    int video_stream_index_ = -1;
    int audio_stream_index_ = -1;
};

#endif

