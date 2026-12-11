package dataplexmetadatafeed

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google/jsii"

	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google/dataplexmetadatafeed/internal"
)

type DataplexMetadataFeedFiltersOutputReference interface {
	cdktf.ComplexObject
	AspectTypes() *[]*string
	SetAspectTypes(val *[]*string)
	AspectTypesInput() *[]*string
	ChangeTypes() *[]*string
	SetChangeTypes(val *[]*string)
	ChangeTypesInput() *[]*string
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
	EntryTypes() *[]*string
	SetEntryTypes(val *[]*string)
	EntryTypesInput() *[]*string
	// Experimental.
	Fqn() *string
	InternalValue() *DataplexMetadataFeedFilters
	SetInternalValue(val *DataplexMetadataFeedFilters)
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
	ResetAspectTypes()
	ResetChangeTypes()
	ResetEntryTypes()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(_context cdktf.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for DataplexMetadataFeedFiltersOutputReference
type jsiiProxy_DataplexMetadataFeedFiltersOutputReference struct {
	internal.Type__cdktfComplexObject
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) AspectTypes() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"aspectTypes",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) AspectTypesInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"aspectTypesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) ChangeTypes() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"changeTypes",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) ChangeTypesInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"changeTypesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) EntryTypes() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"entryTypes",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) EntryTypesInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"entryTypesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) InternalValue() *DataplexMetadataFeedFilters {
	var returns *DataplexMetadataFeedFilters
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) TerraformResource() cdktf.IInterpolatingParent {
	var returns cdktf.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewDataplexMetadataFeedFiltersOutputReference(terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) DataplexMetadataFeedFiltersOutputReference {
	_init_.Initialize()

	if err := validateNewDataplexMetadataFeedFiltersOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_DataplexMetadataFeedFiltersOutputReference{}

	_jsii_.Create(
		"@cdktf/provider-google.dataplexMetadataFeed.DataplexMetadataFeedFiltersOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewDataplexMetadataFeedFiltersOutputReference_Override(d DataplexMetadataFeedFiltersOutputReference, terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google.dataplexMetadataFeed.DataplexMetadataFeedFiltersOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		d,
	)
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference)SetAspectTypes(val *[]*string) {
	if err := j.validateSetAspectTypesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"aspectTypes",
		val,
	)
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference)SetChangeTypes(val *[]*string) {
	if err := j.validateSetChangeTypesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"changeTypes",
		val,
	)
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference)SetEntryTypes(val *[]*string) {
	if err := j.validateSetEntryTypesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"entryTypes",
		val,
	)
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference)SetInternalValue(val *DataplexMetadataFeedFilters) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_DataplexMetadataFeedFiltersOutputReference)SetTerraformResource(val cdktf.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (d *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (d *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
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

func (d *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (d *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (d *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (d *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (d *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (d *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (d *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (d *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) InterpolationAsList() cdktf.IResolvable {
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) InterpolationForAttribute(property *string) cdktf.IResolvable {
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

func (d *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) ResetAspectTypes() {
	_jsii_.InvokeVoid(
		d,
		"resetAspectTypes",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) ResetChangeTypes() {
	_jsii_.InvokeVoid(
		d,
		"resetChangeTypes",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) ResetEntryTypes() {
	_jsii_.InvokeVoid(
		d,
		"resetEntryTypes",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) Resolve(_context cdktf.IResolveContext) interface{} {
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

func (d *jsiiProxy_DataplexMetadataFeedFiltersOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

