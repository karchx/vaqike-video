#include "include/telemetry.h"
#include <algorithm>
#include <filesystem>
#include <mutex>

extern "C" {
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
    std::vector<fs::path> files;
    for (const auto& entry : fs::directory_iterator(out_dir_)) {
        if (entry.is_regular_file() && (entry.path().extension() == ".m4s" || entry.path().extension() == ".mp4")) {
            files.push_back(entry.path());
        }
    }

    std::sort(files.begin(), files.end());

    int64_t idx = 0;
    const std::string emitted_at = UtcNowIso8601();
    for (const auto& path : files) {
        Segments seg{};
        seg.media_uuid = media_uuid_;
        seg.timestamp_utc = emitted_at;
        seg.segment_index = idx++;
        seg.filename = path.filename().string();
        seg.size_bytes = static_cast<int64_t>(fs::file_size(path));

        // Valores no recuperables desde el .m4s sin instrumentar el encode:
        seg.frames_p = -1;
        seg.frames_b = -1;
        seg.avg_qp = -1.0;
        seg.encoding_time_ms = -1;

        // AVFormatContext* ctx = nullptr;
        // if (path.extension() == ".mp4" && avformat_open_input(&ctx, path.string().c_str(), nullptr, nullptr) == 0) {
        //     if (avformat_find_stream_info(ctx, nullptr) >= 0 && ctx->nb_streams > 0) {
        //         AVStream* st = ctx->streams[0];
        //         seg.stream_type = (st->codecpar->codec_type == AVMEDIA_TYPE_VIDEO) ? "video" : "audio";
        //         seg.codec = avcodec_get_name(st->codecpar->codec_id);
        //         if (st->codecpar->codec_type == AVMEDIA_TYPE_VIDEO) {
        //             seg.resolution = std::to_string(st->codecpar->width) + "x" +
        //                              std::to_string(st->codecpar->height);
        //         }
        //         if (ctx->duration > 0) {
        //             seg.duration_sec = static_cast<double>(ctx->duration) / AV_TIME_BASE;
        //         }
        //     }

        //     AVPacket* pkt = av_packet_alloc();
        //     while (av_read_frame(ctx, pkt) >= 0) {
        //         if (pkt->flags & AV_PKT_FLAG_KEY) ++seg.frames_i;
        //         if (pkt->duration <= 0) ++seg.zero_duration_pkts;
        //         av_packet_unref(pkt);
        //     }
        //     av_packet_free(&pkt);
        //     avformat_close_input(&ctx);
        // }

        // if (seg.duration_sec > 0.0) {
        //     seg.bitrate_kbps = (static_cast<double>(seg.size_bytes) * 8.0) /
        //                        (seg.duration_sec * 1000.0);
        // }

        appender.append(seg);
    }
}
