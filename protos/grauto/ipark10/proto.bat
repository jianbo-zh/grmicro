
@echo off

set "folder_to_delete=v3"

if exist "%folder_to_delete%" (
    echo Delete: %folder_to_delete%
    rd /s /q "%folder_to_delete%"
    echo OK!
) else (
    echo No found: %folder_to_delete%
)

protoc --proto_path=. -I=./third_party --go_opt=module=git.grandrace.cn/iproto/ipark --go-grpc_opt=module=git.grandrace.cn/iproto/ipark --go-grpc_out=paths=import:. --go_out=paths=import:. modules/common_msgs/iproto_msgs/*.proto modules/file_service/*.proto modules/media_service/*.proto

cd v3

  echo module git.grandrace.cn/iproto/ipark/v3 > "go.mod"
  echo go 1.23 >> "go.mod"
  echo toolchain go1.23.7 >> "go.mod"
  echo require ( >> "go.mod"
  echo    google.golang.org/grpc v1.72.1 >> "go.mod"
  echo    google.golang.org/protobuf v1.36.6 >> "go.mod"
  echo ) >> "go.mod"


go mod tidy
cd ..\
