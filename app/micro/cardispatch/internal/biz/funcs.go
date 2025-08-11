package biz

import (
	"grmicro/pkg/data/database/fieldstate"
	"grmicro/pkg/data/database/fieldtype"
)

func IsMaintainScheTask(scheMode fieldtype.ScheMode) bool {
	switch scheMode {
	case fieldtype.ScheMode_OpsAttractionCustomers,
		fieldtype.ScheMode_OpsDeploymentVehicles:
		return true

	default:
		return false
	}
}

func DispatchState(scheMode fieldtype.ScheMode) []fieldstate.DrivingState {
	switch scheMode {
	case fieldtype.ScheMode_OpsAttractionCustomers,
		fieldtype.ScheMode_OpsDeploymentVehicles:
		return []fieldstate.DrivingState{
			fieldstate.DrivingState_Maintain_Auto,
			fieldstate.DrivingState_Maintain_Lock,
			fieldstate.DrivingState_Operation_Lock,
		}

	default:
		return []fieldstate.DrivingState{
			fieldstate.DrivingState_Operation_Auto,
			fieldstate.DrivingState_Operation_Lock,
		}
	}
}

func DispatchStateAuto(scheMode fieldtype.ScheMode) fieldstate.DrivingState {
	switch scheMode {
	case fieldtype.ScheMode_OpsAttractionCustomers,
		fieldtype.ScheMode_OpsDeploymentVehicles:
		return fieldstate.DrivingState_Maintain_Auto

	default:
		return fieldstate.DrivingState_Operation_Auto
	}
}

func DispatchStateLock(scheMode fieldtype.ScheMode) fieldstate.DrivingState {
	switch scheMode {
	case fieldtype.ScheMode_OpsAttractionCustomers,
		fieldtype.ScheMode_OpsDeploymentVehicles:
		return fieldstate.DrivingState_Maintain_Lock

	default:
		return fieldstate.DrivingState_Operation_Lock
	}
}

func StartDrivingState(scheMode fieldtype.ScheMode) []fieldstate.DrivingState {
	switch scheMode {
	case fieldtype.ScheMode_OpsAttractionCustomers,
		fieldtype.ScheMode_OpsDeploymentVehicles:
		return []fieldstate.DrivingState{
			fieldstate.DrivingState_Operation_Lock,
			fieldstate.DrivingState_Maintain_Lock,
		}
	default:
		return []fieldstate.DrivingState{fieldstate.DrivingState_Operation_Lock}
	}
}

func EndDrivingState(scheMode fieldtype.ScheMode) fieldstate.DrivingState {
	return fieldstate.DrivingState_Operation_Lock
}
