package value

import (
	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
)

// ValueToProto конвертирует доменную Value в protobuf.
func ValueToProto(v componentDomain.Value) *componentV1.Value {
    pb := &componentV1.Value{}
    if s, ok := GetString(v); ok {
        pb.Kind = &componentV1.Value_StringValue{StringValue: s}
    } else if i, ok := GetInt64(v); ok {
        pb.Kind = &componentV1.Value_Int64Value{Int64Value: i}
    } else if d, ok := GetDouble(v); ok {
        pb.Kind = &componentV1.Value_DoubleValue{DoubleValue: d}
    } else if b, ok := GetBool(v); ok {
        pb.Kind = &componentV1.Value_BoolValue{BoolValue: b}
    }
    return pb
}

func GetString(v componentDomain.Value) (string, bool) {
	if v.StringValue != nil {
		return *v.StringValue, true
	}
	return "", false
}

func GetInt64(v componentDomain.Value) (int64, bool) {
	if v.Int64Value != nil {
		return *v.Int64Value, true
	}
	return 0, false
}

func GetDouble(v componentDomain.Value) (float64, bool) {
	if v.DoubleValue != nil {
		return *v.DoubleValue, true
	}
	return 0, false
}

func GetBool(v componentDomain.Value) (bool, bool) {
	if v.BoolValue != nil {
		return *v.BoolValue, true
	}
	return false, false
}