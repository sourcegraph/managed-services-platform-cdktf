package vertexaionlineevaluator

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google/jsii"

	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google/vertexaionlineevaluator/internal"
)

type VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference interface {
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
	Duration() VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterDurationOutputReference
	DurationInput() *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterDuration
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	ModelCallErrors() VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterModelCallErrorsOutputReference
	ModelCallErrorsInput() *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterModelCallErrors
	ModelCalls() VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterModelCallsOutputReference
	ModelCallsInput() *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterModelCalls
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktf.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktf.IInterpolatingParent)
	ToolCallErrors() VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterToolCallErrorsOutputReference
	ToolCallErrorsInput() *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterToolCallErrors
	ToolCalls() VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterToolCallsOutputReference
	ToolCallsInput() *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterToolCalls
	TotalTokenUsage() VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterTotalTokenUsageOutputReference
	TotalTokenUsageInput() *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterTotalTokenUsage
	UserTurns() VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterUserTurnsOutputReference
	UserTurnsInput() *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterUserTurns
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
	PutDuration(value *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterDuration)
	PutModelCallErrors(value *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterModelCallErrors)
	PutModelCalls(value *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterModelCalls)
	PutToolCallErrors(value *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterToolCallErrors)
	PutToolCalls(value *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterToolCalls)
	PutTotalTokenUsage(value *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterTotalTokenUsage)
	PutUserTurns(value *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterUserTurns)
	ResetDuration()
	ResetModelCallErrors()
	ResetModelCalls()
	ResetToolCallErrors()
	ResetToolCalls()
	ResetTotalTokenUsage()
	ResetUserTurns()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(_context cdktf.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference
type jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference struct {
	internal.Type__cdktfComplexObject
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) Duration() VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterDurationOutputReference {
	var returns VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterDurationOutputReference
	_jsii_.Get(
		j,
		"duration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) DurationInput() *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterDuration {
	var returns *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterDuration
	_jsii_.Get(
		j,
		"durationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) ModelCallErrors() VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterModelCallErrorsOutputReference {
	var returns VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterModelCallErrorsOutputReference
	_jsii_.Get(
		j,
		"modelCallErrors",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) ModelCallErrorsInput() *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterModelCallErrors {
	var returns *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterModelCallErrors
	_jsii_.Get(
		j,
		"modelCallErrorsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) ModelCalls() VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterModelCallsOutputReference {
	var returns VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterModelCallsOutputReference
	_jsii_.Get(
		j,
		"modelCalls",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) ModelCallsInput() *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterModelCalls {
	var returns *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterModelCalls
	_jsii_.Get(
		j,
		"modelCallsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) TerraformResource() cdktf.IInterpolatingParent {
	var returns cdktf.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) ToolCallErrors() VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterToolCallErrorsOutputReference {
	var returns VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterToolCallErrorsOutputReference
	_jsii_.Get(
		j,
		"toolCallErrors",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) ToolCallErrorsInput() *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterToolCallErrors {
	var returns *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterToolCallErrors
	_jsii_.Get(
		j,
		"toolCallErrorsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) ToolCalls() VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterToolCallsOutputReference {
	var returns VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterToolCallsOutputReference
	_jsii_.Get(
		j,
		"toolCalls",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) ToolCallsInput() *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterToolCalls {
	var returns *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterToolCalls
	_jsii_.Get(
		j,
		"toolCallsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) TotalTokenUsage() VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterTotalTokenUsageOutputReference {
	var returns VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterTotalTokenUsageOutputReference
	_jsii_.Get(
		j,
		"totalTokenUsage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) TotalTokenUsageInput() *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterTotalTokenUsage {
	var returns *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterTotalTokenUsage
	_jsii_.Get(
		j,
		"totalTokenUsageInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) UserTurns() VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterUserTurnsOutputReference {
	var returns VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterUserTurnsOutputReference
	_jsii_.Get(
		j,
		"userTurns",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) UserTurnsInput() *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterUserTurns {
	var returns *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterUserTurns
	_jsii_.Get(
		j,
		"userTurnsInput",
		&returns,
	)
	return returns
}


func NewVertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference(terraformResource cdktf.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference {
	_init_.Initialize()

	if err := validateNewVertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReferenceParameters(terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet); err != nil {
		panic(err)
	}
	j := jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference{}

	_jsii_.Create(
		"@cdktf/provider-google.vertexAiOnlineEvaluator.VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		&j,
	)

	return &j
}

func NewVertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference_Override(v VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference, terraformResource cdktf.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google.vertexAiOnlineEvaluator.VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		v,
	)
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference)SetTerraformResource(val cdktf.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		v,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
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

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) InterpolationAsList() cdktf.IResolvable {
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		v,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) InterpolationForAttribute(property *string) cdktf.IResolvable {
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

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) PutDuration(value *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterDuration) {
	if err := v.validatePutDurationParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"putDuration",
		[]interface{}{value},
	)
}

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) PutModelCallErrors(value *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterModelCallErrors) {
	if err := v.validatePutModelCallErrorsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"putModelCallErrors",
		[]interface{}{value},
	)
}

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) PutModelCalls(value *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterModelCalls) {
	if err := v.validatePutModelCallsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"putModelCalls",
		[]interface{}{value},
	)
}

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) PutToolCallErrors(value *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterToolCallErrors) {
	if err := v.validatePutToolCallErrorsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"putToolCallErrors",
		[]interface{}{value},
	)
}

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) PutToolCalls(value *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterToolCalls) {
	if err := v.validatePutToolCallsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"putToolCalls",
		[]interface{}{value},
	)
}

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) PutTotalTokenUsage(value *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterTotalTokenUsage) {
	if err := v.validatePutTotalTokenUsageParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"putTotalTokenUsage",
		[]interface{}{value},
	)
}

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) PutUserTurns(value *VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterUserTurns) {
	if err := v.validatePutUserTurnsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"putUserTurns",
		[]interface{}{value},
	)
}

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) ResetDuration() {
	_jsii_.InvokeVoid(
		v,
		"resetDuration",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) ResetModelCallErrors() {
	_jsii_.InvokeVoid(
		v,
		"resetModelCallErrors",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) ResetModelCalls() {
	_jsii_.InvokeVoid(
		v,
		"resetModelCalls",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) ResetToolCallErrors() {
	_jsii_.InvokeVoid(
		v,
		"resetToolCallErrors",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) ResetToolCalls() {
	_jsii_.InvokeVoid(
		v,
		"resetToolCalls",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) ResetTotalTokenUsage() {
	_jsii_.InvokeVoid(
		v,
		"resetTotalTokenUsage",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) ResetUserTurns() {
	_jsii_.InvokeVoid(
		v,
		"resetUserTurns",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) Resolve(_context cdktf.IResolveContext) interface{} {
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

func (v *jsiiProxy_VertexAiOnlineEvaluatorCloudObservabilitySessionScopeFilterOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		v,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

