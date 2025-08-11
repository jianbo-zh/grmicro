package bootstrap

import (
	"fmt"
	"time"

	"grmicro/pkg/libs/grpcc/metadatac"
)

var Service *ServiceInfo

type ServiceInfo struct {
	Id       string
	Name     string
	Version  string
	Metadata map[string]string
	LogName  string
}

func RegisterServiceInfo(name string, version string, metadata map[string]string, logName string) {
	id := fmt.Sprintf("%d", time.Now().UnixMilli())

	if metadata == nil {
		metadata = make(map[string]string)
	}
	metadata[metadatac.Key_InstanceId] = id

	Service = &ServiceInfo{
		Id:       id,
		Name:     name,
		Version:  version,
		Metadata: metadata,
		LogName:  logName,
	}
}

func (s *ServiceInfo) GetInstanceId() string {
	return s.Name + "." + s.Id
}

func (s *ServiceInfo) SetMataData(k, v string) {
	if s.Metadata == nil {
		s.Metadata = make(map[string]string)
	}
	s.Metadata[k] = v
}
