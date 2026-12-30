#include "include/telemetry.h"
#include <fstream>
#include <filesystem>
#include <mutex>
#include <optional>

extern "C" {
    #include <libavutil/avutil.h>
    #include <libavformat/avformat.h>
}


namespace fs = std::filesystem;

inline std::string telemetry::to_ndjson_line(const Segments& row) {
    std::string buf;
    buf.reserve(512);
    buf.push_back('{');
    bool first = true;

#define EMIT_FIELD(type, name) \
    if (!first) buf.push_back(','); \
    first = false; \
    buf.push_back('"'); \
    buf += #name; \
    buf += "\":"; \
    telemetry::append_json_value(buf, row.name);

    SEGMENT_FIELDS(EMIT_FIELD)
#undef EMIT_FIELD

    buf += "}\n";
    return buf;
}

static std::string UtcNowIso8601() {
    using clock = std::chrono::system_clock;
    const auto now = clock::now();
    const std::time_t tt = clock::to_time_t(now);

    std::tm tm_utc{};
#if defined(_WIN32)
    gmtime_s(&tm_utc, &tt);
#else
    gmtime_r(&tt, &tm_utc);
#endif

    char buf[32];
    std::strftime(buf, sizeof(buf), "%Y-%m-%dT%H:%M:%SZ", &tm_utc);
    return std::string(buf);
}

struct SegmentInfo {
    int64_t index;
    std::string filename;
    double duration_sec;
};

static std::vector<SegmentInfo> ParseHlsPlaylist(const fs::path& m3u8_path) {
    std::vector<SegmentInfo> segments;
    std::ifstream file(m3u8_path);
    if (!file.is_open()) return segments;

    std::string line;
    double pending_duration = 0.0;
    int64_t current_idx = 0;

    while (std::getline(file, line)) {
        if (!line.empty() && line.back() == '\r') {
            line.pop_back();
        }
        if (line.empty()) continue;

        if (line.rfind("#EXTINF:", 0) == 0) {
            size_t comma_pos = line.find(',');
            std::string dur_str = line.substr(8, (comma_pos != std::string::npos) ? comma_pos - 8 : std::string::npos);
            pending_duration = std::stod(dur_str);
        } else if (line[0] != '#') {
            segments.push_back({current_idx++, line, pending_duration});
            pending_duration = 0.0;
        }
    }
    return segments;
}

telemetry::NdJsonAppender::NdJsonAppender(std::string path) : path_(std::move(path)) {}

bool telemetry::NdJsonAppender::append(const Segments& row) {
    std::string line = telemetry::to_ndjson_line(row);
    std::lock_guard<std::mutex> lock(mtx_);

    FILE* fp = std::fopen(path_.c_str(), "ab");
    if (!fp) return false;

    size_t written = std::fwrite(line.data(), 1, line.size(), fp);
    std::fclose(fp);
    return written == line.size();
}

telemetry::TelemetryRecolector::TelemetryRecolector(std::string& out_dir, std::string& media_uuid) : out_dir_(out_dir), media_uuid_(media_uuid) {}

void telemetry::TelemetryRecolector::Emit(NdJsonAppender& appender) {
    const std::string emitted_at = UtcNowIso8601();

    std::string stream_type = "vide";
    std::string codec = "unknown";
    std::string resolution = "";

    fs::path init_path = fs::path(out_dir_) / "init.mp4";
    AVFormatContext* ctx = nullptr;

    if (fs::exists(init_path) && avformat_open_input(&ctx, init_path.string().c_str(), nullptr, nullptr) == 0) {
        if (avformat_find_stream_info(ctx, nullptr) >= 0 && ctx->nb_streams > 0) {
            AVStream* st = ctx->streams[0];
            stream_type = (st->codecpar->codec_type == AVMEDIA_TYPE_VIDEO) ? "video" : "audio";
            codec = avcodec_get_name(st->codecpar->codec_id);
            if (st->codecpar->codec_type == AVMEDIA_TYPE_VIDEO) {
                resolution = std::to_string(st->codecpar->width) + "x" +
                             std::to_string(st->codecpar->height);
            }
        }
        avformat_close_input(&ctx);
    }

    fs::path playlist_path = fs::path(out_dir_) / "master.m3u8";
    std::vector<SegmentInfo> playlist_segments = ParseHlsPlaylist(playlist_path);

    AVFormatContext* hls_ctx = nullptr;
    std::string m3u8_str = (fs::path(out_dir_) / "master.m3u8").string();

    std::vector<int64_t> frame_i_per_seg(playlist_segments.size(), 0);
    std::vector<int64_t> zero_dur_per_seg(playlist_segments.size(), 0);

    if (avformat_open_input(&hls_ctx, m3u8_str.c_str(), nullptr, nullptr) == 0) {
        if (avformat_find_stream_info(hls_ctx, nullptr) >= 0) {
            int video_idx = av_find_best_stream(hls_ctx, AVMEDIA_TYPE_VIDEO, -1, -1, nullptr, 0);

            if (video_idx >= 0) {
                AVRational tb = hls_ctx->streams[video_idx]->time_base;

                std::vector<double> seg_end_times(playlist_segments.size(), 0.0);
                double acc = 0.0;
                for (size_t i = 0; i < playlist_segments.size(); ++i) {
                    acc += playlist_segments[i].duration_sec;
                    seg_end_times[i] = acc;
                }

                AVPacket* pkt = av_packet_alloc();
                size_t current_seg = 0;

                while (av_read_frame(hls_ctx, pkt) >= 0) {
                    if (pkt->stream_index == video_idx) {
                        double pkt_time_sec = (pkt->pts != AV_NOPTS_VALUE)
                                              ? pkt->pts * av_q2d(tb)
                                              : 0.0;

                        while (current_seg + 1 < seg_end_times.size() &&
                                pkt_time_sec >= seg_end_times[current_seg] - 0.001) {
                            current_seg++;
                        }

                        if (pkt->flags & AV_PKT_FLAG_KEY) {
                            frame_i_per_seg[current_seg]++;
                        }
                        if (pkt->duration <= 0) {
                            zero_dur_per_seg[current_seg]++;
                        }
                    }
                    av_packet_unref(pkt);
                }
                av_packet_free(&pkt);
            }
        }

        avformat_close_input(&hls_ctx);
    }

    for (const auto& info : playlist_segments) {
        fs::path seg_path = fs::path(out_dir_) / info.filename;
        if (!fs::exists(seg_path)) continue;

        Segments seg{};
        seg.media_uuid = media_uuid_;
        seg.timestamp_utc = emitted_at;
        seg.segment_index = info.index;
        seg.filename = info.filename;
        seg.size_bytes = static_cast<int64_t>(fs::file_size(seg_path));

        if (seg.duration_sec > 0.0) {
            seg.bitrate_kbps = (static_cast<double>(seg.size_bytes) * 8.0) /
                               (seg.duration_sec * 1000.0);
        }
        seg.frames_i = frame_i_per_seg[info.index];
        seg.zero_duration_pkts = zero_dur_per_seg[info.index];


        // Valores no recuperables desde el .m4s sin instrumentar el encode:
        seg.frames_p = std::nullopt;
        seg.frames_b = std::nullopt;
        seg.avg_qp = std::nullopt;
        seg.encoding_time_ms = std::nullopt;

        appender.append(seg);
    }
}
