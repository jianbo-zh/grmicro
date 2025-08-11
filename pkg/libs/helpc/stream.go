package helpc

import (
	"encoding/base64"
	"strconv"
)

func PushRtspStreamUrl(streamHost string, env string, deviceId string, cameraId int) string {
	return "rtsp://" + streamHost + ":5544/live/" + roomId(env, deviceId, cameraId)
}

func PullHlsStreamUrl(streamHost string, env string, deviceId string, cameraId int) string {
	return "http://" + streamHost + ":8080/hls/" + roomId(env, deviceId, cameraId) + "/playlist.m3u8"
}

func roomId(env string, deviceId string, cameraId int) string {
	return base64.RawStdEncoding.EncodeToString([]byte(env + "_" + deviceId + "_" + strconv.Itoa(cameraId)))
}
