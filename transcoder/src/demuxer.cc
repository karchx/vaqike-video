#include "include/demuxer.h"
#include <libavutil/rational.h>

Demuxer::Demuxer(const std::string& filepath) {
    fmt_ctx_ = avformat_alloc_context();
    if (!fmt_ctx_) {
        throw std::runtime_error("Failed assign memory AVFormatContext");
    }

    if (avformat_open_input(&fmt_ctx_, filepath.c_str(), nullptr, nullptr) < 0) {
        avformat_free_context(fmt_ctx_);
        throw std::runtime_error("Failed open file: " + filepath);
    }

    if (avformat_find_stream_info(fmt_ctx_, nullptr) < 0) {
        avformat_close_input(&fmt_ctx_);
        throw std::runtime_error("Failed get data stream");
    }

    video_stream_index_ = av_find_best_stream(fmt_ctx_, AVMEDIA_TYPE_VIDEO, -1, -1, nullptr, 0);
    audio_stream_index_ = av_find_best_stream(fmt_ctx_, AVMEDIA_TYPE_AUDIO, -1, -1, nullptr, 0);

    if (video_stream_index_ < 0 && audio_stream_index_ < 0) {
        avformat_close_input(&fmt_ctx_);
        throw std::runtime_error("Not video or audio streams found");
    }
};

Demuxer::~Demuxer() {
    if (fmt_ctx_) {
        avformat_close_input(&fmt_ctx_);
    }
}

bool Demuxer::ReadPacket(AVPacket* packet) {
    if (!packet) return false;

    return av_read_frame(fmt_ctx_, packet) >= 0;
}

int Demuxer::GetVideoStreamIndex() const {
    return video_stream_index_;
}

int Demuxer::GetAudioStreamIndex() const {
    return audio_stream_index_;
}

int64_t Demuxer::GetDuration() const {
    return fmt_ctx_->duration;
}

AVRational Demuxer::GetTimeBase() const {
    return fmt_ctx_->streams[video_stream_index_]->time_base;
}

AVRational Demuxer::GetAudioTimeBase() const {
    return fmt_ctx_->streams[audio_stream_index_]->time_base;
}

AVRational Demuxer::GetFrameRate() const {
    return fmt_ctx_->streams[video_stream_index_]->avg_frame_rate;
}

AVCodecParameters* Demuxer::GetVideoCodecParameters() const {
    if (video_stream_index_ >= 0 && fmt_ctx_) {
        return fmt_ctx_->streams[video_stream_index_]->codecpar;
    }

    return nullptr;
}

AVCodecParameters* Demuxer::GetAudioCodecParameters() const {
    if (audio_stream_index_ >= 0 && fmt_ctx_) {
        return fmt_ctx_->streams[audio_stream_index_]->codecpar;
    }

    return nullptr;
}


