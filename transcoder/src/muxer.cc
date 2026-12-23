#include "include/muxer.h"
#include <libavformat/avformat.h>
#include <libavutil/dict.h>

bool ends_with(std::string const &value, std::string const &ending) 
{
    if (ending.size() > value.size()) return false;
    return std::equal(ending.rbegin(), ending.rend(), value.rbegin());
}

Muxer::Muxer(const std::string& filename) {
    const char* format_name = ends_with(filename, ".m3u8") ? "hls" : nullptr;
    avformat_alloc_output_context2(&fmt_ctx_, nullptr, format_name, filename.c_str());
    if (!fmt_ctx_) throw std::runtime_error("Failed create AVFormatContext");
}

Muxer::~Muxer() {
    if (fmt_ctx_) {
        if(!(fmt_ctx_->oformat->flags & AVFMT_NOFILE)) {
            avio_closep(&fmt_ctx_->pb);
        }

        avformat_free_context(fmt_ctx_);
    }
}

int Muxer::AddStream(AVCodecContext* enc_ctx) {
    AVStream* stream = avformat_new_stream(fmt_ctx_, nullptr);
    if (!stream) throw std::runtime_error("Failed create enconder stream");

    stream->id = fmt_ctx_->nb_streams - 1;
    if (avcodec_parameters_from_context(stream->codecpar, enc_ctx) < 0) {
        throw std::runtime_error("Error copying encoder parameters to the stream");
    }
    // get time base original
    stream->time_base = enc_ctx->time_base;
    return stream->index;
}

void Muxer::WriteHeader(bool is_live) {
    if (!(fmt_ctx_->oformat->flags & AVFMT_NOFILE)) {
        if(avio_open(&fmt_ctx_->pb, fmt_ctx_->url, AVIO_FLAG_WRITE) < 0) {
            throw std::runtime_error("Error opening output file");
        }
    }

    AVDictionary* opts = nullptr;
    if (std::string(fmt_ctx_->oformat->name) == "hls") {
        av_dict_set(&opts, "hls_time", "10", 0);
        av_dict_set(&opts, "hls_segment_type", "fmp4", 0);
        av_dict_set(&opts, "hls_fmp4_init_filename", "init.mp4", 0);

        if (is_live) {
            av_dict_set(&opts, "hls_list_size", "5", 0);
            av_dict_set(&opts, "hls_flags", "delete_segments", 0);
        } else {
            av_dict_set(&opts, "hls_playlist_type", "vod", 0);
        }
    }

    int ret = avformat_write_header(fmt_ctx_, &opts);
    av_dict_free(&opts);
    
    if (ret < 0) {
        throw std::runtime_error("Error writing header");
    }
}

void Muxer::WritePacket(AVPacket* pkt, AVRational encoder_time_base, int stream_index) {
    std::lock_guard<std::mutex> lock(write_mutex_);
    
    AVStream* stream = fmt_ctx_->streams[stream_index];
    av_packet_rescale_ts(pkt, encoder_time_base, stream->time_base);
    pkt->stream_index = stream_index;

    if(av_interleaved_write_frame(fmt_ctx_, pkt) < 0) {
        throw std::runtime_error("Write error frame \n");
    }
}

void Muxer::WriteTrailer() {
    av_write_trailer(fmt_ctx_);
}

