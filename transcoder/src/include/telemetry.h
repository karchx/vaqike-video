#ifndef TELEMETRY_H
#define TELEMETRY_H

#include <condition_variable>
#include <cstdint>
#include <cstdio>
#include <mutex>
#include <optional>
#include <queue>
#include <string>
#include <type_traits>
#include <utility>
#include <chrono>
#include <ctime>

#define SEGMENT_FIELDS(X) \
    X(std::string, media_uuid) \
    X(std::string, timestamp_utc) \
    X(int64_t, segment_index) \
    X(std::string, filename) \
    X(std::string, stream_type) \
    X(std::string, codec) \
    X(std::string, resolution) \
    X(double, duration_sec) \
    X(int64_t, size_bytes) \
    X(double, bitrate_kbps) \
    X(int64_t, frames_i) \
    X(std::optional<int64_t>, frames_p) \
    X(std::optional<int64_t>, frames_b) \
    X(std::optional<double>, avg_qp) \
    X(std::optional<int64_t>, encoding_time_ms) \
    X(int64_t, zero_duration_pkts)

struct Segments {
#define DECL_FIELD(type, name) type name{};
    SEGMENT_FIELDS(DECL_FIELD)
#undef DECL_FIELD
};

namespace telemetry {
    inline void append_escaped(std::string& dst, const std::string& s) {
        dst.push_back('"');
        for (unsigned char c : s) {
            switch (c) {
                case '"':  dst += "\\\""; break;
                case '\\': dst += "\\\\"; break;
                case '\b': dst += "\\b";  break;
                case '\f': dst += "\\f";  break;
                case '\n': dst += "\\n";  break;
                case '\r': dst += "\\r";  break;
                case '\t': dst += "\\t";  break;
                default:
                    if (c < 0x20) {
                        char buf[7];
                        std::snprintf(buf, sizeof(buf), "\\u%04x", c);
                        dst += buf;
                    } else {
                        dst.push_back(static_cast<char>(c));
                    }
            }
        }
        dst.push_back('"');
    }

    template <typename T>
    inline constexpr bool is_std_optional_v = false;

    template <typename U>
    inline constexpr bool is_std_optional_v<std::optional<U>> = true;

    template<typename T>
    inline void append_json_value(std::string& dst, const T& v) {
        using Decayed = std::decay_t<T>;

        if constexpr (is_std_optional_v<Decayed>) {
            if (!v.has_value()) {
                dst += "null";
            } else {
                append_json_value(dst, *v);
            }
        } else if constexpr (std::is_same_v<Decayed, std::string> ||
                      std::is_same_v<Decayed, std::string_view>) {
            append_escaped(dst, v);
        } else if constexpr (std::is_same_v<Decayed, bool>) {
            dst += (v ? "true" : "false");
        } else if constexpr (std::is_integral_v<Decayed>) {
            dst += std::to_string(v);
        } else if constexpr (std::is_floating_point_v<Decayed>) {
            char buf[64];
            std::snprintf(buf, sizeof(buf), "%.6g", static_cast<double>(v));
            dst += buf;
        } else if constexpr (std::is_same_v<Decayed, std::nullopt_t>) {
            dst += "null";
        }
    };

    inline std::string to_ndjson_line(const Segments& row);

    class NdJsonAppender {
        public:
            explicit NdJsonAppender(std::string path);

            bool append(const Segments& row);

        private:
            std::string path_;
            std::mutex mtx_;
    }; // class NdJsonAppender

    class TelemetryRecolector {
        public:
            explicit TelemetryRecolector(std::string& out_dir, std::string& media_uuid);
            void Emit(NdJsonAppender& appender);
        private:
            std::string& out_dir_;
            std::string& media_uuid_;
    }; // class TelemetryQueue
} // namespace telemetry


#endif // TELEMETRY_h 
