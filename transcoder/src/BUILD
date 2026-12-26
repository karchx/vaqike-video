load("@rules_cc//cc:defs.bzl", "cc_binary", "cc_library")

# cc_library(
#     name = "libwebrtc_native",
#     srcs = ["third_party/webrtc/lib/libwebrtc.a"],
#     hdrs = glob(["third_party/webrtc/include/**/*.h"]),
#     includes = ["third_party/webrtc/include"],
#     visibility = ["//visibility:public"],
#     linkopts = [
#         "-lpthread",
#         "-ldl",
#         "-lrt",
#         "-lX11",
#         "-lXext",
#         "-lXdamage",
#         "-lXfixes",
#         "-lXcomposite",
#         "-lXrandr",
#         "-lXtst",
#         "-lglib-2.0",
#         "-lgobject-2.0",
#     ],
# )

cc_library(
    name = "telemetry_lib",
    srcs = ["telemetry.cc"],
    hdrs = ["include/telemetry.h"],
)

cc_library(
    name = "demuxer_lib",
    srcs = ["demuxer.cc"],
    hdrs = ["include/demuxer.h"],
)

cc_library(
    name = "muxer_lib",
    srcs = ["muxer.cc"],
    hdrs = ["include/muxer.h"],
)

cc_library(
    name = "decoder_lib",
    srcs = ["decoder.cc"],
    hdrs = ["include/decoder.h"],
)

cc_library(
    name = "encoder_lib",
    srcs = ["encoder.cc"],
    hdrs = ["include/encoder.h"],
)

cc_library(
    name = "scaler_lib",
    srcs = ["scaler.cc"],
    hdrs = ["include/scaler.h"],
)

cc_library(
    name = "rescale_lib",
    srcs = ["rescale.cc"],
    hdrs = ["include/rescale.h"],
)

cc_library(
    name = "queue_lib",
    srcs = ["queue.cc"],
    hdrs = ["include/queue.h"],
)

cc_library(
    name = "fsmetadata_lib",
    hdrs = ["include/fs_metadata.h"],
)

cc_binary(
    name = "vaqike",
    srcs = ["main.cc"],
    deps = [":demuxer_lib", ":muxer_lib", ":decoder_lib", ":encoder_lib", ":scaler_lib", ":queue_lib", ":rescale_lib", ":fsmetadata_lib", ":telemetry_lib"], #":libwebrtc_native"],
    linkopts = [
        "-lwebpdemux",
        "-lwebp",
        "-lavformat",
        "-lavcodec",
        "-lswscale",
        "-lswresample",
        "-lavutil",
        "-lx264",
        "-lpthread",
        "-lm",
    ],
)
