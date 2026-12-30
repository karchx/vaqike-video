#include <iostream>
#include <string>
#include <thread>
#include <sys/ioctl.h>
#include <unistd.h>
#include <filesystem>
#include <getopt.h>

extern "C" {
    #include <libavutil/avutil.h>
    #include <libavutil/mathematics.h>
}

#include "include/demuxer.h"
#include "include/decoder.h"
#include "include/fs_metadata.h"
#include "include/queue.h"
#include "include/scaler.h"
#include "include/rescale.h"
#include "include/encoder.h"
#include "include/muxer.h"
#include "include/telemetry.h"

namespace fs = std::filesystem;

void AudioWorker(Queue& input_queue, Encoder* encoder, Muxer* muxer, int stream_index, AVCodecContext* dec_ctx);

void VideoWorker(Queue& input_queue, Encoder* encoder, Muxer* muxer, int stream_index, int in_width,
                int in_height, AVPixelFormat in_fmt, AVRational src_framerate);


struct AppConfig {
    std::string input = "1.mp4";
    std::string output = "out";
    std::string uuid = "";
};

AppConfig ParseArgs(int argc, char **argv) {
    AppConfig cfg;
    const option long_opts[] {
        {"input", required_argument, nullptr, 'i'},
        {"output", required_argument, nullptr, 'o'},
        {"uuid", required_argument, nullptr, 'u'},
        {nullptr, 0, nullptr, 0},
    };

    int opt;
    while ((opt = getopt_long(argc, argv, "i:o:u:", long_opts, nullptr)) != -1) {
        switch (opt) {
            case 'i': cfg.input = optarg; break;
            case 'o': cfg.output = optarg; break;
            case 'u': cfg.uuid = optarg; break;
            default:
                std::cerr << "Use: " << argv[0] << "--input <file|url> --output <out.m3u8>\n";
                std::exit(1);
        }
    }
    return cfg;
}

int main(int argc, char* argv[]) {
    AppConfig cfg = ParseArgs(argc, argv);

    Demuxer demuxer(cfg.input);
    AVCodecParameters* v_par = demuxer.GetVideoCodecParameters();
    int native_width = v_par->width;
    int native_height = v_par->height;
    int64_t native_bitrate = (v_par->bit_rate > 0)
        ? v_par->bit_rate
        : static_cast<int64_t>(native_width) * native_height * 4;
    int64_t duration = demuxer.GetDuration();


    Decoder video_decoder(v_par);
    fs::create_directories(cfg.output);
 
    Muxer muxer(cfg.output + "/master.m3u8");
    bool needs_global_header = muxer.NeedsGlobalHeader();

    AVRational src_time_base = demuxer.GetTimeBase();
    AVRational src_framerate = demuxer.GetFrameRate();

    Encoder video_encoder(native_width, native_height, AV_PIX_FMT_YUV420P, native_bitrate, src_time_base, src_framerate, needs_global_header);

    std::unique_ptr<Decoder> audio_decoder;
    std::unique_ptr<Encoder> audio_encoder;
    AVCodecContext* dec_ctx = nullptr;

    if (demuxer.GetAudioStreamIndex() >= 0) {
        audio_decoder = std::make_unique<Decoder>(demuxer.GetAudioCodecParameters());
        dec_ctx = audio_decoder->GetContext();
        dec_ctx->pkt_timebase = demuxer.GetAudioTimeBase();
        
        AVRational audio_time_base = {1, dec_ctx->sample_rate};
        
        audio_encoder = std::make_unique<Encoder>(
            "aac",
            dec_ctx->sample_rate,
            dec_ctx->ch_layout,
            AV_SAMPLE_FMT_FLTP,
            128000,
            audio_time_base,
            needs_global_header
        );
    }

    int video_stream_idx = muxer.AddStream(video_encoder.GetContext());
    int audio_stream_idx = -1;

    if (audio_encoder) {
        audio_stream_idx = muxer.AddStream(audio_encoder->GetContext());
    }

    muxer.WriteHeader(false);

    Queue q_360p_video;
    Queue q_360p_audio;

    AVCodecContext* video_decoder_ctx = video_decoder.GetContext();

    std::thread t_360p(VideoWorker, std::ref(q_360p_video), &video_encoder, &muxer, video_stream_idx, 
                       video_decoder_ctx->width, video_decoder_ctx->height, video_decoder_ctx->pix_fmt, src_framerate);

    std::unique_ptr<std::thread> t_audio;
    if (audio_encoder) {
        t_audio = std::make_unique<std::thread>(AudioWorker, std::ref(q_360p_audio), 
                                                audio_encoder.get(), &muxer, audio_stream_idx, dec_ctx);
    }

    AVPacket* packet = av_packet_alloc();
    AVFrame* frame =  av_frame_alloc();

    while (demuxer.ReadPacket(packet)) {
        if (packet->stream_index == demuxer.GetVideoStreamIndex()) {
            if (video_decoder.SendPacket(packet)) {
                while (video_decoder.ReceiveFrame(frame)) {
                    // av_frame_clone thread-safe and O(1) in memory
                    q_360p_video.Push(av_frame_clone(frame));

                    av_frame_unref(frame);
                }
            }
        } else if (audio_decoder && packet->stream_index == demuxer.GetAudioStreamIndex()) {
            if (audio_decoder->SendPacket(packet)) {
                while (audio_decoder->ReceiveFrame(frame)) {
                    q_360p_audio.Push(av_frame_clone(frame));
                    av_frame_unref(frame);
                }
            }
        }

        av_packet_unref(packet); // clean next iter
    }

    // flush video
    video_decoder.SendPacket(nullptr);
    while (video_decoder.ReceiveFrame(frame)) {
        q_360p_video.Push(av_frame_clone(frame));
        av_frame_unref(frame);
    }

    // flush audio
    if (audio_decoder) {
        audio_decoder->SendPacket(nullptr);
        while (audio_decoder->ReceiveFrame(frame)) {
            q_360p_audio.Push(av_frame_clone(frame));
            av_frame_unref(frame);
        }
    }

    q_360p_video.SignalEOF();
    q_360p_audio.SignalEOF();
    t_360p.join();
    if (t_audio) t_audio->join();

    muxer.WriteTrailer();
    
    // TELEMETRY
    std::string telemetry_path = cfg.output + "/segments_telemetry.ndjson";
    telemetry::NdJsonAppender telemetry_appender(telemetry_path);
    telemetry::TelemetryRecolector recolector(cfg.output, cfg.uuid);
    recolector.Emit(telemetry_appender);

    std::string manifest_object_key = "processed/" + cfg.uuid + "/master.m3u8";
    Metadata m{
        duration,
            manifest_object_key,
            "alt.jpg"

    };
    std::string out_metadata = cfg.output + "/metadata.json";
    write_ndjson(out_metadata.c_str(), m);

    av_frame_free(&frame);
    av_packet_free(&packet);
    return 0;
}

void VideoWorker(Queue& input_queue, Encoder* encoder, Muxer* muxer, int stream_index, 
                int in_width, int in_height, AVPixelFormat in_fmt, AVRational src_framerate) {
    
    AVCodecContext* encoder_ctx = encoder->GetContext();

    Scaler scaler(in_width, in_height, in_fmt,
                  encoder_ctx->width, encoder_ctx->height, encoder_ctx->pix_fmt);

    AVPacket* pkt = av_packet_alloc();
    bool needs_scaling = (in_width != encoder_ctx->width) ||
                         (in_height != encoder_ctx->height) ||
                         (in_fmt != encoder_ctx->pix_fmt);

    // fallback
    AVRational efective_fps = (src_framerate.num > 0 && src_framerate.den > 0)
        ? src_framerate
        : encoder_ctx->framerate;

    int64_t last_pts = AV_NOPTS_VALUE;

    auto encode_and_mux = [&](AVFrame* frame_to_encode) {
        if (encoder->SendFrame(frame_to_encode)) {
            while (encoder->ReceivePacket(pkt)) {
                encoder_ctx = encoder->GetContext();
                AVRational encoder_time_base = encoder_ctx->time_base;

                if (pkt->duration <= 0 && efective_fps.num > 0) {
                    pkt->duration = av_rescale_q(1, av_inv_q(efective_fps), encoder_time_base);
                }
                
                muxer->WritePacket(pkt, encoder_time_base, stream_index);
                av_packet_unref(pkt);
            }
        }
    };

    while(true) {
        AVFrame* frame = input_queue.Pop();
        if (!frame) break; // EOF signal
        
        AVFrame* scaled_frame = needs_scaling ? scaler.Scale(frame) : frame;
        if (scaled_frame) {
            scaled_frame->pict_type = AV_PICTURE_TYPE_NONE; // autoselect frame for libx264
          
            int64_t current_pts = frame->pts;

            if (current_pts == AV_NOPTS_VALUE) {
                current_pts = (last_pts == AV_NOPTS_VALUE) ? 0 : last_pts + 1;
            } else if (last_pts != AV_NOPTS_VALUE && current_pts <= last_pts) {
                current_pts = last_pts + 1;
            }

            scaled_frame->pts = current_pts;
            last_pts = current_pts;

            encode_and_mux(scaled_frame);

            if (needs_scaling) {
                av_frame_free(&scaled_frame);
            }
        }

        av_frame_free(&frame);
    }

    // Flush encoder
    encoder->SendFrame(nullptr);
    while (encoder->ReceivePacket(pkt)) {
        muxer->WritePacket(pkt, encoder_ctx->time_base, stream_index);
        av_packet_unref(pkt);
    }

    av_packet_free(&pkt);
}

void AudioWorker(Queue& input_queue, Encoder* encoder, Muxer* muxer, int stream_index, AVCodecContext* dec_ctx) {
    AVCodecContext* enc_ctx = encoder->GetContext();

    int64_t next_pts = AV_NOPTS_VALUE;
    AVRational in_tb = (dec_ctx->pkt_timebase.num > 0) ? dec_ctx->pkt_timebase : enc_ctx->time_base;
    const int64_t max_drift = enc_ctx->sample_rate / 50; // 20ms

    ReScale rescale(enc_ctx, dec_ctx);
    AVPacket* pkt = av_packet_alloc();

    while (true) {
        AVFrame* frame = input_queue.Pop();
        if (!frame) break;

        int64_t incoming_pts = (frame->pts != AV_NOPTS_VALUE)
            ? av_rescale_q(frame->pts, in_tb, enc_ctx->time_base)
            : AV_NOPTS_VALUE;

        // re-anchor
        if (incoming_pts != AV_NOPTS_VALUE) {
            if (next_pts == AV_NOPTS_VALUE) {
                next_pts = incoming_pts;
            } else {
                int64_t fifo_end_pts = next_pts + rescale.GetFifoSize();
                if (std::abs(incoming_pts - fifo_end_pts) > max_drift) {
                    next_pts = incoming_pts - rescale.GetFifoSize();
                }
            }
        }

        // Rescale input frame
        rescale.Push(frame);
        av_frame_free(&frame);

        while (rescale.GetFifoSize() >= enc_ctx->frame_size) {
            AVFrame* out_frame = rescale.Pop(enc_ctx->frame_size);

            out_frame->pts = (next_pts != AV_NOPTS_VALUE) ? next_pts : 0;
            next_pts = out_frame->pts + out_frame->nb_samples;

            if (encoder->SendFrame(out_frame)) {
                while (encoder->ReceivePacket(pkt)) {
                    muxer->WritePacket(pkt, enc_ctx->time_base, stream_index);
                    av_packet_unref(pkt);
                }
            }
            av_frame_free(&out_frame);
        }
    }

    int remaining_samples = rescale.GetFifoSize();

    if (remaining_samples > 0) {
        AVFrame* out_frame = rescale.Pop(remaining_samples);

        out_frame->pts = (next_pts != AV_NOPTS_VALUE) ? next_pts : 0;

        if (encoder->SendFrame(out_frame)) {
            while (encoder->ReceivePacket(pkt)) {
                muxer->WritePacket(pkt, enc_ctx->time_base, stream_index);
                av_packet_unref(pkt);
            }
        }
        av_frame_free(&out_frame);
    }

    encoder->SendFrame(nullptr);
    while (encoder->ReceivePacket(pkt)) {
        muxer->WritePacket(pkt, enc_ctx->time_base, stream_index);
        av_packet_unref(pkt);
    }

    av_packet_free(&pkt);
}
