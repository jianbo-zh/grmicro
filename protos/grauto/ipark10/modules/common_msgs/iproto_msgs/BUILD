load("@com_github_grpc_grpc//bazel:cc_grpc_library.bzl", "cc_grpc_library")
load("//tools/proto:proto.bzl", "proto_library")
load("//tools:apollo_package.bzl", "apollo_package")

package(default_visibility = ["//visibility:public"])

proto_library(
    name = "module_id_proto",
    srcs = [
        "module_id.proto",
    ],
)

proto_library(
    name = "alarm_info_proto",
    srcs = [
        "alarm_info.proto",
    ],
    deps = [
        ":module_id_proto",
    ],
)

proto_library(
    name = "cmd_type_proto",
    srcs = [
        "cmd_type.proto",
    ],
)

proto_library(
    name = "collect_data_proto",
    srcs = [
        "collect_data.proto"
    ],
    deps = [
        ":header_proto",
    ],
)

proto_library(
    name = "error_code_proto",
    srcs = [
        "error_code.proto"
    ],
)

proto_library(
    name = "header_proto",
    srcs = ["header.proto"],
    deps = [
        ":error_code_proto",
    ],
)

proto_library(
    name = "fsm_state_code_proto",
    srcs = ["fsm_state_code.proto"],
)

proto_library(
    name = "nearby_poi_proto",
    srcs = ["nearby_poi.proto"],
)

proto_library(
    name = "parkdata_proto",
    srcs = ["parkdata.proto"],
    deps = [
        ":cmd_type_proto",
        ":header_proto",
        ":collect_data_proto",
    ],
)

cc_grpc_library(
    name = "parkdata_cc_grpc",
    srcs = [":parkdata_proto"],
    grpc_only = True,
    deps = [        
        ":cmd_type_cc_proto",
        ":header_cc_proto",
        ":collect_data_cc_proto",
        ":parkdata_cc_proto",
    ],
)

proto_library(
    name = "agent_route_proto",
    srcs = ["agent_route.proto"],
    deps = [
        ":header_proto",
    ],
)

cc_grpc_library(
    name = "agent_route_cc_grpc",
    srcs = [":agent_route_proto"],
    grpc_only = True,
    deps = [
        ":header_cc_proto",
        ":agent_route_cc_proto",
    ],
)

proto_library(
    name = "perception_obstacles_proto",
    srcs = ["perception_obstacles.proto"],
    deps = [],
)

proto_library(
    name = "ota_service_proto",
    srcs = [
        "ota_service.proto",
    ],
    deps = [],
)

cc_grpc_library(
    name = "ota_service_cc_grpc",
    srcs = [":ota_service_proto"],
    grpc_only = True,
    deps = [":ota_service_cc_proto"],
)

proto_library(
    name = "vehicle_desc_proto",
    srcs = [
        "vehicle_desc.proto",
    ],
    deps = [],
)


apollo_package()
