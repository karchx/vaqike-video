#ifndef ENCODER_H
#define ENCODER_H

#include <stdexcept>

extern "C" {
    #include <libavcodec/avcodec.h>
    #include <libavutil/opt.h>
    #include <libavformat/avformat.h>
}

class Encoder {
public:
    // Video Constructor
    Encoder(int width, int heigth, AVPixelFormat pix_fmt, int bitrate, AVRational time_base, AVRational framerate, bool global_header = true, int hls_time_sec = 4);

    // Audio Constructor
    Encoder(const std::string& codec_name, int sample_rate, const AVChannelLayout& ch_layout, 
            AVSampleFormat sample_fmt, int bitrate, AVRational time_base, bool global_header = true);
    ~Encoder();

    bool SendFrame(AVFrame* frame);
    bool ReceivePacket(AVPacket* pkt);

    AVCodecContext* GetContext() const { return ctx_; }

private:
    AVCodecContext* ctx_ = nullptr;
};

#endif // ENCODER_H
