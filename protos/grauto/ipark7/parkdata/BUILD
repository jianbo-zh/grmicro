load("//tools:cpplint.bzl", "cpplint")
load("//tools:grpc_library.bzl", "cc_grpc_library")

package(default_visibility = ["//visibility:public"])

cc_proto_library(
    name = "alarm_info_proto",
    deps = [
        ":alarm_info_proto_lib",
    ],
)

proto_library(
    name = "alarm_info_proto_lib",
    srcs = ["alarm_info.proto",],
)

cc_proto_library(
    name = "cmd_type_proto",
    deps = [
        ":cmd_type_proto_lib",
    ],
)

proto_library(
    name = "cmd_type_proto_lib",
    srcs = ["cmd_type.proto",],
)

cc_proto_library(
    name = "collect_data_proto",
    deps = [
        ":collect_data_proto_lib",
    ],
)

proto_library(
    name = "collect_data_proto_lib",
    srcs = ["collect_data.proto"],
)

cc_proto_library(
    name = "error_code_proto",
    deps = [
        ":error_code_proto_lib",
    ],
)

proto_library(
    name = "error_code_proto_lib",
    srcs = ["error_code.proto"],
)

cc_proto_library(
    name = "header_proto",
    deps = [
        ":header_proto_lib",
    ],
)

proto_library(
    name = "header_proto_lib",
    srcs = ["header.proto"],
    deps = [
        ":error_code_proto_lib",
    ],
)

cc_grpc_library(
    name = "parkdata_grpc",
    srcs = ["parkdata.proto"],
    deps_cc = [
        ":header_proto",
        ":cmd_type_proto",
        ":collect_data_proto",
    ],
    deps = [
        ":header_proto_lib",
        ":cmd_type_proto_lib",
        ":collect_data_proto_lib",
    ],
)

cpplint()
