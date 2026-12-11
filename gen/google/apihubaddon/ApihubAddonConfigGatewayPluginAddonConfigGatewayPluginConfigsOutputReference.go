package apihubaddon

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google/jsii"

	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google/apihubaddon/internal"
)

type ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference interface {
	cdktf.ComplexObject
	ApigeeEdgeConfig() ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeEdgeConfigOutputReference
	ApigeeEdgeConfigInput() *ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeEdgeConfig
	ApigeeOpdkConfig() ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeOpdkConfigOutputReference
	ApigeeOpdkConfigInput() *ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeOpdkConfig
	ApigeeXHybridConfig() ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeXHybridConfigOutputReference
	ApigeeXHybridConfigInput() *ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeXHybridConfig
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
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	PluginInstance() *string
	SetPluginInstance(val *string)
	PluginInstanceInput() *string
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
	PutApigeeEdgeConfig(value *ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeEdgeConfig)
	PutApigeeOpdkConfig(value *ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeOpdkConfig)
	PutApigeeXHybridConfig(value *ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeXHybridConfig)
	ResetApigeeEdgeConfig()
	ResetApigeeOpdkConfig()
	ResetApigeeXHybridConfig()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(_context cdktf.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference
type jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference struct {
	internal.Type__cdktfComplexObject
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) ApigeeEdgeConfig() ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeEdgeConfigOutputReference {
	var returns ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeEdgeConfigOutputReference
	_jsii_.Get(
		j,
		"apigeeEdgeConfig",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) ApigeeEdgeConfigInput() *ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeEdgeConfig {
	var returns *ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeEdgeConfig
	_jsii_.Get(
		j,
		"apigeeEdgeConfigInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) ApigeeOpdkConfig() ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeOpdkConfigOutputReference {
	var returns ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeOpdkConfigOutputReference
	_jsii_.Get(
		j,
		"apigeeOpdkConfig",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) ApigeeOpdkConfigInput() *ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeOpdkConfig {
	var returns *ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeOpdkConfig
	_jsii_.Get(
		j,
		"apigeeOpdkConfigInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) ApigeeXHybridConfig() ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeXHybridConfigOutputReference {
	var returns ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeXHybridConfigOutputReference
	_jsii_.Get(
		j,
		"apigeeXHybridConfig",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) ApigeeXHybridConfigInput() *ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeXHybridConfig {
	var returns *ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeXHybridConfig
	_jsii_.Get(
		j,
		"apigeeXHybridConfigInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) PluginInstance() *string {
	var returns *string
	_jsii_.Get(
		j,
		"pluginInstance",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) PluginInstanceInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"pluginInstanceInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) TerraformResource() cdktf.IInterpolatingParent {
	var returns cdktf.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference(terraformResource cdktf.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference {
	_init_.Initialize()

	if err := validateNewApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReferenceParameters(terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet); err != nil {
		panic(err)
	}
	j := jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference{}

	_jsii_.Create(
		"@cdktf/provider-google.apihubAddon.ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		&j,
	)

	return &j
}

func NewApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference_Override(a ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference, terraformResource cdktf.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google.apihubAddon.ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		a,
	)
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference)SetPluginInstance(val *string) {
	if err := j.validateSetPluginInstanceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"pluginInstance",
		val,
	)
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference)SetTerraformResource(val cdktf.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (a *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := a.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		a,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
	if err := a.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		a,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := a.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		a,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := a.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		a,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := a.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		a,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := a.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		a,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := a.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		a,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := a.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		a,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := a.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		a,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) InterpolationAsList() cdktf.IResolvable {
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		a,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) InterpolationForAttribute(property *string) cdktf.IResolvable {
	if err := a.validateInterpolationForAttributeParameters(property); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		a,
		"interpolationForAttribute",
		[]interface{}{property},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) PutApigeeEdgeConfig(value *ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeEdgeConfig) {
	if err := a.validatePutApigeeEdgeConfigParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putApigeeEdgeConfig",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) PutApigeeOpdkConfig(value *ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeOpdkConfig) {
	if err := a.validatePutApigeeOpdkConfigParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putApigeeOpdkConfig",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) PutApigeeXHybridConfig(value *ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsApigeeXHybridConfig) {
	if err := a.validatePutApigeeXHybridConfigParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putApigeeXHybridConfig",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) ResetApigeeEdgeConfig() {
	_jsii_.InvokeVoid(
		a,
		"resetApigeeEdgeConfig",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) ResetApigeeOpdkConfig() {
	_jsii_.InvokeVoid(
		a,
		"resetApigeeOpdkConfig",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) ResetApigeeXHybridConfig() {
	_jsii_.InvokeVoid(
		a,
		"resetApigeeXHybridConfig",
		nil, // no parameters
	)
}

func (a *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) Resolve(_context cdktf.IResolveContext) interface{} {
	if err := a.validateResolveParameters(_context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		a,
		"resolve",
		[]interface{}{_context},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ApihubAddonConfigGatewayPluginAddonConfigGatewayPluginConfigsOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

