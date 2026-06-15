package value

import (
	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
)

func ValueFromProto(pb *componentV1.Value) componentDomain.Value {
    if pb == nil {
        return componentDomain.Value{}
    }
    switch kind := pb.Kind.(type) {
    case *componentV1.Value_StringValue:
        return NewStringValue(kind.StringValue)
    case *componentV1.Value_Int64Value:
        return NewInt64Value(kind.Int64Value)
    case *componentV1.Value_DoubleValue:
        return NewDoubleValue(kind.DoubleValue)
    case *componentV1.Value_BoolValue:
        return NewBoolValue(kind.BoolValue)
    }
    return componentDomain.Value{}
}

func NewStringValue(v string) componentDomain.Value {
	return componentDomain.Value{StringValue: &v}
}

func NewInt64Value(v int64) componentDomain.Value {
	return componentDomain.Value{Int64Value: &v}
}

func NewDoubleValue(v float64) componentDomain.Value {
	return componentDomain.Value{DoubleValue: &v}
}

func NewBoolValue(v bool) componentDomain.Value {
	return componentDomain.Value{BoolValue: &v}
}