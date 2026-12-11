package saasruntimeunitkind

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google/jsii"

	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google/saasruntimeunitkind/internal"
)

type SaasRuntimeUnitKindInputVariableMappingsToOutputReference interface {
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
	Dependency() *string
	SetDependency(val *string)
	DependencyInput() *string
	// Experimental.
	Fqn() *string
	IgnoreForLookup() interface{}
	SetIgnoreForLookup(val interface{})
	IgnoreForLookupInput() interface{}
	InputVariable() *string
	SetInputVariable(val *string)
	InputVariableInput() *string
	InternalValue() *SaasRuntimeUnitKindInputVariableMappingsTo
	SetInternalValue(val *SaasRuntimeUnitKindInputVariableMappingsTo)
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
	ResetIgnoreForLookup()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(_context cdktf.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for SaasRuntimeUnitKindInputVariableMappingsToOutputReference
type jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference struct {
	internal.Type__cdktfComplexObject
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) Dependency() *string {
	var returns *string
	_jsii_.Get(
		j,
		"dependency",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) DependencyInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"dependencyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) IgnoreForLookup() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"ignoreForLookup",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) IgnoreForLookupInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"ignoreForLookupInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) InputVariable() *string {
	var returns *string
	_jsii_.Get(
		j,
		"inputVariable",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) InputVariableInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"inputVariableInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) InternalValue() *SaasRuntimeUnitKindInputVariableMappingsTo {
	var returns *SaasRuntimeUnitKindInputVariableMappingsTo
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) TerraformResource() cdktf.IInterpolatingParent {
	var returns cdktf.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewSaasRuntimeUnitKindInputVariableMappingsToOutputReference(terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) SaasRuntimeUnitKindInputVariableMappingsToOutputReference {
	_init_.Initialize()

	if err := validateNewSaasRuntimeUnitKindInputVariableMappingsToOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference{}

	_jsii_.Create(
		"@cdktf/provider-google.saasRuntimeUnitKind.SaasRuntimeUnitKindInputVariableMappingsToOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewSaasRuntimeUnitKindInputVariableMappingsToOutputReference_Override(s SaasRuntimeUnitKindInputVariableMappingsToOutputReference, terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google.saasRuntimeUnitKind.SaasRuntimeUnitKindInputVariableMappingsToOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		s,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference)SetDependency(val *string) {
	if err := j.validateSetDependencyParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"dependency",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference)SetIgnoreForLookup(val interface{}) {
	if err := j.validateSetIgnoreForLookupParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"ignoreForLookup",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference)SetInputVariable(val *string) {
	if err := j.validateSetInputVariableParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"inputVariable",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference)SetInternalValue(val *SaasRuntimeUnitKindInputVariableMappingsTo) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference)SetTerraformResource(val cdktf.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		s,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := s.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		s,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
	if err := s.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		s,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := s.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		s,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := s.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		s,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := s.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		s,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := s.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		s,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := s.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		s,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := s.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		s,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := s.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		s,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) InterpolationAsList() cdktf.IResolvable {
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		s,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) InterpolationForAttribute(property *string) cdktf.IResolvable {
	if err := s.validateInterpolationForAttributeParameters(property); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		s,
		"interpolationForAttribute",
		[]interface{}{property},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) ResetIgnoreForLookup() {
	_jsii_.InvokeVoid(
		s,
		"resetIgnoreForLookup",
		nil, // no parameters
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) Resolve(_context cdktf.IResolveContext) interface{} {
	if err := s.validateResolveParameters(_context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		s,
		"resolve",
		[]interface{}{_context},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKindInputVariableMappingsToOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		s,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

