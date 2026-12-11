package designcenterapplication

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google/designcenterapplication/internal"
)

// Represents a {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application google_design_center_application}.
type DesignCenterApplication interface {
	cdktf.TerraformResource
	ApphubApplication() *string
	ApplicationId() *string
	SetApplicationId(val *string)
	ApplicationIdInput() *string
	AppParameters() DesignCenterApplicationAppParametersList
	AppParametersInput() interface{}
	Attributes() DesignCenterApplicationAttributesOutputReference
	AttributesInput() *DesignCenterApplicationAttributes
	// Experimental.
	CdktfStack() cdktf.TerraformStack
	ComponentParameters() DesignCenterApplicationComponentParametersList
	ComponentParametersInput() interface{}
	CompositeApplicationParameters() DesignCenterApplicationCompositeApplicationParametersOutputReference
	CompositeApplicationParametersInput() *DesignCenterApplicationCompositeApplicationParameters
	// Experimental.
	Connection() interface{}
	// Experimental.
	SetConnection(val interface{})
	ConnectionConfigs() DesignCenterApplicationConnectionConfigsList
	ConnectionConfigsInput() interface{}
	// Experimental.
	ConstructNodeMetadata() *map[string]interface{}
	// Experimental.
	Count() interface{}
	// Experimental.
	SetCount(val interface{})
	CreateTime() *string
	DeletionPolicy() *string
	SetDeletionPolicy(val *string)
	DeletionPolicyInput() *string
	// Experimental.
	DependsOn() *[]*string
	// Experimental.
	SetDependsOn(val *[]*string)
	DeploymentMetadata() DesignCenterApplicationDeploymentMetadataList
	DeploymentProject() *string
	SetDeploymentProject(val *string)
	DeploymentProjectInput() *string
	DeploymentRegion() *string
	SetDeploymentRegion(val *string)
	DeploymentRegionInput() *string
	DeploymentTarget() DesignCenterApplicationDeploymentTargetOutputReference
	DeploymentTargetInput() *DesignCenterApplicationDeploymentTarget
	Description() *string
	SetDescription(val *string)
	DescriptionInput() *string
	DisplayName() *string
	SetDisplayName(val *string)
	DisplayNameInput() *string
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
	RolesApisConfig() DesignCenterApplicationRolesApisConfigList
	RolesApisConfigInput() interface{}
	Scope() DesignCenterApplicationScopeOutputReference
	ScopeInput() *DesignCenterApplicationScope
	ServiceAccount() *string
	SetServiceAccount(val *string)
	ServiceAccountInput() *string
	Source() DesignCenterApplicationSourceOutputReference
	SourceInput() *DesignCenterApplicationSource
	Space() *string
	SetSpace(val *string)
	SpaceInput() *string
	State() *string
	// Experimental.
	TerraformGeneratorMetadata() *cdktf.TerraformProviderGeneratorMetadata
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	Timeouts() DesignCenterApplicationTimeoutsOutputReference
	TimeoutsInput() interface{}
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
	PutAppParameters(value interface{})
	PutAttributes(value *DesignCenterApplicationAttributes)
	PutComponentParameters(value interface{})
	PutCompositeApplicationParameters(value *DesignCenterApplicationCompositeApplicationParameters)
	PutConnectionConfigs(value interface{})
	PutDeploymentTarget(value *DesignCenterApplicationDeploymentTarget)
	PutRolesApisConfig(value interface{})
	PutScope(value *DesignCenterApplicationScope)
	PutSource(value *DesignCenterApplicationSource)
	PutTimeouts(value *DesignCenterApplicationTimeouts)
	ResetAppParameters()
	ResetAttributes()
	ResetComponentParameters()
	ResetCompositeApplicationParameters()
	ResetConnectionConfigs()
	ResetDeletionPolicy()
	ResetDeploymentProject()
	ResetDeploymentRegion()
	ResetDeploymentTarget()
	ResetDescription()
	ResetDisplayName()
	ResetId()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetProject()
	ResetRolesApisConfig()
	ResetServiceAccount()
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

// The jsii proxy struct for DesignCenterApplication
type jsiiProxy_DesignCenterApplication struct {
	internal.Type__cdktfTerraformResource
}

func (j *jsiiProxy_DesignCenterApplication) ApphubApplication() *string {
	var returns *string
	_jsii_.Get(
		j,
		"apphubApplication",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) ApplicationId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"applicationId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) ApplicationIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"applicationIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) AppParameters() DesignCenterApplicationAppParametersList {
	var returns DesignCenterApplicationAppParametersList
	_jsii_.Get(
		j,
		"appParameters",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) AppParametersInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"appParametersInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) Attributes() DesignCenterApplicationAttributesOutputReference {
	var returns DesignCenterApplicationAttributesOutputReference
	_jsii_.Get(
		j,
		"attributes",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) AttributesInput() *DesignCenterApplicationAttributes {
	var returns *DesignCenterApplicationAttributes
	_jsii_.Get(
		j,
		"attributesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) CdktfStack() cdktf.TerraformStack {
	var returns cdktf.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) ComponentParameters() DesignCenterApplicationComponentParametersList {
	var returns DesignCenterApplicationComponentParametersList
	_jsii_.Get(
		j,
		"componentParameters",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) ComponentParametersInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"componentParametersInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) CompositeApplicationParameters() DesignCenterApplicationCompositeApplicationParametersOutputReference {
	var returns DesignCenterApplicationCompositeApplicationParametersOutputReference
	_jsii_.Get(
		j,
		"compositeApplicationParameters",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) CompositeApplicationParametersInput() *DesignCenterApplicationCompositeApplicationParameters {
	var returns *DesignCenterApplicationCompositeApplicationParameters
	_jsii_.Get(
		j,
		"compositeApplicationParametersInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) Connection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) ConnectionConfigs() DesignCenterApplicationConnectionConfigsList {
	var returns DesignCenterApplicationConnectionConfigsList
	_jsii_.Get(
		j,
		"connectionConfigs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) ConnectionConfigsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connectionConfigsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) CreateTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"createTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) DeletionPolicy() *string {
	var returns *string
	_jsii_.Get(
		j,
		"deletionPolicy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) DeletionPolicyInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"deletionPolicyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) DeploymentMetadata() DesignCenterApplicationDeploymentMetadataList {
	var returns DesignCenterApplicationDeploymentMetadataList
	_jsii_.Get(
		j,
		"deploymentMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) DeploymentProject() *string {
	var returns *string
	_jsii_.Get(
		j,
		"deploymentProject",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) DeploymentProjectInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"deploymentProjectInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) DeploymentRegion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"deploymentRegion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) DeploymentRegionInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"deploymentRegionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) DeploymentTarget() DesignCenterApplicationDeploymentTargetOutputReference {
	var returns DesignCenterApplicationDeploymentTargetOutputReference
	_jsii_.Get(
		j,
		"deploymentTarget",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) DeploymentTargetInput() *DesignCenterApplicationDeploymentTarget {
	var returns *DesignCenterApplicationDeploymentTarget
	_jsii_.Get(
		j,
		"deploymentTargetInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) Description() *string {
	var returns *string
	_jsii_.Get(
		j,
		"description",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) DescriptionInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"descriptionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) DisplayName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"displayName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) DisplayNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"displayNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) ForEach() cdktf.ITerraformIterator {
	var returns cdktf.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) IdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"idInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) Lifecycle() *cdktf.TerraformResourceLifecycle {
	var returns *cdktf.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) Location() *string {
	var returns *string
	_jsii_.Get(
		j,
		"location",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) LocationInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"locationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) Project() *string {
	var returns *string
	_jsii_.Get(
		j,
		"project",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) ProjectInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"projectInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) Provider() cdktf.TerraformProvider {
	var returns cdktf.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) Provisioners() *[]interface{} {
	var returns *[]interface{}
	_jsii_.Get(
		j,
		"provisioners",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) RolesApisConfig() DesignCenterApplicationRolesApisConfigList {
	var returns DesignCenterApplicationRolesApisConfigList
	_jsii_.Get(
		j,
		"rolesApisConfig",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) RolesApisConfigInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rolesApisConfigInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) Scope() DesignCenterApplicationScopeOutputReference {
	var returns DesignCenterApplicationScopeOutputReference
	_jsii_.Get(
		j,
		"scope",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) ScopeInput() *DesignCenterApplicationScope {
	var returns *DesignCenterApplicationScope
	_jsii_.Get(
		j,
		"scopeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) ServiceAccount() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceAccount",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) ServiceAccountInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceAccountInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) Source() DesignCenterApplicationSourceOutputReference {
	var returns DesignCenterApplicationSourceOutputReference
	_jsii_.Get(
		j,
		"source",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) SourceInput() *DesignCenterApplicationSource {
	var returns *DesignCenterApplicationSource
	_jsii_.Get(
		j,
		"sourceInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) Space() *string {
	var returns *string
	_jsii_.Get(
		j,
		"space",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) SpaceInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"spaceInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) State() *string {
	var returns *string
	_jsii_.Get(
		j,
		"state",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) TerraformGeneratorMetadata() *cdktf.TerraformProviderGeneratorMetadata {
	var returns *cdktf.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) Timeouts() DesignCenterApplicationTimeoutsOutputReference {
	var returns DesignCenterApplicationTimeoutsOutputReference
	_jsii_.Get(
		j,
		"timeouts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) TimeoutsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"timeoutsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplication) UpdateTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"updateTime",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application google_design_center_application} Resource.
func NewDesignCenterApplication(scope constructs.Construct, id *string, config *DesignCenterApplicationConfig) DesignCenterApplication {
	_init_.Initialize()

	if err := validateNewDesignCenterApplicationParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_DesignCenterApplication{}

	_jsii_.Create(
		"@cdktf/provider-google.designCenterApplication.DesignCenterApplication",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application google_design_center_application} Resource.
func NewDesignCenterApplication_Override(d DesignCenterApplication, scope constructs.Construct, id *string, config *DesignCenterApplicationConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google.designCenterApplication.DesignCenterApplication",
		[]interface{}{scope, id, config},
		d,
	)
}

func (j *jsiiProxy_DesignCenterApplication)SetApplicationId(val *string) {
	if err := j.validateSetApplicationIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"applicationId",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplication)SetConnection(val interface{}) {
	if err := j.validateSetConnectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"connection",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplication)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplication)SetDeletionPolicy(val *string) {
	if err := j.validateSetDeletionPolicyParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"deletionPolicy",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplication)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplication)SetDeploymentProject(val *string) {
	if err := j.validateSetDeploymentProjectParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"deploymentProject",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplication)SetDeploymentRegion(val *string) {
	if err := j.validateSetDeploymentRegionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"deploymentRegion",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplication)SetDescription(val *string) {
	if err := j.validateSetDescriptionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"description",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplication)SetDisplayName(val *string) {
	if err := j.validateSetDisplayNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"displayName",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplication)SetForEach(val cdktf.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplication)SetId(val *string) {
	if err := j.validateSetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"id",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplication)SetLifecycle(val *cdktf.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplication)SetLocation(val *string) {
	if err := j.validateSetLocationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"location",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplication)SetProject(val *string) {
	if err := j.validateSetProjectParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"project",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplication)SetProvider(val cdktf.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplication)SetProvisioners(val *[]interface{}) {
	if err := j.validateSetProvisionersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"provisioners",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplication)SetServiceAccount(val *string) {
	if err := j.validateSetServiceAccountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"serviceAccount",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplication)SetSpace(val *string) {
	if err := j.validateSetSpaceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"space",
		val,
	)
}

// Generates CDKTF code for importing a DesignCenterApplication resource upon running "cdktf plan <stack-name>".
func DesignCenterApplication_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktf.TerraformProvider) cdktf.ImportableResource {
	_init_.Initialize()

	if err := validateDesignCenterApplication_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktf.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktf/provider-google.designCenterApplication.DesignCenterApplication",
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
func DesignCenterApplication_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateDesignCenterApplication_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google.designCenterApplication.DesignCenterApplication",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func DesignCenterApplication_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateDesignCenterApplication_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google.designCenterApplication.DesignCenterApplication",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func DesignCenterApplication_IsTerraformResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateDesignCenterApplication_IsTerraformResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google.designCenterApplication.DesignCenterApplication",
		"isTerraformResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func DesignCenterApplication_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktf/provider-google.designCenterApplication.DesignCenterApplication",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (d *jsiiProxy_DesignCenterApplication) AddMoveTarget(moveTarget *string) {
	if err := d.validateAddMoveTargetParameters(moveTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"addMoveTarget",
		[]interface{}{moveTarget},
	)
}

func (d *jsiiProxy_DesignCenterApplication) AddOverride(path *string, value interface{}) {
	if err := d.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (d *jsiiProxy_DesignCenterApplication) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (d *jsiiProxy_DesignCenterApplication) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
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

func (d *jsiiProxy_DesignCenterApplication) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (d *jsiiProxy_DesignCenterApplication) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (d *jsiiProxy_DesignCenterApplication) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (d *jsiiProxy_DesignCenterApplication) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (d *jsiiProxy_DesignCenterApplication) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (d *jsiiProxy_DesignCenterApplication) GetStringAttribute(terraformAttribute *string) *string {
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

func (d *jsiiProxy_DesignCenterApplication) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (d *jsiiProxy_DesignCenterApplication) HasResourceMove() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		d,
		"hasResourceMove",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DesignCenterApplication) ImportFrom(id *string, provider cdktf.TerraformProvider) {
	if err := d.validateImportFromParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"importFrom",
		[]interface{}{id, provider},
	)
}

func (d *jsiiProxy_DesignCenterApplication) InterpolationForAttribute(terraformAttribute *string) cdktf.IResolvable {
	if err := d.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DesignCenterApplication) MoveFromId(id *string) {
	if err := d.validateMoveFromIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"moveFromId",
		[]interface{}{id},
	)
}

func (d *jsiiProxy_DesignCenterApplication) MoveTo(moveTarget *string, index interface{}) {
	if err := d.validateMoveToParameters(moveTarget, index); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"moveTo",
		[]interface{}{moveTarget, index},
	)
}

func (d *jsiiProxy_DesignCenterApplication) MoveToId(id *string) {
	if err := d.validateMoveToIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"moveToId",
		[]interface{}{id},
	)
}

func (d *jsiiProxy_DesignCenterApplication) OverrideLogicalId(newLogicalId *string) {
	if err := d.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (d *jsiiProxy_DesignCenterApplication) PutAppParameters(value interface{}) {
	if err := d.validatePutAppParametersParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putAppParameters",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DesignCenterApplication) PutAttributes(value *DesignCenterApplicationAttributes) {
	if err := d.validatePutAttributesParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putAttributes",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DesignCenterApplication) PutComponentParameters(value interface{}) {
	if err := d.validatePutComponentParametersParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putComponentParameters",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DesignCenterApplication) PutCompositeApplicationParameters(value *DesignCenterApplicationCompositeApplicationParameters) {
	if err := d.validatePutCompositeApplicationParametersParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putCompositeApplicationParameters",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DesignCenterApplication) PutConnectionConfigs(value interface{}) {
	if err := d.validatePutConnectionConfigsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putConnectionConfigs",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DesignCenterApplication) PutDeploymentTarget(value *DesignCenterApplicationDeploymentTarget) {
	if err := d.validatePutDeploymentTargetParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putDeploymentTarget",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DesignCenterApplication) PutRolesApisConfig(value interface{}) {
	if err := d.validatePutRolesApisConfigParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putRolesApisConfig",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DesignCenterApplication) PutScope(value *DesignCenterApplicationScope) {
	if err := d.validatePutScopeParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putScope",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DesignCenterApplication) PutSource(value *DesignCenterApplicationSource) {
	if err := d.validatePutSourceParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putSource",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DesignCenterApplication) PutTimeouts(value *DesignCenterApplicationTimeouts) {
	if err := d.validatePutTimeoutsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putTimeouts",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DesignCenterApplication) ResetAppParameters() {
	_jsii_.InvokeVoid(
		d,
		"resetAppParameters",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DesignCenterApplication) ResetAttributes() {
	_jsii_.InvokeVoid(
		d,
		"resetAttributes",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DesignCenterApplication) ResetComponentParameters() {
	_jsii_.InvokeVoid(
		d,
		"resetComponentParameters",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DesignCenterApplication) ResetCompositeApplicationParameters() {
	_jsii_.InvokeVoid(
		d,
		"resetCompositeApplicationParameters",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DesignCenterApplication) ResetConnectionConfigs() {
	_jsii_.InvokeVoid(
		d,
		"resetConnectionConfigs",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DesignCenterApplication) ResetDeletionPolicy() {
	_jsii_.InvokeVoid(
		d,
		"resetDeletionPolicy",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DesignCenterApplication) ResetDeploymentProject() {
	_jsii_.InvokeVoid(
		d,
		"resetDeploymentProject",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DesignCenterApplication) ResetDeploymentRegion() {
	_jsii_.InvokeVoid(
		d,
		"resetDeploymentRegion",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DesignCenterApplication) ResetDeploymentTarget() {
	_jsii_.InvokeVoid(
		d,
		"resetDeploymentTarget",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DesignCenterApplication) ResetDescription() {
	_jsii_.InvokeVoid(
		d,
		"resetDescription",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DesignCenterApplication) ResetDisplayName() {
	_jsii_.InvokeVoid(
		d,
		"resetDisplayName",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DesignCenterApplication) ResetId() {
	_jsii_.InvokeVoid(
		d,
		"resetId",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DesignCenterApplication) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		d,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DesignCenterApplication) ResetProject() {
	_jsii_.InvokeVoid(
		d,
		"resetProject",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DesignCenterApplication) ResetRolesApisConfig() {
	_jsii_.InvokeVoid(
		d,
		"resetRolesApisConfig",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DesignCenterApplication) ResetServiceAccount() {
	_jsii_.InvokeVoid(
		d,
		"resetServiceAccount",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DesignCenterApplication) ResetTimeouts() {
	_jsii_.InvokeVoid(
		d,
		"resetTimeouts",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DesignCenterApplication) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		d,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DesignCenterApplication) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		d,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DesignCenterApplication) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		d,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DesignCenterApplication) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		d,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DesignCenterApplication) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DesignCenterApplication) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		d,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

