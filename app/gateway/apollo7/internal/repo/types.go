package repo

type AddCarOperationLog struct {
	ScenicAreaID   int
	Origin         string
	OriginIp       string
	OriginUID      int
	CarID          int
	DeviceId       string
	Lon            *float64
	Lat            *float64
	Mileage        *float64
	Speed          *float64
	Power          *float64
	DrivingState   *string
	OperateName    string
	OperateResult  string
	OperateSuccess bool
}
