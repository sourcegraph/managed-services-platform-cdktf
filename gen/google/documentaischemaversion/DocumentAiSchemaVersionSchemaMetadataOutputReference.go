package documentaischemaversion

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google/jsii"

	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google/documentaischemaversion/internal"
)

type DocumentAiSchemaVersionSchemaMetadataOutputReference interface {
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
	DocumentAllowMultipleLabels() interface{}
	SetDocumentAllowMultipleLabels(val interface{})
	DocumentAllowMultipleLabelsInput() interface{}
	DocumentSplitter() interface{}
	SetDocumentSplitter(val interface{})
	DocumentSplitterInput() interface{}
	// Experimental.
	Fqn() *string
	InternalValue() *DocumentAiSchemaVersionSchemaMetadata
	SetInternalValue(val *DocumentAiSchemaVersionSchemaMetadata)
	PrefixedNamingOnProperties() interface{}
	SetPrefixedNamingOnProperties(val interface{})
	PrefixedNamingOnPropertiesInput() interface{}
	SkipNamingValidation() interface{}
	SetSkipNamingValidation(val interface{})
	SkipNamingValidationInput() interface{}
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
	ResetDocumentAllowMultipleLabels()
	ResetDocumentSplitter()
	ResetPrefixedNamingOnProperties()
	ResetSkipNamingValidation()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(_context cdktf.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for DocumentAiSchemaVersionSchemaMetadataOutputReference
type jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference struct {
	internal.Type__cdktfComplexObject
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) DocumentAllowMultipleLabels() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"documentAllowMultipleLabels",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) DocumentAllowMultipleLabelsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"documentAllowMultipleLabelsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) DocumentSplitter() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"documentSplitter",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) DocumentSplitterInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"documentSplitterInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) InternalValue() *DocumentAiSchemaVersionSchemaMetadata {
	var returns *DocumentAiSchemaVersionSchemaMetadata
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) PrefixedNamingOnProperties() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"prefixedNamingOnProperties",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) PrefixedNamingOnPropertiesInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"prefixedNamingOnPropertiesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) SkipNamingValidation() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"skipNamingValidation",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) SkipNamingValidationInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"skipNamingValidationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) TerraformResource() cdktf.IInterpolatingParent {
	var returns cdktf.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewDocumentAiSchemaVersionSchemaMetadataOutputReference(terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) DocumentAiSchemaVersionSchemaMetadataOutputReference {
	_init_.Initialize()

	if err := validateNewDocumentAiSchemaVersionSchemaMetadataOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference{}

	_jsii_.Create(
		"@cdktf/provider-google.documentAiSchemaVersion.DocumentAiSchemaVersionSchemaMetadataOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewDocumentAiSchemaVersionSchemaMetadataOutputReference_Override(d DocumentAiSchemaVersionSchemaMetadataOutputReference, terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google.documentAiSchemaVersion.DocumentAiSchemaVersionSchemaMetadataOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		d,
	)
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference)SetDocumentAllowMultipleLabels(val interface{}) {
	if err := j.validateSetDocumentAllowMultipleLabelsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"documentAllowMultipleLabels",
		val,
	)
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference)SetDocumentSplitter(val interface{}) {
	if err := j.validateSetDocumentSplitterParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"documentSplitter",
		val,
	)
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference)SetInternalValue(val *DocumentAiSchemaVersionSchemaMetadata) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference)SetPrefixedNamingOnProperties(val interface{}) {
	if err := j.validateSetPrefixedNamingOnPropertiesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"prefixedNamingOnProperties",
		val,
	)
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference)SetSkipNamingValidation(val interface{}) {
	if err := j.validateSetSkipNamingValidationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"skipNamingValidation",
		val,
	)
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference)SetTerraformResource(val cdktf.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (d *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := d.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		d,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
	if err := d.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		d,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := d.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		d,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := d.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		d,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := d.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		d,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := d.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		d,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := d.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		d,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := d.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		d,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := d.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		d,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) InterpolationAsList() cdktf.IResolvable {
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) InterpolationForAttribute(property *string) cdktf.IResolvable {
	if err := d.validateInterpolationForAttributeParameters(property); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationForAttribute",
		[]interface{}{property},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) ResetDocumentAllowMultipleLabels() {
	_jsii_.InvokeVoid(
		d,
		"resetDocumentAllowMultipleLabels",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) ResetDocumentSplitter() {
	_jsii_.InvokeVoid(
		d,
		"resetDocumentSplitter",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) ResetPrefixedNamingOnProperties() {
	_jsii_.InvokeVoid(
		d,
		"resetPrefixedNamingOnProperties",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) ResetSkipNamingValidation() {
	_jsii_.InvokeVoid(
		d,
		"resetSkipNamingValidation",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) Resolve(_context cdktf.IResolveContext) interface{} {
	if err := d.validateResolveParameters(_context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		d,
		"resolve",
		[]interface{}{_context},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DocumentAiSchemaVersionSchemaMetadataOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

