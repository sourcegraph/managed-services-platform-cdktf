package googlechronicleparser

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google_beta/jsii"

	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google_beta/googlechronicleparser/internal"
)

type GoogleChronicleParserLowCodeFieldExtractorsOutputReference interface {
	cdktf.ComplexObject
	AppendRepeatedFields() interface{}
	SetAppendRepeatedFields(val interface{})
	AppendRepeatedFieldsInput() interface{}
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
	Extractors() GoogleChronicleParserLowCodeFieldExtractorsExtractorsList
	ExtractorsInput() interface{}
	// Experimental.
	Fqn() *string
	InternalValue() *GoogleChronicleParserLowCodeFieldExtractors
	SetInternalValue(val *GoogleChronicleParserLowCodeFieldExtractors)
	LogFormat() *string
	SetLogFormat(val *string)
	LogFormatInput() *string
	PreprocessConfig() GoogleChronicleParserLowCodeFieldExtractorsPreprocessConfigOutputReference
	PreprocessConfigInput() *GoogleChronicleParserLowCodeFieldExtractorsPreprocessConfig
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktf.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktf.IInterpolatingParent)
	TransformedCbnSnippet() *string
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
	PutExtractors(value interface{})
	PutPreprocessConfig(value *GoogleChronicleParserLowCodeFieldExtractorsPreprocessConfig)
	ResetAppendRepeatedFields()
	ResetExtractors()
	ResetLogFormat()
	ResetPreprocessConfig()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(_context cdktf.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for GoogleChronicleParserLowCodeFieldExtractorsOutputReference
type jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference struct {
	internal.Type__cdktfComplexObject
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) AppendRepeatedFields() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"appendRepeatedFields",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) AppendRepeatedFieldsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"appendRepeatedFieldsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) Extractors() GoogleChronicleParserLowCodeFieldExtractorsExtractorsList {
	var returns GoogleChronicleParserLowCodeFieldExtractorsExtractorsList
	_jsii_.Get(
		j,
		"extractors",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) ExtractorsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"extractorsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) InternalValue() *GoogleChronicleParserLowCodeFieldExtractors {
	var returns *GoogleChronicleParserLowCodeFieldExtractors
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) LogFormat() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logFormat",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) LogFormatInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logFormatInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) PreprocessConfig() GoogleChronicleParserLowCodeFieldExtractorsPreprocessConfigOutputReference {
	var returns GoogleChronicleParserLowCodeFieldExtractorsPreprocessConfigOutputReference
	_jsii_.Get(
		j,
		"preprocessConfig",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) PreprocessConfigInput() *GoogleChronicleParserLowCodeFieldExtractorsPreprocessConfig {
	var returns *GoogleChronicleParserLowCodeFieldExtractorsPreprocessConfig
	_jsii_.Get(
		j,
		"preprocessConfigInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) TerraformResource() cdktf.IInterpolatingParent {
	var returns cdktf.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) TransformedCbnSnippet() *string {
	var returns *string
	_jsii_.Get(
		j,
		"transformedCbnSnippet",
		&returns,
	)
	return returns
}


func NewGoogleChronicleParserLowCodeFieldExtractorsOutputReference(terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) GoogleChronicleParserLowCodeFieldExtractorsOutputReference {
	_init_.Initialize()

	if err := validateNewGoogleChronicleParserLowCodeFieldExtractorsOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference{}

	_jsii_.Create(
		"@cdktf/provider-google_beta.googleChronicleParser.GoogleChronicleParserLowCodeFieldExtractorsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewGoogleChronicleParserLowCodeFieldExtractorsOutputReference_Override(g GoogleChronicleParserLowCodeFieldExtractorsOutputReference, terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google_beta.googleChronicleParser.GoogleChronicleParserLowCodeFieldExtractorsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		g,
	)
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference)SetAppendRepeatedFields(val interface{}) {
	if err := j.validateSetAppendRepeatedFieldsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"appendRepeatedFields",
		val,
	)
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference)SetInternalValue(val *GoogleChronicleParserLowCodeFieldExtractors) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference)SetLogFormat(val *string) {
	if err := j.validateSetLogFormatParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"logFormat",
		val,
	)
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference)SetTerraformResource(val cdktf.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (g *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		g,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := g.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		g,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
	if err := g.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		g,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := g.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		g,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := g.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		g,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := g.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		g,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := g.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		g,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := g.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		g,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := g.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		g,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := g.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		g,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) InterpolationAsList() cdktf.IResolvable {
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		g,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) InterpolationForAttribute(property *string) cdktf.IResolvable {
	if err := g.validateInterpolationForAttributeParameters(property); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		g,
		"interpolationForAttribute",
		[]interface{}{property},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) PutExtractors(value interface{}) {
	if err := g.validatePutExtractorsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putExtractors",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) PutPreprocessConfig(value *GoogleChronicleParserLowCodeFieldExtractorsPreprocessConfig) {
	if err := g.validatePutPreprocessConfigParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putPreprocessConfig",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) ResetAppendRepeatedFields() {
	_jsii_.InvokeVoid(
		g,
		"resetAppendRepeatedFields",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) ResetExtractors() {
	_jsii_.InvokeVoid(
		g,
		"resetExtractors",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) ResetLogFormat() {
	_jsii_.InvokeVoid(
		g,
		"resetLogFormat",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) ResetPreprocessConfig() {
	_jsii_.InvokeVoid(
		g,
		"resetPreprocessConfig",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) Resolve(_context cdktf.IResolveContext) interface{} {
	if err := g.validateResolveParameters(_context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		g,
		"resolve",
		[]interface{}{_context},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleChronicleParserLowCodeFieldExtractorsOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		g,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

