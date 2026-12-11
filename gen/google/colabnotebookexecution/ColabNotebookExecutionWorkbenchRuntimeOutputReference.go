package colabnotebookexecution

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google/jsii"

	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google/colabnotebookexecution/internal"
)

type ColabNotebookExecutionWorkbenchRuntimeOutputReference interface {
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
	CustomContainerImage() ColabNotebookExecutionWorkbenchRuntimeCustomContainerImageOutputReference
	CustomContainerImageInput() *ColabNotebookExecutionWorkbenchRuntimeCustomContainerImage
	// Experimental.
	Fqn() *string
	InternalValue() *ColabNotebookExecutionWorkbenchRuntime
	SetInternalValue(val *ColabNotebookExecutionWorkbenchRuntime)
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktf.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktf.IInterpolatingParent)
	VmImage() ColabNotebookExecutionWorkbenchRuntimeVmImageOutputReference
	VmImageInput() *ColabNotebookExecutionWorkbenchRuntimeVmImage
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
	PutCustomContainerImage(value *ColabNotebookExecutionWorkbenchRuntimeCustomContainerImage)
	PutVmImage(value *ColabNotebookExecutionWorkbenchRuntimeVmImage)
	ResetCustomContainerImage()
	ResetVmImage()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(_context cdktf.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for ColabNotebookExecutionWorkbenchRuntimeOutputReference
type jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference struct {
	internal.Type__cdktfComplexObject
}

func (j *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) CustomContainerImage() ColabNotebookExecutionWorkbenchRuntimeCustomContainerImageOutputReference {
	var returns ColabNotebookExecutionWorkbenchRuntimeCustomContainerImageOutputReference
	_jsii_.Get(
		j,
		"customContainerImage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) CustomContainerImageInput() *ColabNotebookExecutionWorkbenchRuntimeCustomContainerImage {
	var returns *ColabNotebookExecutionWorkbenchRuntimeCustomContainerImage
	_jsii_.Get(
		j,
		"customContainerImageInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) InternalValue() *ColabNotebookExecutionWorkbenchRuntime {
	var returns *ColabNotebookExecutionWorkbenchRuntime
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) TerraformResource() cdktf.IInterpolatingParent {
	var returns cdktf.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) VmImage() ColabNotebookExecutionWorkbenchRuntimeVmImageOutputReference {
	var returns ColabNotebookExecutionWorkbenchRuntimeVmImageOutputReference
	_jsii_.Get(
		j,
		"vmImage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) VmImageInput() *ColabNotebookExecutionWorkbenchRuntimeVmImage {
	var returns *ColabNotebookExecutionWorkbenchRuntimeVmImage
	_jsii_.Get(
		j,
		"vmImageInput",
		&returns,
	)
	return returns
}


func NewColabNotebookExecutionWorkbenchRuntimeOutputReference(terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) ColabNotebookExecutionWorkbenchRuntimeOutputReference {
	_init_.Initialize()

	if err := validateNewColabNotebookExecutionWorkbenchRuntimeOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference{}

	_jsii_.Create(
		"@cdktf/provider-google.colabNotebookExecution.ColabNotebookExecutionWorkbenchRuntimeOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewColabNotebookExecutionWorkbenchRuntimeOutputReference_Override(c ColabNotebookExecutionWorkbenchRuntimeOutputReference, terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google.colabNotebookExecution.ColabNotebookExecutionWorkbenchRuntimeOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		c,
	)
}

func (j *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference)SetInternalValue(val *ColabNotebookExecutionWorkbenchRuntime) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference)SetTerraformResource(val cdktf.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (c *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (c *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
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

func (c *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (c *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (c *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (c *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (c *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (c *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (c *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (c *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) InterpolationAsList() cdktf.IResolvable {
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		c,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) InterpolationForAttribute(property *string) cdktf.IResolvable {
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

func (c *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) PutCustomContainerImage(value *ColabNotebookExecutionWorkbenchRuntimeCustomContainerImage) {
	if err := c.validatePutCustomContainerImageParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"putCustomContainerImage",
		[]interface{}{value},
	)
}

func (c *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) PutVmImage(value *ColabNotebookExecutionWorkbenchRuntimeVmImage) {
	if err := c.validatePutVmImageParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"putVmImage",
		[]interface{}{value},
	)
}

func (c *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) ResetCustomContainerImage() {
	_jsii_.InvokeVoid(
		c,
		"resetCustomContainerImage",
		nil, // no parameters
	)
}

func (c *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) ResetVmImage() {
	_jsii_.InvokeVoid(
		c,
		"resetVmImage",
		nil, // no parameters
	)
}

func (c *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) Resolve(_context cdktf.IResolveContext) interface{} {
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

func (c *jsiiProxy_ColabNotebookExecutionWorkbenchRuntimeOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

