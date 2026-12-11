package vertexaipersistentresource

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google/jsii"

	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google/vertexaipersistentresource/internal"
)

type VertexAiPersistentResourceResourceRuntimeSpecOutputReference interface {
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
	// Experimental.
	Fqn() *string
	InternalValue() *VertexAiPersistentResourceResourceRuntimeSpec
	SetInternalValue(val *VertexAiPersistentResourceResourceRuntimeSpec)
	RaySpec() VertexAiPersistentResourceResourceRuntimeSpecRaySpecOutputReference
	RaySpecInput() *VertexAiPersistentResourceResourceRuntimeSpecRaySpec
	ServiceAccountSpec() VertexAiPersistentResourceResourceRuntimeSpecServiceAccountSpecOutputReference
	ServiceAccountSpecInput() *VertexAiPersistentResourceResourceRuntimeSpecServiceAccountSpec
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
	PutRaySpec(value *VertexAiPersistentResourceResourceRuntimeSpecRaySpec)
	PutServiceAccountSpec(value *VertexAiPersistentResourceResourceRuntimeSpecServiceAccountSpec)
	ResetRaySpec()
	ResetServiceAccountSpec()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(_context cdktf.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for VertexAiPersistentResourceResourceRuntimeSpecOutputReference
type jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference struct {
	internal.Type__cdktfComplexObject
}

func (j *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) InternalValue() *VertexAiPersistentResourceResourceRuntimeSpec {
	var returns *VertexAiPersistentResourceResourceRuntimeSpec
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) RaySpec() VertexAiPersistentResourceResourceRuntimeSpecRaySpecOutputReference {
	var returns VertexAiPersistentResourceResourceRuntimeSpecRaySpecOutputReference
	_jsii_.Get(
		j,
		"raySpec",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) RaySpecInput() *VertexAiPersistentResourceResourceRuntimeSpecRaySpec {
	var returns *VertexAiPersistentResourceResourceRuntimeSpecRaySpec
	_jsii_.Get(
		j,
		"raySpecInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) ServiceAccountSpec() VertexAiPersistentResourceResourceRuntimeSpecServiceAccountSpecOutputReference {
	var returns VertexAiPersistentResourceResourceRuntimeSpecServiceAccountSpecOutputReference
	_jsii_.Get(
		j,
		"serviceAccountSpec",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) ServiceAccountSpecInput() *VertexAiPersistentResourceResourceRuntimeSpecServiceAccountSpec {
	var returns *VertexAiPersistentResourceResourceRuntimeSpecServiceAccountSpec
	_jsii_.Get(
		j,
		"serviceAccountSpecInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) TerraformResource() cdktf.IInterpolatingParent {
	var returns cdktf.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewVertexAiPersistentResourceResourceRuntimeSpecOutputReference(terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) VertexAiPersistentResourceResourceRuntimeSpecOutputReference {
	_init_.Initialize()

	if err := validateNewVertexAiPersistentResourceResourceRuntimeSpecOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference{}

	_jsii_.Create(
		"@cdktf/provider-google.vertexAiPersistentResource.VertexAiPersistentResourceResourceRuntimeSpecOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewVertexAiPersistentResourceResourceRuntimeSpecOutputReference_Override(v VertexAiPersistentResourceResourceRuntimeSpecOutputReference, terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google.vertexAiPersistentResource.VertexAiPersistentResourceResourceRuntimeSpecOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		v,
	)
}

func (j *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference)SetInternalValue(val *VertexAiPersistentResourceResourceRuntimeSpec) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference)SetTerraformResource(val cdktf.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (v *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		v,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := v.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		v,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
	if err := v.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		v,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := v.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		v,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := v.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		v,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := v.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		v,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := v.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		v,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := v.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		v,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := v.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		v,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := v.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		v,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) InterpolationAsList() cdktf.IResolvable {
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		v,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) InterpolationForAttribute(property *string) cdktf.IResolvable {
	if err := v.validateInterpolationForAttributeParameters(property); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		v,
		"interpolationForAttribute",
		[]interface{}{property},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) PutRaySpec(value *VertexAiPersistentResourceResourceRuntimeSpecRaySpec) {
	if err := v.validatePutRaySpecParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"putRaySpec",
		[]interface{}{value},
	)
}

func (v *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) PutServiceAccountSpec(value *VertexAiPersistentResourceResourceRuntimeSpecServiceAccountSpec) {
	if err := v.validatePutServiceAccountSpecParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"putServiceAccountSpec",
		[]interface{}{value},
	)
}

func (v *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) ResetRaySpec() {
	_jsii_.InvokeVoid(
		v,
		"resetRaySpec",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) ResetServiceAccountSpec() {
	_jsii_.InvokeVoid(
		v,
		"resetServiceAccountSpec",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) Resolve(_context cdktf.IResolveContext) interface{} {
	if err := v.validateResolveParameters(_context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		v,
		"resolve",
		[]interface{}{_context},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiPersistentResourceResourceRuntimeSpecOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		v,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

