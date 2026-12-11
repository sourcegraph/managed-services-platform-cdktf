package gkehubrolloutsequence

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google/gkehubrolloutsequence/internal"
)

// Represents a {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/gke_hub_rollout_sequence google_gke_hub_rollout_sequence}.
type GkeHubRolloutSequence interface {
	cdktf.TerraformResource
	AutoUpgradeConfig() GkeHubRolloutSequenceAutoUpgradeConfigOutputReference
	AutoUpgradeConfigInput() *GkeHubRolloutSequenceAutoUpgradeConfig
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
	DeleteTime() *string
	DeletionPolicy() *string
	SetDeletionPolicy(val *string)
	DeletionPolicyInput() *string
	// Experimental.
	DependsOn() *[]*string
	// Experimental.
	SetDependsOn(val *[]*string)
	DisplayName() *string
	SetDisplayName(val *string)
	DisplayNameInput() *string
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
	IgnoredClustersSelector() GkeHubRolloutSequenceIgnoredClustersSelectorOutputReference
	IgnoredClustersSelectorInput() *GkeHubRolloutSequenceIgnoredClustersSelector
	Labels() *map[string]*string
	SetLabels(val *map[string]*string)
	LabelsInput() *map[string]*string
	// Experimental.
	Lifecycle() *cdktf.TerraformResourceLifecycle
	// Experimental.
	SetLifecycle(val *cdktf.TerraformResourceLifecycle)
	MinControlPlaneVersion() *string
	SetMinControlPlaneVersion(val *string)
	MinControlPlaneVersionInput() *string
	MinNodeVersion() *string
	SetMinNodeVersion(val *string)
	MinNodeVersionInput() *string
	Name() *string
	// The tree node.
	Node() constructs.Node
	OperationalState() GkeHubRolloutSequenceOperationalStateList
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
	RolloutSequenceId() *string
	SetRolloutSequenceId(val *string)
	RolloutSequenceIdInput() *string
	Stages() GkeHubRolloutSequenceStagesList
	StagesInput() interface{}
	TargetControlPlaneVersion() *string
	TargetNodeVersion() *string
	// Experimental.
	TerraformGeneratorMetadata() *cdktf.TerraformProviderGeneratorMetadata
	TerraformLabels() cdktf.StringMap
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	Timeouts() GkeHubRolloutSequenceTimeoutsOutputReference
	TimeoutsInput() interface{}
	Uid() *string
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
	PutAutoUpgradeConfig(value *GkeHubRolloutSequenceAutoUpgradeConfig)
	PutIgnoredClustersSelector(value *GkeHubRolloutSequenceIgnoredClustersSelector)
	PutStages(value interface{})
	PutTimeouts(value *GkeHubRolloutSequenceTimeouts)
	ResetAutoUpgradeConfig()
	ResetDeletionPolicy()
	ResetDisplayName()
	ResetId()
	ResetIgnoredClustersSelector()
	ResetLabels()
	ResetMinControlPlaneVersion()
	ResetMinNodeVersion()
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

// The jsii proxy struct for GkeHubRolloutSequence
type jsiiProxy_GkeHubRolloutSequence struct {
	internal.Type__cdktfTerraformResource
}

func (j *jsiiProxy_GkeHubRolloutSequence) AutoUpgradeConfig() GkeHubRolloutSequenceAutoUpgradeConfigOutputReference {
	var returns GkeHubRolloutSequenceAutoUpgradeConfigOutputReference
	_jsii_.Get(
		j,
		"autoUpgradeConfig",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) AutoUpgradeConfigInput() *GkeHubRolloutSequenceAutoUpgradeConfig {
	var returns *GkeHubRolloutSequenceAutoUpgradeConfig
	_jsii_.Get(
		j,
		"autoUpgradeConfigInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) CdktfStack() cdktf.TerraformStack {
	var returns cdktf.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) Connection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) CreateTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"createTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) DeleteTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"deleteTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) DeletionPolicy() *string {
	var returns *string
	_jsii_.Get(
		j,
		"deletionPolicy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) DeletionPolicyInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"deletionPolicyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) DisplayName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"displayName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) DisplayNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"displayNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) EffectiveLabels() cdktf.StringMap {
	var returns cdktf.StringMap
	_jsii_.Get(
		j,
		"effectiveLabels",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) Etag() *string {
	var returns *string
	_jsii_.Get(
		j,
		"etag",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) ForEach() cdktf.ITerraformIterator {
	var returns cdktf.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) IdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"idInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) IgnoredClustersSelector() GkeHubRolloutSequenceIgnoredClustersSelectorOutputReference {
	var returns GkeHubRolloutSequenceIgnoredClustersSelectorOutputReference
	_jsii_.Get(
		j,
		"ignoredClustersSelector",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) IgnoredClustersSelectorInput() *GkeHubRolloutSequenceIgnoredClustersSelector {
	var returns *GkeHubRolloutSequenceIgnoredClustersSelector
	_jsii_.Get(
		j,
		"ignoredClustersSelectorInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) Labels() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"labels",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) LabelsInput() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"labelsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) Lifecycle() *cdktf.TerraformResourceLifecycle {
	var returns *cdktf.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) MinControlPlaneVersion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"minControlPlaneVersion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) MinControlPlaneVersionInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"minControlPlaneVersionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) MinNodeVersion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"minNodeVersion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) MinNodeVersionInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"minNodeVersionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) OperationalState() GkeHubRolloutSequenceOperationalStateList {
	var returns GkeHubRolloutSequenceOperationalStateList
	_jsii_.Get(
		j,
		"operationalState",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) Project() *string {
	var returns *string
	_jsii_.Get(
		j,
		"project",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) ProjectInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"projectInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) Provider() cdktf.TerraformProvider {
	var returns cdktf.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) Provisioners() *[]interface{} {
	var returns *[]interface{}
	_jsii_.Get(
		j,
		"provisioners",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) RolloutSequenceId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"rolloutSequenceId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) RolloutSequenceIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"rolloutSequenceIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) Stages() GkeHubRolloutSequenceStagesList {
	var returns GkeHubRolloutSequenceStagesList
	_jsii_.Get(
		j,
		"stages",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) StagesInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"stagesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) TargetControlPlaneVersion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"targetControlPlaneVersion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) TargetNodeVersion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"targetNodeVersion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) TerraformGeneratorMetadata() *cdktf.TerraformProviderGeneratorMetadata {
	var returns *cdktf.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) TerraformLabels() cdktf.StringMap {
	var returns cdktf.StringMap
	_jsii_.Get(
		j,
		"terraformLabels",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) Timeouts() GkeHubRolloutSequenceTimeoutsOutputReference {
	var returns GkeHubRolloutSequenceTimeoutsOutputReference
	_jsii_.Get(
		j,
		"timeouts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) TimeoutsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"timeoutsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) Uid() *string {
	var returns *string
	_jsii_.Get(
		j,
		"uid",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GkeHubRolloutSequence) UpdateTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"updateTime",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/gke_hub_rollout_sequence google_gke_hub_rollout_sequence} Resource.
func NewGkeHubRolloutSequence(scope constructs.Construct, id *string, config *GkeHubRolloutSequenceConfig) GkeHubRolloutSequence {
	_init_.Initialize()

	if err := validateNewGkeHubRolloutSequenceParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_GkeHubRolloutSequence{}

	_jsii_.Create(
		"@cdktf/provider-google.gkeHubRolloutSequence.GkeHubRolloutSequence",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/gke_hub_rollout_sequence google_gke_hub_rollout_sequence} Resource.
func NewGkeHubRolloutSequence_Override(g GkeHubRolloutSequence, scope constructs.Construct, id *string, config *GkeHubRolloutSequenceConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google.gkeHubRolloutSequence.GkeHubRolloutSequence",
		[]interface{}{scope, id, config},
		g,
	)
}

func (j *jsiiProxy_GkeHubRolloutSequence)SetConnection(val interface{}) {
	if err := j.validateSetConnectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"connection",
		val,
	)
}

func (j *jsiiProxy_GkeHubRolloutSequence)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_GkeHubRolloutSequence)SetDeletionPolicy(val *string) {
	if err := j.validateSetDeletionPolicyParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"deletionPolicy",
		val,
	)
}

func (j *jsiiProxy_GkeHubRolloutSequence)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_GkeHubRolloutSequence)SetDisplayName(val *string) {
	if err := j.validateSetDisplayNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"displayName",
		val,
	)
}

func (j *jsiiProxy_GkeHubRolloutSequence)SetForEach(val cdktf.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_GkeHubRolloutSequence)SetId(val *string) {
	if err := j.validateSetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"id",
		val,
	)
}

func (j *jsiiProxy_GkeHubRolloutSequence)SetLabels(val *map[string]*string) {
	if err := j.validateSetLabelsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"labels",
		val,
	)
}

func (j *jsiiProxy_GkeHubRolloutSequence)SetLifecycle(val *cdktf.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_GkeHubRolloutSequence)SetMinControlPlaneVersion(val *string) {
	if err := j.validateSetMinControlPlaneVersionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"minControlPlaneVersion",
		val,
	)
}

func (j *jsiiProxy_GkeHubRolloutSequence)SetMinNodeVersion(val *string) {
	if err := j.validateSetMinNodeVersionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"minNodeVersion",
		val,
	)
}

func (j *jsiiProxy_GkeHubRolloutSequence)SetProject(val *string) {
	if err := j.validateSetProjectParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"project",
		val,
	)
}

func (j *jsiiProxy_GkeHubRolloutSequence)SetProvider(val cdktf.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_GkeHubRolloutSequence)SetProvisioners(val *[]interface{}) {
	if err := j.validateSetProvisionersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"provisioners",
		val,
	)
}

func (j *jsiiProxy_GkeHubRolloutSequence)SetRolloutSequenceId(val *string) {
	if err := j.validateSetRolloutSequenceIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"rolloutSequenceId",
		val,
	)
}

// Generates CDKTF code for importing a GkeHubRolloutSequence resource upon running "cdktf plan <stack-name>".
func GkeHubRolloutSequence_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktf.TerraformProvider) cdktf.ImportableResource {
	_init_.Initialize()

	if err := validateGkeHubRolloutSequence_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktf.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktf/provider-google.gkeHubRolloutSequence.GkeHubRolloutSequence",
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
func GkeHubRolloutSequence_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateGkeHubRolloutSequence_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google.gkeHubRolloutSequence.GkeHubRolloutSequence",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func GkeHubRolloutSequence_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateGkeHubRolloutSequence_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google.gkeHubRolloutSequence.GkeHubRolloutSequence",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func GkeHubRolloutSequence_IsTerraformResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateGkeHubRolloutSequence_IsTerraformResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google.gkeHubRolloutSequence.GkeHubRolloutSequence",
		"isTerraformResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func GkeHubRolloutSequence_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktf/provider-google.gkeHubRolloutSequence.GkeHubRolloutSequence",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (g *jsiiProxy_GkeHubRolloutSequence) AddMoveTarget(moveTarget *string) {
	if err := g.validateAddMoveTargetParameters(moveTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"addMoveTarget",
		[]interface{}{moveTarget},
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) AddOverride(path *string, value interface{}) {
	if err := g.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (g *jsiiProxy_GkeHubRolloutSequence) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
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

func (g *jsiiProxy_GkeHubRolloutSequence) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (g *jsiiProxy_GkeHubRolloutSequence) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (g *jsiiProxy_GkeHubRolloutSequence) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (g *jsiiProxy_GkeHubRolloutSequence) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (g *jsiiProxy_GkeHubRolloutSequence) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (g *jsiiProxy_GkeHubRolloutSequence) GetStringAttribute(terraformAttribute *string) *string {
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

func (g *jsiiProxy_GkeHubRolloutSequence) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (g *jsiiProxy_GkeHubRolloutSequence) HasResourceMove() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		g,
		"hasResourceMove",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GkeHubRolloutSequence) ImportFrom(id *string, provider cdktf.TerraformProvider) {
	if err := g.validateImportFromParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"importFrom",
		[]interface{}{id, provider},
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) InterpolationForAttribute(terraformAttribute *string) cdktf.IResolvable {
	if err := g.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		g,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GkeHubRolloutSequence) MoveFromId(id *string) {
	if err := g.validateMoveFromIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"moveFromId",
		[]interface{}{id},
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) MoveTo(moveTarget *string, index interface{}) {
	if err := g.validateMoveToParameters(moveTarget, index); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"moveTo",
		[]interface{}{moveTarget, index},
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) MoveToId(id *string) {
	if err := g.validateMoveToIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"moveToId",
		[]interface{}{id},
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) OverrideLogicalId(newLogicalId *string) {
	if err := g.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) PutAutoUpgradeConfig(value *GkeHubRolloutSequenceAutoUpgradeConfig) {
	if err := g.validatePutAutoUpgradeConfigParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putAutoUpgradeConfig",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) PutIgnoredClustersSelector(value *GkeHubRolloutSequenceIgnoredClustersSelector) {
	if err := g.validatePutIgnoredClustersSelectorParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putIgnoredClustersSelector",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) PutStages(value interface{}) {
	if err := g.validatePutStagesParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putStages",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) PutTimeouts(value *GkeHubRolloutSequenceTimeouts) {
	if err := g.validatePutTimeoutsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putTimeouts",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) ResetAutoUpgradeConfig() {
	_jsii_.InvokeVoid(
		g,
		"resetAutoUpgradeConfig",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) ResetDeletionPolicy() {
	_jsii_.InvokeVoid(
		g,
		"resetDeletionPolicy",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) ResetDisplayName() {
	_jsii_.InvokeVoid(
		g,
		"resetDisplayName",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) ResetId() {
	_jsii_.InvokeVoid(
		g,
		"resetId",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) ResetIgnoredClustersSelector() {
	_jsii_.InvokeVoid(
		g,
		"resetIgnoredClustersSelector",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) ResetLabels() {
	_jsii_.InvokeVoid(
		g,
		"resetLabels",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) ResetMinControlPlaneVersion() {
	_jsii_.InvokeVoid(
		g,
		"resetMinControlPlaneVersion",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) ResetMinNodeVersion() {
	_jsii_.InvokeVoid(
		g,
		"resetMinNodeVersion",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		g,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) ResetProject() {
	_jsii_.InvokeVoid(
		g,
		"resetProject",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) ResetTimeouts() {
	_jsii_.InvokeVoid(
		g,
		"resetTimeouts",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GkeHubRolloutSequence) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		g,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GkeHubRolloutSequence) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		g,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GkeHubRolloutSequence) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		g,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GkeHubRolloutSequence) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		g,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GkeHubRolloutSequence) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		g,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GkeHubRolloutSequence) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		g,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

