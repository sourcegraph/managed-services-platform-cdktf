package cesapp

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google/jsii"

	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google/cesapp/internal"
)

type CesAppErrorHandlingSettingsOutputReference interface {
	cdktf.ComplexObject
	// the index of the complex object in a list.
	// Experimental.
	ComplexObjectIndex() interface{}
	// Experimental.
	SetComplexObjectIndex(val interface{})
	// set to true if this item is from inside a set and needs tolist() for accessing it set to "0" for single list items.
	// Experimental.
	ComplexObjectIsFromSet() *bool
	// Experimental.
	SetComplexObjectIsFromSet(val *bool)
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	EndSessionConfig() CesAppErrorHandlingSettingsEndSessionConfigOutputReference
	EndSessionConfigInput() *CesAppErrorHandlingSettingsEndSessionConfig
	ErrorHandlingStrategy() *string
	SetErrorHandlingStrategy(val *string)
	ErrorHandlingStrategyInput() *string
	FallbackResponseConfig() CesAppErrorHandlingSettingsFallbackResponseConfigOutputReference
	FallbackResponseConfigInput() *CesAppErrorHandlingSettingsFallbackResponseConfig
	// Experimental.
	Fqn() *string
	InternalValue() *CesAppErrorHandlingSettings
	SetInternalValue(val *CesAppErrorHandlingSettings)
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktf.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktf.IInterpolatingParent)
	// Experimental.
	ComputeFqn() *string
	// Experimental.
	GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{}
	// Experimental.
	GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable
	// Experimental.
	GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool
	// Experimental.
	GetListAttribute(terraformAttribute *string) *[]*string
	// Experimental.
	GetNumberAttribute(terraformAttribute *string) *float64
	// Experimental.
	GetNumberListAttribute(terraformAttribute *string) *[]*float64
	// Experimental.
	GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64
	// Experimental.
	GetStringAttribute(terraformAttribute *string) *string
	// Experimental.
	GetStringMapAttribute(terraformAttribute *string) *map[string]*string
	// Experimental.
	InterpolationAsList() cdktf.IResolvable
	// Experimental.
	InterpolationForAttribute(property *string) cdktf.IResolvable
	PutEndSessionConfig(value *CesAppErrorHandlingSettingsEndSessionConfig)
	PutFallbackResponseConfig(value *CesAppErrorHandlingSettingsFallbackResponseConfig)
	ResetEndSessionConfig()
	ResetErrorHandlingStrategy()
	ResetFallbackResponseConfig()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(_context cdktf.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for CesAppErrorHandlingSettingsOutputReference
type jsiiProxy_CesAppErrorHandlingSettingsOutputReference struct {
	internal.Type__cdktfComplexObject
}

func (j *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) EndSessionConfig() CesAppErrorHandlingSettingsEndSessionConfigOutputReference {
	var returns CesAppErrorHandlingSettingsEndSessionConfigOutputReference
	_jsii_.Get(
		j,
		"endSessionConfig",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) EndSessionConfigInput() *CesAppErrorHandlingSettingsEndSessionConfig {
	var returns *CesAppErrorHandlingSettingsEndSessionConfig
	_jsii_.Get(
		j,
		"endSessionConfigInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) ErrorHandlingStrategy() *string {
	var returns *string
	_jsii_.Get(
		j,
		"errorHandlingStrategy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) ErrorHandlingStrategyInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"errorHandlingStrategyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) FallbackResponseConfig() CesAppErrorHandlingSettingsFallbackResponseConfigOutputReference {
	var returns CesAppErrorHandlingSettingsFallbackResponseConfigOutputReference
	_jsii_.Get(
		j,
		"fallbackResponseConfig",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) FallbackResponseConfigInput() *CesAppErrorHandlingSettingsFallbackResponseConfig {
	var returns *CesAppErrorHandlingSettingsFallbackResponseConfig
	_jsii_.Get(
		j,
		"fallbackResponseConfigInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) InternalValue() *CesAppErrorHandlingSettings {
	var returns *CesAppErrorHandlingSettings
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) TerraformResource() cdktf.IInterpolatingParent {
	var returns cdktf.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewCesAppErrorHandlingSettingsOutputReference(terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) CesAppErrorHandlingSettingsOutputReference {
	_init_.Initialize()

	if err := validateNewCesAppErrorHandlingSettingsOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_CesAppErrorHandlingSettingsOutputReference{}

	_jsii_.Create(
		"@cdktf/provider-google.cesApp.CesAppErrorHandlingSettingsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewCesAppErrorHandlingSettingsOutputReference_Override(c CesAppErrorHandlingSettingsOutputReference, terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google.cesApp.CesAppErrorHandlingSettingsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		c,
	)
}

func (j *jsiiProxy_CesAppErrorHandlingSettingsOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_CesAppErrorHandlingSettingsOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_CesAppErrorHandlingSettingsOutputReference)SetErrorHandlingStrategy(val *string) {
	if err := j.validateSetErrorHandlingStrategyParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"errorHandlingStrategy",
		val,
	)
}

func (j *jsiiProxy_CesAppErrorHandlingSettingsOutputReference)SetInternalValue(val *CesAppErrorHandlingSettings) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_CesAppErrorHandlingSettingsOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_CesAppErrorHandlingSettingsOutputReference)SetTerraformResource(val cdktf.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (c *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := c.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		c,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
	if err := c.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		c,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := c.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		c,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := c.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		c,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := c.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		c,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := c.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		c,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := c.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		c,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := c.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		c,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := c.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		c,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) InterpolationAsList() cdktf.IResolvable {
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		c,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) InterpolationForAttribute(property *string) cdktf.IResolvable {
	if err := c.validateInterpolationForAttributeParameters(property); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		c,
		"interpolationForAttribute",
		[]interface{}{property},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) PutEndSessionConfig(value *CesAppErrorHandlingSettingsEndSessionConfig) {
	if err := c.validatePutEndSessionConfigParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"putEndSessionConfig",
		[]interface{}{value},
	)
}

func (c *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) PutFallbackResponseConfig(value *CesAppErrorHandlingSettingsFallbackResponseConfig) {
	if err := c.validatePutFallbackResponseConfigParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"putFallbackResponseConfig",
		[]interface{}{value},
	)
}

func (c *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) ResetEndSessionConfig() {
	_jsii_.InvokeVoid(
		c,
		"resetEndSessionConfig",
		nil, // no parameters
	)
}

func (c *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) ResetErrorHandlingStrategy() {
	_jsii_.InvokeVoid(
		c,
		"resetErrorHandlingStrategy",
		nil, // no parameters
	)
}

func (c *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) ResetFallbackResponseConfig() {
	_jsii_.InvokeVoid(
		c,
		"resetFallbackResponseConfig",
		nil, // no parameters
	)
}

func (c *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) Resolve(_context cdktf.IResolveContext) interface{} {
	if err := c.validateResolveParameters(_context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		c,
		"resolve",
		[]interface{}{_context},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CesAppErrorHandlingSettingsOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

