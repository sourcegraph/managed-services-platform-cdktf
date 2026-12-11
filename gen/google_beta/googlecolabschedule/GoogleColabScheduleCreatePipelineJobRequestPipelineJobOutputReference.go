package googlecolabschedule

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google_beta/jsii"

	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google_beta/googlecolabschedule/internal"
)

type GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference interface {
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
	CreateTime() *string
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	DisplayName() *string
	SetDisplayName(val *string)
	DisplayNameInput() *string
	EncryptionSpec() GoogleColabScheduleCreatePipelineJobRequestPipelineJobEncryptionSpecOutputReference
	EncryptionSpecInput() *GoogleColabScheduleCreatePipelineJobRequestPipelineJobEncryptionSpec
	EndTime() *string
	// Experimental.
	Fqn() *string
	InternalValue() *GoogleColabScheduleCreatePipelineJobRequestPipelineJob
	SetInternalValue(val *GoogleColabScheduleCreatePipelineJobRequestPipelineJob)
	Labels() *map[string]*string
	SetLabels(val *map[string]*string)
	LabelsInput() *map[string]*string
	Name() *string
	Network() *string
	SetNetwork(val *string)
	NetworkInput() *string
	PipelineSpec() *string
	SetPipelineSpec(val *string)
	PipelineSpecInput() *string
	PreflightValidations() interface{}
	SetPreflightValidations(val interface{})
	PreflightValidationsInput() interface{}
	PscInterfaceConfig() GoogleColabScheduleCreatePipelineJobRequestPipelineJobPscInterfaceConfigOutputReference
	PscInterfaceConfigInput() *GoogleColabScheduleCreatePipelineJobRequestPipelineJobPscInterfaceConfig
	ReservedIpRanges() *[]*string
	SetReservedIpRanges(val *[]*string)
	ReservedIpRangesInput() *[]*string
	RuntimeConfig() GoogleColabScheduleCreatePipelineJobRequestPipelineJobRuntimeConfigOutputReference
	RuntimeConfigInput() *GoogleColabScheduleCreatePipelineJobRequestPipelineJobRuntimeConfig
	ScheduleName() *string
	ServiceAccount() *string
	SetServiceAccount(val *string)
	ServiceAccountInput() *string
	StartTime() *string
	State() *string
	TemplateMetadata() GoogleColabScheduleCreatePipelineJobRequestPipelineJobTemplateMetadataList
	TemplateUri() *string
	SetTemplateUri(val *string)
	TemplateUriInput() *string
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktf.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktf.IInterpolatingParent)
	UpdateTime() *string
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
	PutEncryptionSpec(value *GoogleColabScheduleCreatePipelineJobRequestPipelineJobEncryptionSpec)
	PutPscInterfaceConfig(value *GoogleColabScheduleCreatePipelineJobRequestPipelineJobPscInterfaceConfig)
	PutRuntimeConfig(value *GoogleColabScheduleCreatePipelineJobRequestPipelineJobRuntimeConfig)
	ResetDisplayName()
	ResetEncryptionSpec()
	ResetLabels()
	ResetNetwork()
	ResetPipelineSpec()
	ResetPreflightValidations()
	ResetPscInterfaceConfig()
	ResetReservedIpRanges()
	ResetRuntimeConfig()
	ResetServiceAccount()
	ResetTemplateUri()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(_context cdktf.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference
type jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference struct {
	internal.Type__cdktfComplexObject
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) CreateTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"createTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) DisplayName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"displayName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) DisplayNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"displayNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) EncryptionSpec() GoogleColabScheduleCreatePipelineJobRequestPipelineJobEncryptionSpecOutputReference {
	var returns GoogleColabScheduleCreatePipelineJobRequestPipelineJobEncryptionSpecOutputReference
	_jsii_.Get(
		j,
		"encryptionSpec",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) EncryptionSpecInput() *GoogleColabScheduleCreatePipelineJobRequestPipelineJobEncryptionSpec {
	var returns *GoogleColabScheduleCreatePipelineJobRequestPipelineJobEncryptionSpec
	_jsii_.Get(
		j,
		"encryptionSpecInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) EndTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"endTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) InternalValue() *GoogleColabScheduleCreatePipelineJobRequestPipelineJob {
	var returns *GoogleColabScheduleCreatePipelineJobRequestPipelineJob
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) Labels() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"labels",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) LabelsInput() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"labelsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) Network() *string {
	var returns *string
	_jsii_.Get(
		j,
		"network",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) NetworkInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"networkInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) PipelineSpec() *string {
	var returns *string
	_jsii_.Get(
		j,
		"pipelineSpec",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) PipelineSpecInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"pipelineSpecInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) PreflightValidations() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"preflightValidations",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) PreflightValidationsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"preflightValidationsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) PscInterfaceConfig() GoogleColabScheduleCreatePipelineJobRequestPipelineJobPscInterfaceConfigOutputReference {
	var returns GoogleColabScheduleCreatePipelineJobRequestPipelineJobPscInterfaceConfigOutputReference
	_jsii_.Get(
		j,
		"pscInterfaceConfig",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) PscInterfaceConfigInput() *GoogleColabScheduleCreatePipelineJobRequestPipelineJobPscInterfaceConfig {
	var returns *GoogleColabScheduleCreatePipelineJobRequestPipelineJobPscInterfaceConfig
	_jsii_.Get(
		j,
		"pscInterfaceConfigInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) ReservedIpRanges() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"reservedIpRanges",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) ReservedIpRangesInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"reservedIpRangesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) RuntimeConfig() GoogleColabScheduleCreatePipelineJobRequestPipelineJobRuntimeConfigOutputReference {
	var returns GoogleColabScheduleCreatePipelineJobRequestPipelineJobRuntimeConfigOutputReference
	_jsii_.Get(
		j,
		"runtimeConfig",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) RuntimeConfigInput() *GoogleColabScheduleCreatePipelineJobRequestPipelineJobRuntimeConfig {
	var returns *GoogleColabScheduleCreatePipelineJobRequestPipelineJobRuntimeConfig
	_jsii_.Get(
		j,
		"runtimeConfigInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) ScheduleName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"scheduleName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) ServiceAccount() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceAccount",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) ServiceAccountInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceAccountInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) StartTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"startTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) State() *string {
	var returns *string
	_jsii_.Get(
		j,
		"state",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) TemplateMetadata() GoogleColabScheduleCreatePipelineJobRequestPipelineJobTemplateMetadataList {
	var returns GoogleColabScheduleCreatePipelineJobRequestPipelineJobTemplateMetadataList
	_jsii_.Get(
		j,
		"templateMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) TemplateUri() *string {
	var returns *string
	_jsii_.Get(
		j,
		"templateUri",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) TemplateUriInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"templateUriInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) TerraformResource() cdktf.IInterpolatingParent {
	var returns cdktf.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) UpdateTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"updateTime",
		&returns,
	)
	return returns
}


func NewGoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference(terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference {
	_init_.Initialize()

	if err := validateNewGoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference{}

	_jsii_.Create(
		"@cdktf/provider-google_beta.googleColabSchedule.GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewGoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference_Override(g GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference, terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google_beta.googleColabSchedule.GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		g,
	)
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference)SetDisplayName(val *string) {
	if err := j.validateSetDisplayNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"displayName",
		val,
	)
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference)SetInternalValue(val *GoogleColabScheduleCreatePipelineJobRequestPipelineJob) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference)SetLabels(val *map[string]*string) {
	if err := j.validateSetLabelsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"labels",
		val,
	)
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference)SetNetwork(val *string) {
	if err := j.validateSetNetworkParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"network",
		val,
	)
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference)SetPipelineSpec(val *string) {
	if err := j.validateSetPipelineSpecParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"pipelineSpec",
		val,
	)
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference)SetPreflightValidations(val interface{}) {
	if err := j.validateSetPreflightValidationsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"preflightValidations",
		val,
	)
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference)SetReservedIpRanges(val *[]*string) {
	if err := j.validateSetReservedIpRangesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"reservedIpRanges",
		val,
	)
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference)SetServiceAccount(val *string) {
	if err := j.validateSetServiceAccountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"serviceAccount",
		val,
	)
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference)SetTemplateUri(val *string) {
	if err := j.validateSetTemplateUriParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"templateUri",
		val,
	)
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference)SetTerraformResource(val cdktf.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		g,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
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

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) InterpolationAsList() cdktf.IResolvable {
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		g,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) InterpolationForAttribute(property *string) cdktf.IResolvable {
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

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) PutEncryptionSpec(value *GoogleColabScheduleCreatePipelineJobRequestPipelineJobEncryptionSpec) {
	if err := g.validatePutEncryptionSpecParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putEncryptionSpec",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) PutPscInterfaceConfig(value *GoogleColabScheduleCreatePipelineJobRequestPipelineJobPscInterfaceConfig) {
	if err := g.validatePutPscInterfaceConfigParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putPscInterfaceConfig",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) PutRuntimeConfig(value *GoogleColabScheduleCreatePipelineJobRequestPipelineJobRuntimeConfig) {
	if err := g.validatePutRuntimeConfigParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putRuntimeConfig",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) ResetDisplayName() {
	_jsii_.InvokeVoid(
		g,
		"resetDisplayName",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) ResetEncryptionSpec() {
	_jsii_.InvokeVoid(
		g,
		"resetEncryptionSpec",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) ResetLabels() {
	_jsii_.InvokeVoid(
		g,
		"resetLabels",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) ResetNetwork() {
	_jsii_.InvokeVoid(
		g,
		"resetNetwork",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) ResetPipelineSpec() {
	_jsii_.InvokeVoid(
		g,
		"resetPipelineSpec",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) ResetPreflightValidations() {
	_jsii_.InvokeVoid(
		g,
		"resetPreflightValidations",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) ResetPscInterfaceConfig() {
	_jsii_.InvokeVoid(
		g,
		"resetPscInterfaceConfig",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) ResetReservedIpRanges() {
	_jsii_.InvokeVoid(
		g,
		"resetReservedIpRanges",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) ResetRuntimeConfig() {
	_jsii_.InvokeVoid(
		g,
		"resetRuntimeConfig",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) ResetServiceAccount() {
	_jsii_.InvokeVoid(
		g,
		"resetServiceAccount",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) ResetTemplateUri() {
	_jsii_.InvokeVoid(
		g,
		"resetTemplateUri",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) Resolve(_context cdktf.IResolveContext) interface{} {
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

func (g *jsiiProxy_GoogleColabScheduleCreatePipelineJobRequestPipelineJobOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		g,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

