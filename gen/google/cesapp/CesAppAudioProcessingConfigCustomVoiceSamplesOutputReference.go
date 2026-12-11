package cesapp

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google/jsii"

	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google/cesapp/internal"
)

type CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference interface {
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
	ConsentAudioGcsUri() *string
	SetConsentAudioGcsUri(val *string)
	ConsentAudioGcsUriInput() *string
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	Name() *string
	SetName(val *string)
	NameInput() *string
	PreviewText() *string
	SetPreviewText(val *string)
	PreviewTextInput() *string
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktf.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktf.IInterpolatingParent)
	VoiceInstruction() *string
	SetVoiceInstruction(val *string)
	VoiceInstructionInput() *string
	VoiceSampleGcsUri() *string
	SetVoiceSampleGcsUri(val *string)
	VoiceSampleGcsUriInput() *string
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
	ResetConsentAudioGcsUri()
	ResetName()
	ResetPreviewText()
	ResetVoiceInstruction()
	ResetVoiceSampleGcsUri()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(_context cdktf.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference
type jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference struct {
	internal.Type__cdktfComplexObject
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) ConsentAudioGcsUri() *string {
	var returns *string
	_jsii_.Get(
		j,
		"consentAudioGcsUri",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) ConsentAudioGcsUriInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"consentAudioGcsUriInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) NameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) PreviewText() *string {
	var returns *string
	_jsii_.Get(
		j,
		"previewText",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) PreviewTextInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"previewTextInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) TerraformResource() cdktf.IInterpolatingParent {
	var returns cdktf.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) VoiceInstruction() *string {
	var returns *string
	_jsii_.Get(
		j,
		"voiceInstruction",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) VoiceInstructionInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"voiceInstructionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) VoiceSampleGcsUri() *string {
	var returns *string
	_jsii_.Get(
		j,
		"voiceSampleGcsUri",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) VoiceSampleGcsUriInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"voiceSampleGcsUriInput",
		&returns,
	)
	return returns
}


func NewCesAppAudioProcessingConfigCustomVoiceSamplesOutputReference(terraformResource cdktf.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference {
	_init_.Initialize()

	if err := validateNewCesAppAudioProcessingConfigCustomVoiceSamplesOutputReferenceParameters(terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet); err != nil {
		panic(err)
	}
	j := jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference{}

	_jsii_.Create(
		"@cdktf/provider-google.cesApp.CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		&j,
	)

	return &j
}

func NewCesAppAudioProcessingConfigCustomVoiceSamplesOutputReference_Override(c CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference, terraformResource cdktf.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google.cesApp.CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		c,
	)
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference)SetConsentAudioGcsUri(val *string) {
	if err := j.validateSetConsentAudioGcsUriParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"consentAudioGcsUri",
		val,
	)
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference)SetName(val *string) {
	if err := j.validateSetNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"name",
		val,
	)
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference)SetPreviewText(val *string) {
	if err := j.validateSetPreviewTextParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"previewText",
		val,
	)
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference)SetTerraformResource(val cdktf.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference)SetVoiceInstruction(val *string) {
	if err := j.validateSetVoiceInstructionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"voiceInstruction",
		val,
	)
}

func (j *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference)SetVoiceSampleGcsUri(val *string) {
	if err := j.validateSetVoiceSampleGcsUriParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"voiceSampleGcsUri",
		val,
	)
}

func (c *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (c *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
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

func (c *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (c *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (c *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (c *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (c *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (c *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (c *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (c *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) InterpolationAsList() cdktf.IResolvable {
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		c,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) InterpolationForAttribute(property *string) cdktf.IResolvable {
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

func (c *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) ResetConsentAudioGcsUri() {
	_jsii_.InvokeVoid(
		c,
		"resetConsentAudioGcsUri",
		nil, // no parameters
	)
}

func (c *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) ResetName() {
	_jsii_.InvokeVoid(
		c,
		"resetName",
		nil, // no parameters
	)
}

func (c *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) ResetPreviewText() {
	_jsii_.InvokeVoid(
		c,
		"resetPreviewText",
		nil, // no parameters
	)
}

func (c *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) ResetVoiceInstruction() {
	_jsii_.InvokeVoid(
		c,
		"resetVoiceInstruction",
		nil, // no parameters
	)
}

func (c *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) ResetVoiceSampleGcsUri() {
	_jsii_.InvokeVoid(
		c,
		"resetVoiceSampleGcsUri",
		nil, // no parameters
	)
}

func (c *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) Resolve(_context cdktf.IResolveContext) interface{} {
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

func (c *jsiiProxy_CesAppAudioProcessingConfigCustomVoiceSamplesOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

