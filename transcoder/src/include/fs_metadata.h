#ifndef FS_METADATA_H
#define FS_METADATA_H

#include <cstdio>
#include <string>
#include <vector>

struct Metadata {
    long long duration_ms;
    std::string manifest_object_key;
    std::string thumbnail_object_key;
};

static void append_escaped(std::string& dst, const std::string& s) {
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

bool write_ndjson(const char* path, const Metadata& row) {
    FILE* fp = std::fopen(path, "wb");
    if (!fp) return false;

    std::string buf;
    buf.reserve(128);

    buf += "{\"duration_ms\":";
    append_escaped(buf, std::to_string(row.duration_ms));
    buf += ",\"manifest_object_key\":";
    append_escaped(buf, row.manifest_object_key);
    buf += ",\"thumbnail_object_key\":";
    append_escaped(buf, row.thumbnail_object_key);
    buf += "}\n";

    size_t written = std::fwrite(buf.data(), 1, buf.size(), fp);
    std::fclose(fp);
    return written == buf.size();
}

#endif // FS_METADATA_H
