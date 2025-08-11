package lonlat

import "math"

// Segment 表示路线中的一个路段，由多个点组成
type Segment struct {
	Points []*Coord // 路段中的点序列
}

// Route 表示整个路线，由多个路段组成
type Route struct {
	Segments []*Segment // 路线中的路段序列
}

// distance 计算两点间的地球表面距离（米），使用Haversine公式
func distance(p1, p2 Coord) float64 {
	const R = 6371000 // 地球平均半径（米）

	// 将角度转换为弧度
	lat1 := p1.Lat * math.Pi / 180
	lon1 := p1.Lon * math.Pi / 180
	lat2 := p2.Lat * math.Pi / 180
	lon2 := p2.Lon * math.Pi / 180

	// 经纬度差值
	dlat := lat2 - lat1
	dlon := lon2 - lon1

	// Haversine公式
	a := math.Sin(dlat/2)*math.Sin(dlat/2) +
		math.Cos(lat1)*math.Cos(lat2)*
			math.Sin(dlon/2)*math.Sin(dlon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c
}

// calculateProjection 计算车辆到线段的投影点及参数t
func calculateProjection(car Coord, p1, p2 Coord) (Coord, float64) {
	// 处理线段退化为点的情况
	if p1.Lat == p2.Lat && p1.Lon == p2.Lon {
		return p1, 0
	}

	// 向量AB
	ax := p2.Lon - p1.Lon
	ay := p2.Lat - p1.Lat
	// 向量AP
	bx := car.Lon - p1.Lon
	by := car.Lat - p1.Lat

	// 计算点积
	dotAPAB := bx*ax + by*ay
	dotABAB := ax*ax + ay*ay

	// 避免除零错误
	if dotABAB < 1e-10 {
		return p1, 0
	}

	t := dotAPAB / dotABAB

	// 根据t值确定投影点位置
	if t < 0 {
		return p1, t
	} else if t > 1 {
		return p2, t
	}
	// 线段上的投影点
	return Coord{
		Lon: p1.Lon + t*ax,
		Lat: p1.Lat + t*ay,
	}, t
}

// calcDistanceFromPoint 计算从指定位置开始到路线终点的距离
func calcDistanceFromPoint(route *Route, segIndex, pointIndex int) float64 {
	totalDist := 0.0

	// 1. 计算当前路段剩余距离
	if segIndex < len(route.Segments) {
		seg := route.Segments[segIndex]
		// 从指定点开始到当前路段终点
		for i := pointIndex; i < len(seg.Points)-1; i++ {
			totalDist += distance(*seg.Points[i], *seg.Points[i+1])
		}
	}

	// 2. 计算后续所有路段的距离
	for s := segIndex + 1; s < len(route.Segments); s++ {
		seg := route.Segments[s]
		for i := 0; i < len(seg.Points)-1; i++ {
			totalDist += distance(*seg.Points[i], *seg.Points[i+1])
		}
	}

	return totalDist
}

// CalculateRemainingDistance 计算车辆到达目的地的剩余距离
func CalculateRemainingDistance(car *Coord, route *Route) float64 {
	// 处理空输入
	if car == nil || route == nil || len(route.Segments) == 0 {
		return 0
	}

	minDist := math.MaxFloat64
	closestSegIndex := -1   // 最近线段所在的路段索引
	closestPointIndex := -1 // 最近线段的起点索引
	var closestProj Coord   // 最近投影点
	var closestT float64    // 最近投影点的参数t

	// 遍历所有路段和线段
	for segIdx, seg := range route.Segments {
		// 跳过少于两个点的路段
		if len(seg.Points) < 2 {
			continue
		}

		// 遍历当前路段中的所有线段
		for i := 0; i < len(seg.Points)-1; i++ {
			p1 := *seg.Points[i]
			p2 := *seg.Points[i+1]

			// 计算车辆到当前线段的投影
			proj, t := calculateProjection(*car, p1, p2)
			dist := distance(*car, proj)

			// 更新最近投影点信息
			if dist < minDist {
				minDist = dist
				closestSegIndex = segIdx
				closestPointIndex = i
				closestProj = proj
				closestT = t
			}
		}
	}

	// 未找到有效线段时返回0
	if closestSegIndex == -1 {
		return 0
	}

	// 获取最近线段的两端点
	seg := route.Segments[closestSegIndex]
	p1 := seg.Points[closestPointIndex]
	p2 := seg.Points[closestPointIndex+1]

	// 确定车辆应该前往的路线上的点，以及从该点到终点的剩余距离
	var targetPoint Coord
	var remainingRouteDistance float64

	if closestT <= 0 {
		// 投影点在线段起点之前或就是起点，目标是线段起点
		targetPoint = *p1
		remainingRouteDistance = calcDistanceFromPoint(route, closestSegIndex, closestPointIndex)
	} else if closestT >= 1 {
		// 投影点在线段终点之后或就是终点，目标是线段终点
		targetPoint = *p2
		remainingRouteDistance = calcDistanceFromPoint(route, closestSegIndex, closestPointIndex+1)
	} else {
		// 投影点在线段上，目标是投影点
		targetPoint = closestProj
		distToSegmentEnd := distance(closestProj, *p2)
		remainingRouteDistance = distToSegmentEnd + calcDistanceFromPoint(route, closestSegIndex, closestPointIndex+1)
	}

	// 车辆到目标点的距离 + 目标点到终点的路线距离
	distanceToTarget := distance(*car, targetPoint)
	return distanceToTarget + remainingRouteDistance
}
