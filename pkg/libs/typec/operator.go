package typec

import (
	"time"
)

var (
	// 项目开始运营时间
	PROJT_STIME = time.Date(2024, 9, 4, 0, 0, 0, 0, time.Local)
	// 仪表盘2上线时间
	STATS_STIME = time.Date(2024, 4, 2, 0, 0, 0, 0, time.Local)
)

const (
	// 定义车辆是否运营的时间常量
	CarOperationSec = 1800 // 30分钟
)

const (
	Service_WebAdmin      string = "web_admin.GR"
	Service_WxmpUser      string = "wxmp_user.GR"
	Service_WxmpOps       string = "wxmp_ops.GR"
	Service_AppUser       string = "app_user.GR"
	Service_HapiWxNotify  string = "hapi_wxnotify.GR"
	Service_HapiUpload    string = "hapi_upload.GR"
	Service_GwCarProxy    string = "gw_carproxy.GR"
	Service_BpTask        string = "bp_task.GR"
	Service_MsOrder       string = "ms_order.GR"
	Service_MsFileStorage string = "ms_filestorage.GR"
	Service_MsMessage     string = "ms_message.GR"
	Service_MsParkMap     string = "ms_parkmap.GR"
	Service_MsCarMeasure  string = "ms_carmeasure.GR"
	Service_MsCarAuth     string = "ms_carauth.GR"
	Service_MsCarConfig   string = "ms_carconfig.GR"
	Service_MsCarDispatch string = "ms_cardispatch.GR"
	Service_MsCarFlight   string = "ms_carflight.GR"
	Service_MsCarControl  string = "ms_carcontrol.GR"
	Service_MsCarOTA      string = "ms_carota.GR"
)
