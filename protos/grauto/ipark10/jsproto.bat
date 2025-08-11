@echo off
@echo off

set "folder_to_delete=jsv3"

if exist "%folder_to_delete%" (
    echo Delete: %folder_to_delete%
    rd /s /q "%folder_to_delete%"
    echo OK!
) else (
    echo  No found: %folder_to_delete%
)

:: protoc --proto_path=. -I=./third_party  --go_out=. --go-grpc_out=. parkdata/*.proto
:: protoc --proto_path=. -I=./third_party --plugin=protoc-gen-ts=../ui_js/node_modules/.bin/protoc-gen-ts --ts_out=./v3 modules/common_msgs/iproto_msgs/*.proto
::protoc --proto_path=. -I=./third_party  --go_opt=module=git.grandrace.cn/iproto/ipark --go-grpc_opt=module=git.grandrace.cn/iproto/ipark  --go-grpc_out=paths=import:. --go_out=paths=import:. modules/common_msgs/iproto_msgs/*.proto
protoc  --ts_proto_out=./v3  --ts_proto_opt=outputEncodeMethods=false,outputJsonMethods=false,outputClientImpl=false modules/common_msgs/iproto_msgs/*.proto

