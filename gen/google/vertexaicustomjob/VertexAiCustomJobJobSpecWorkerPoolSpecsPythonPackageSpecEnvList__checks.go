//go:build !no_runtime_type_checking

package vertexaicustomjob

import (
	"fmt"

	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/hashicorp/terraform-cdk-go/cdktf"
)

func (v *jsiiProxy_VertexAiCustomJobJobSpecWorkerPoolSpecsPythonPackageSpecEnvList) validateAllWithMapKeyParameters(mapKeyAttributeName *string) error {
	if mapKeyAttributeName == nil {
		return fmt.Errorf("parameter mapKeyAttributeName is required, but nil was provided")
	}

	return nil
}

func (v *jsiiProxy_VertexAiCustomJobJobSpecWorkerPoolSpecsPythonPackageSpecEnvList) validateGetParameters(index *float64) error {
	if index == nil {
		return fmt.Errorf("parameter index is required, but nil was provided")
	}

	return nil
}

func (v *jsiiProxy_VertexAiCustomJobJobSpecWorkerPoolSpecsPythonPackageSpecEnvList) validateResolveParameters(_context cdktf.IResolveContext) error {
	if _context == nil {
		return fmt.Errorf("parameter _context is required, but nil was provided")
	}

	return nil
}

func (j *jsiiProxy_VertexAiCustomJobJobSpecWorkerPoolSpecsPythonPackageSpecEnvList) validateSetInternalValueParameters(val interface{}) error {
	switch val.(type) {
	case cdktf.IResolvable:
		// ok
	case *[]*VertexAiCustomJobJobSpecWorkerPoolSpecsPythonPackageSpecEnv:
		val := val.(*[]*VertexAiCustomJobJobSpecWorkerPoolSpecsPythonPackageSpecEnv)
		for idx_97dfc6, v := range *val {
			if err := _jsii_.ValidateStruct(v, func() string { return fmt.Sprintf("parameter val[%#v]", idx_97dfc6) }); err != nil {
				return err
			}
		}
	case []*VertexAiCustomJobJobSpecWorkerPoolSpecsPythonPackageSpecEnv:
		val_ := val.([]*VertexAiCustomJobJobSpecWorkerPoolSpecsPythonPackageSpecEnv)
		val := &val_
		for idx_97dfc6, v := range *val {
			if err := _jsii_.ValidateStruct(v, func() string { return fmt.Sprintf("parameter val[%#v]", idx_97dfc6) }); err != nil {
				return err
			}
		}
	default:
		if !_jsii_.IsAnonymousProxy(val) {
			return fmt.Errorf("parameter val must be one of the allowed types: cdktf.IResolvable, *[]*VertexAiCustomJobJobSpecWorkerPoolSpecsPythonPackageSpecEnv; received %#v (a %T)", val, val)
		}
	}

	return nil
}

func (j *jsiiProxy_VertexAiCustomJobJobSpecWorkerPoolSpecsPythonPackageSpecEnvList) validateSetTerraformAttributeParameters(val *string) error {
	if val == nil {
		return fmt.Errorf("parameter val is required, but nil was provided")
	}

	return nil
}

func (j *jsiiProxy_VertexAiCustomJobJobSpecWorkerPoolSpecsPythonPackageSpecEnvList) validateSetTerraformResourceParameters(val cdktf.IInterpolatingParent) error {
	if val == nil {
		return fmt.Errorf("parameter val is required, but nil was provided")
	}

	return nil
}

func (j *jsiiProxy_VertexAiCustomJobJobSpecWorkerPoolSpecsPythonPackageSpecEnvList) validateSetWrapsSetParameters(val *bool) error {
	if val == nil {
		return fmt.Errorf("parameter val is required, but nil was provided")
	}

	return nil
}

func validateNewVertexAiCustomJobJobSpecWorkerPoolSpecsPythonPackageSpecEnvListParameters(terraformResource cdktf.IInterpolatingParent, terraformAttribute *string, wrapsSet *bool) error {
	if terraformResource == nil {
		return fmt.Errorf("parameter terraformResource is required, but nil was provided")
	}

	if terraformAttribute == nil {
		return fmt.Errorf("parameter terraformAttribute is required, but nil was provided")
	}

	if wrapsSet == nil {
		return fmt.Errorf("parameter wrapsSet is required, but nil was provided")
	}

	return nil
}

