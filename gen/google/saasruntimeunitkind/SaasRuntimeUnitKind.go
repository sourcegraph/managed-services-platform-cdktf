package saasruntimeunitkind

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google/saasruntimeunitkind/internal"
)

// Represents a {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_unit_kind google_saas_runtime_unit_kind}.
type SaasRuntimeUnitKind interface {
	cdktf.TerraformResource
	Annotations() *map[string]*string
	SetAnnotations(val *map[string]*string)
	AnnotationsInput() *map[string]*string
	ApplicationTemplateComponent() SaasRuntimeUnitKindApplicationTemplateComponentOutputReference
	ApplicationTemplateComponentInput() *SaasRuntimeUnitKindApplicationTemplateComponent
	AppParams() SaasRuntimeUnitKindAppParamsOutputReference
	AppParamsInput() *SaasRuntimeUnitKindAppParams
	// Experimental.
	CdktfStack() cdktf.TerraformStack
	// Experimental.
	Connection() interface{}
	// Experimental.
	SetConnection(val interface{})
	// Experimental.
	ConstructNodeMetadata() *map[string]interface{}
	// Experimental.
	Count() interface{}
	// Experimental.
	SetCount(val interface{})
	CreateTime() *string
	DefaultRelease() *string
	SetDefaultRelease(val *string)
	DefaultReleaseInput() *string
	DeletionPolicy() *string
	SetDeletionPolicy(val *string)
	DeletionPolicyInput() *string
	Dependencies() SaasRuntimeUnitKindDependenciesList
	DependenciesInput() interface{}
	// Experimental.
	DependsOn() *[]*string
	// Experimental.
	SetDependsOn(val *[]*string)
	EffectiveAnnotations() cdktf.StringMap
	EffectiveLabels() cdktf.StringMap
	Etag() *string
	// Experimental.
	ForEach() cdktf.ITerraformIterator
	// Experimental.
	SetForEach(val cdktf.ITerraformIterator)
	// Experimental.
	Fqn() *string
	// Experimental.
	FriendlyUniqueId() *string
	Id() *string
	SetId(val *string)
	IdInput() *string
	InputVariableMappings() SaasRuntimeUnitKindInputVariableMappingsList
	InputVariableMappingsInput() interface{}
	Labels() *map[string]*string
	SetLabels(val *map[string]*string)
	LabelsInput() *map[string]*string
	// Experimental.
	Lifecycle() *cdktf.TerraformResourceLifecycle
	// Experimental.
	SetLifecycle(val *cdktf.TerraformResourceLifecycle)
	Location() *string
	SetLocation(val *string)
	LocationInput() *string
	Name() *string
	// The tree node.
	Node() constructs.Node
	OutputVariableMappings() SaasRuntimeUnitKindOutputVariableMappingsList
	OutputVariableMappingsInput() interface{}
	Project() *string
	SetProject(val *string)
	ProjectInput() *string
	// Experimental.
	Provider() cdktf.TerraformProvider
	// Experimental.
	SetProvider(val cdktf.TerraformProvider)
	// Experimental.
	Provisioners() *[]interface{}
	// Experimental.
	SetProvisioners(val *[]interface{})
	// Experimental.
	RawOverrides() interface{}
	Saas() *string
	SetSaas(val *string)
	SaasInput() *string
	// Experimental.
	TerraformGeneratorMetadata() *cdktf.TerraformProviderGeneratorMetadata
	TerraformLabels() cdktf.StringMap
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	Timeouts() SaasRuntimeUnitKindTimeoutsOutputReference
	TimeoutsInput() interface{}
	Uid() *string
	UnitKindId() *string
	SetUnitKindId(val *string)
	UnitKindIdInput() *string
	UpdateTime() *string
	// Adds a user defined moveTarget string to this resource to be later used in .moveTo(moveTarget) to resolve the location of the move.
	// Experimental.
	AddMoveTarget(moveTarget *string)
	// Experimental.
	AddOverride(path *string, value interface{})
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
	HasResourceMove() interface{}
	// Experimental.
	ImportFrom(id *string, provider cdktf.TerraformProvider)
	// Experimental.
	InterpolationForAttribute(terraformAttribute *string) cdktf.IResolvable
	// Move the resource corresponding to "id" to this resource.
	//
	// Note that the resource being moved from must be marked as moved using it's instance function.
	// Experimental.
	MoveFromId(id *string)
	// Moves this resource to the target resource given by moveTarget.
	// Experimental.
	MoveTo(moveTarget *string, index interface{})
	// Moves this resource to the resource corresponding to "id".
	// Experimental.
	MoveToId(id *string)
	// Overrides the auto-generated logical ID with a specific ID.
	// Experimental.
	OverrideLogicalId(newLogicalId *string)
	PutApplicationTemplateComponent(value *SaasRuntimeUnitKindApplicationTemplateComponent)
	PutAppParams(value *SaasRuntimeUnitKindAppParams)
	PutDependencies(value interface{})
	PutInputVariableMappings(value interface{})
	PutOutputVariableMappings(value interface{})
	PutTimeouts(value *SaasRuntimeUnitKindTimeouts)
	ResetAnnotations()
	ResetApplicationTemplateComponent()
	ResetAppParams()
	ResetDefaultRelease()
	ResetDeletionPolicy()
	ResetDependencies()
	ResetId()
	ResetInputVariableMappings()
	ResetLabels()
	ResetOutputVariableMappings()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetProject()
	ResetTimeouts()
	SynthesizeAttributes() *map[string]interface{}
	SynthesizeHclAttributes() *map[string]interface{}
	// Experimental.
	ToHclTerraform() interface{}
	// Experimental.
	ToMetadata() interface{}
	// Returns a string representation of this construct.
	ToString() *string
	// Adds this resource to the terraform JSON output.
	// Experimental.
	ToTerraform() interface{}
}

// The jsii proxy struct for SaasRuntimeUnitKind
type jsiiProxy_SaasRuntimeUnitKind struct {
	internal.Type__cdktfTerraformResource
}

func (j *jsiiProxy_SaasRuntimeUnitKind) Annotations() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"annotations",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) AnnotationsInput() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"annotationsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) ApplicationTemplateComponent() SaasRuntimeUnitKindApplicationTemplateComponentOutputReference {
	var returns SaasRuntimeUnitKindApplicationTemplateComponentOutputReference
	_jsii_.Get(
		j,
		"applicationTemplateComponent",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) ApplicationTemplateComponentInput() *SaasRuntimeUnitKindApplicationTemplateComponent {
	var returns *SaasRuntimeUnitKindApplicationTemplateComponent
	_jsii_.Get(
		j,
		"applicationTemplateComponentInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) AppParams() SaasRuntimeUnitKindAppParamsOutputReference {
	var returns SaasRuntimeUnitKindAppParamsOutputReference
	_jsii_.Get(
		j,
		"appParams",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) AppParamsInput() *SaasRuntimeUnitKindAppParams {
	var returns *SaasRuntimeUnitKindAppParams
	_jsii_.Get(
		j,
		"appParamsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) CdktfStack() cdktf.TerraformStack {
	var returns cdktf.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) Connection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) CreateTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"createTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) DefaultRelease() *string {
	var returns *string
	_jsii_.Get(
		j,
		"defaultRelease",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) DefaultReleaseInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"defaultReleaseInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) DeletionPolicy() *string {
	var returns *string
	_jsii_.Get(
		j,
		"deletionPolicy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) DeletionPolicyInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"deletionPolicyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) Dependencies() SaasRuntimeUnitKindDependenciesList {
	var returns SaasRuntimeUnitKindDependenciesList
	_jsii_.Get(
		j,
		"dependencies",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) DependenciesInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"dependenciesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) EffectiveAnnotations() cdktf.StringMap {
	var returns cdktf.StringMap
	_jsii_.Get(
		j,
		"effectiveAnnotations",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) EffectiveLabels() cdktf.StringMap {
	var returns cdktf.StringMap
	_jsii_.Get(
		j,
		"effectiveLabels",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) Etag() *string {
	var returns *string
	_jsii_.Get(
		j,
		"etag",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) ForEach() cdktf.ITerraformIterator {
	var returns cdktf.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) IdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"idInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) InputVariableMappings() SaasRuntimeUnitKindInputVariableMappingsList {
	var returns SaasRuntimeUnitKindInputVariableMappingsList
	_jsii_.Get(
		j,
		"inputVariableMappings",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) InputVariableMappingsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"inputVariableMappingsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) Labels() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"labels",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) LabelsInput() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"labelsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) Lifecycle() *cdktf.TerraformResourceLifecycle {
	var returns *cdktf.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) Location() *string {
	var returns *string
	_jsii_.Get(
		j,
		"location",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) LocationInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"locationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) OutputVariableMappings() SaasRuntimeUnitKindOutputVariableMappingsList {
	var returns SaasRuntimeUnitKindOutputVariableMappingsList
	_jsii_.Get(
		j,
		"outputVariableMappings",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) OutputVariableMappingsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"outputVariableMappingsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) Project() *string {
	var returns *string
	_jsii_.Get(
		j,
		"project",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) ProjectInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"projectInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) Provider() cdktf.TerraformProvider {
	var returns cdktf.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) Provisioners() *[]interface{} {
	var returns *[]interface{}
	_jsii_.Get(
		j,
		"provisioners",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) Saas() *string {
	var returns *string
	_jsii_.Get(
		j,
		"saas",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) SaasInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"saasInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) TerraformGeneratorMetadata() *cdktf.TerraformProviderGeneratorMetadata {
	var returns *cdktf.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) TerraformLabels() cdktf.StringMap {
	var returns cdktf.StringMap
	_jsii_.Get(
		j,
		"terraformLabels",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) Timeouts() SaasRuntimeUnitKindTimeoutsOutputReference {
	var returns SaasRuntimeUnitKindTimeoutsOutputReference
	_jsii_.Get(
		j,
		"timeouts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) TimeoutsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"timeoutsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) Uid() *string {
	var returns *string
	_jsii_.Get(
		j,
		"uid",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) UnitKindId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"unitKindId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) UnitKindIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"unitKindIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_SaasRuntimeUnitKind) UpdateTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"updateTime",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_unit_kind google_saas_runtime_unit_kind} Resource.
func NewSaasRuntimeUnitKind(scope constructs.Construct, id *string, config *SaasRuntimeUnitKindConfig) SaasRuntimeUnitKind {
	_init_.Initialize()

	if err := validateNewSaasRuntimeUnitKindParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_SaasRuntimeUnitKind{}

	_jsii_.Create(
		"@cdktf/provider-google.saasRuntimeUnitKind.SaasRuntimeUnitKind",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_unit_kind google_saas_runtime_unit_kind} Resource.
func NewSaasRuntimeUnitKind_Override(s SaasRuntimeUnitKind, scope constructs.Construct, id *string, config *SaasRuntimeUnitKindConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google.saasRuntimeUnitKind.SaasRuntimeUnitKind",
		[]interface{}{scope, id, config},
		s,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKind)SetAnnotations(val *map[string]*string) {
	if err := j.validateSetAnnotationsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"annotations",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKind)SetConnection(val interface{}) {
	if err := j.validateSetConnectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"connection",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKind)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKind)SetDefaultRelease(val *string) {
	if err := j.validateSetDefaultReleaseParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"defaultRelease",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKind)SetDeletionPolicy(val *string) {
	if err := j.validateSetDeletionPolicyParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"deletionPolicy",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKind)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKind)SetForEach(val cdktf.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKind)SetId(val *string) {
	if err := j.validateSetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"id",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKind)SetLabels(val *map[string]*string) {
	if err := j.validateSetLabelsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"labels",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKind)SetLifecycle(val *cdktf.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKind)SetLocation(val *string) {
	if err := j.validateSetLocationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"location",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKind)SetProject(val *string) {
	if err := j.validateSetProjectParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"project",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKind)SetProvider(val cdktf.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKind)SetProvisioners(val *[]interface{}) {
	if err := j.validateSetProvisionersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"provisioners",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKind)SetSaas(val *string) {
	if err := j.validateSetSaasParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"saas",
		val,
	)
}

func (j *jsiiProxy_SaasRuntimeUnitKind)SetUnitKindId(val *string) {
	if err := j.validateSetUnitKindIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"unitKindId",
		val,
	)
}

// Generates CDKTF code for importing a SaasRuntimeUnitKind resource upon running "cdktf plan <stack-name>".
func SaasRuntimeUnitKind_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktf.TerraformProvider) cdktf.ImportableResource {
	_init_.Initialize()

	if err := validateSaasRuntimeUnitKind_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktf.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktf/provider-google.saasRuntimeUnitKind.SaasRuntimeUnitKind",
		"generateConfigForImport",
		[]interface{}{scope, importToId, importFromId, provider},
		&returns,
	)

	return returns
}

// Checks if `x` is a construct.
//
// Use this method instead of `instanceof` to properly detect `Construct`
// instances, even when the construct library is symlinked.
//
// Explanation: in JavaScript, multiple copies of the `constructs` library on
// disk are seen as independent, completely different libraries. As a
// consequence, the class `Construct` in each copy of the `constructs` library
// is seen as a different class, and an instance of one class will not test as
// `instanceof` the other class. `npm install` will not create installations
// like this, but users may manually symlink construct libraries together or
// use a monorepo tool: in those cases, multiple copies of the `constructs`
// library can be accidentally installed, and `instanceof` will behave
// unpredictably. It is safest to avoid using `instanceof`, and using
// this type-testing method instead.
//
// Returns: true if `x` is an object created from a class which extends `Construct`.
func SaasRuntimeUnitKind_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateSaasRuntimeUnitKind_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google.saasRuntimeUnitKind.SaasRuntimeUnitKind",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func SaasRuntimeUnitKind_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateSaasRuntimeUnitKind_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google.saasRuntimeUnitKind.SaasRuntimeUnitKind",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func SaasRuntimeUnitKind_IsTerraformResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateSaasRuntimeUnitKind_IsTerraformResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google.saasRuntimeUnitKind.SaasRuntimeUnitKind",
		"isTerraformResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func SaasRuntimeUnitKind_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktf/provider-google.saasRuntimeUnitKind.SaasRuntimeUnitKind",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKind) AddMoveTarget(moveTarget *string) {
	if err := s.validateAddMoveTargetParameters(moveTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"addMoveTarget",
		[]interface{}{moveTarget},
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) AddOverride(path *string, value interface{}) {
	if err := s.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (s *jsiiProxy_SaasRuntimeUnitKind) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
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

func (s *jsiiProxy_SaasRuntimeUnitKind) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (s *jsiiProxy_SaasRuntimeUnitKind) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (s *jsiiProxy_SaasRuntimeUnitKind) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (s *jsiiProxy_SaasRuntimeUnitKind) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (s *jsiiProxy_SaasRuntimeUnitKind) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (s *jsiiProxy_SaasRuntimeUnitKind) GetStringAttribute(terraformAttribute *string) *string {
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

func (s *jsiiProxy_SaasRuntimeUnitKind) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (s *jsiiProxy_SaasRuntimeUnitKind) HasResourceMove() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		s,
		"hasResourceMove",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKind) ImportFrom(id *string, provider cdktf.TerraformProvider) {
	if err := s.validateImportFromParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"importFrom",
		[]interface{}{id, provider},
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) InterpolationForAttribute(terraformAttribute *string) cdktf.IResolvable {
	if err := s.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		s,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKind) MoveFromId(id *string) {
	if err := s.validateMoveFromIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"moveFromId",
		[]interface{}{id},
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) MoveTo(moveTarget *string, index interface{}) {
	if err := s.validateMoveToParameters(moveTarget, index); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"moveTo",
		[]interface{}{moveTarget, index},
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) MoveToId(id *string) {
	if err := s.validateMoveToIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"moveToId",
		[]interface{}{id},
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) OverrideLogicalId(newLogicalId *string) {
	if err := s.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) PutApplicationTemplateComponent(value *SaasRuntimeUnitKindApplicationTemplateComponent) {
	if err := s.validatePutApplicationTemplateComponentParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"putApplicationTemplateComponent",
		[]interface{}{value},
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) PutAppParams(value *SaasRuntimeUnitKindAppParams) {
	if err := s.validatePutAppParamsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"putAppParams",
		[]interface{}{value},
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) PutDependencies(value interface{}) {
	if err := s.validatePutDependenciesParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"putDependencies",
		[]interface{}{value},
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) PutInputVariableMappings(value interface{}) {
	if err := s.validatePutInputVariableMappingsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"putInputVariableMappings",
		[]interface{}{value},
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) PutOutputVariableMappings(value interface{}) {
	if err := s.validatePutOutputVariableMappingsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"putOutputVariableMappings",
		[]interface{}{value},
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) PutTimeouts(value *SaasRuntimeUnitKindTimeouts) {
	if err := s.validatePutTimeoutsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"putTimeouts",
		[]interface{}{value},
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) ResetAnnotations() {
	_jsii_.InvokeVoid(
		s,
		"resetAnnotations",
		nil, // no parameters
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) ResetApplicationTemplateComponent() {
	_jsii_.InvokeVoid(
		s,
		"resetApplicationTemplateComponent",
		nil, // no parameters
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) ResetAppParams() {
	_jsii_.InvokeVoid(
		s,
		"resetAppParams",
		nil, // no parameters
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) ResetDefaultRelease() {
	_jsii_.InvokeVoid(
		s,
		"resetDefaultRelease",
		nil, // no parameters
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) ResetDeletionPolicy() {
	_jsii_.InvokeVoid(
		s,
		"resetDeletionPolicy",
		nil, // no parameters
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) ResetDependencies() {
	_jsii_.InvokeVoid(
		s,
		"resetDependencies",
		nil, // no parameters
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) ResetId() {
	_jsii_.InvokeVoid(
		s,
		"resetId",
		nil, // no parameters
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) ResetInputVariableMappings() {
	_jsii_.InvokeVoid(
		s,
		"resetInputVariableMappings",
		nil, // no parameters
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) ResetLabels() {
	_jsii_.InvokeVoid(
		s,
		"resetLabels",
		nil, // no parameters
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) ResetOutputVariableMappings() {
	_jsii_.InvokeVoid(
		s,
		"resetOutputVariableMappings",
		nil, // no parameters
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		s,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) ResetProject() {
	_jsii_.InvokeVoid(
		s,
		"resetProject",
		nil, // no parameters
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) ResetTimeouts() {
	_jsii_.InvokeVoid(
		s,
		"resetTimeouts",
		nil, // no parameters
	)
}

func (s *jsiiProxy_SaasRuntimeUnitKind) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		s,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKind) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		s,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKind) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		s,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKind) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		s,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKind) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		s,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_SaasRuntimeUnitKind) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		s,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

