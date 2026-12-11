package googlemigrationcenterassetsexportjob

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google_beta/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google_beta/googlemigrationcenterassetsexportjob/internal"
)

// Represents a {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_migration_center_assets_export_job google_migration_center_assets_export_job}.
type GoogleMigrationCenterAssetsExportJob interface {
	cdktf.TerraformResource
	AssetsExportJobId() *string
	SetAssetsExportJobId(val *string)
	AssetsExportJobIdInput() *string
	// Experimental.
	CdktfStack() cdktf.TerraformStack
	Condition() GoogleMigrationCenterAssetsExportJobConditionOutputReference
	ConditionInput() *GoogleMigrationCenterAssetsExportJobCondition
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
	DeletionPolicy() *string
	SetDeletionPolicy(val *string)
	DeletionPolicyInput() *string
	// Experimental.
	DependsOn() *[]*string
	// Experimental.
	SetDependsOn(val *[]*string)
	EffectiveLabels() cdktf.StringMap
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
	Inventory() GoogleMigrationCenterAssetsExportJobInventoryList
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
	NetworkDependencies() GoogleMigrationCenterAssetsExportJobNetworkDependenciesList
	// The tree node.
	Node() constructs.Node
	PerformanceData() GoogleMigrationCenterAssetsExportJobPerformanceDataOutputReference
	PerformanceDataInput() *GoogleMigrationCenterAssetsExportJobPerformanceData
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
	RecentExecutions() GoogleMigrationCenterAssetsExportJobRecentExecutionsList
	ShowHidden() interface{}
	SetShowHidden(val interface{})
	ShowHiddenInput() interface{}
	SignedUriDestination() GoogleMigrationCenterAssetsExportJobSignedUriDestinationOutputReference
	SignedUriDestinationInput() *GoogleMigrationCenterAssetsExportJobSignedUriDestination
	// Experimental.
	TerraformGeneratorMetadata() *cdktf.TerraformProviderGeneratorMetadata
	TerraformLabels() cdktf.StringMap
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	Timeouts() GoogleMigrationCenterAssetsExportJobTimeoutsOutputReference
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
	PutCondition(value *GoogleMigrationCenterAssetsExportJobCondition)
	PutPerformanceData(value *GoogleMigrationCenterAssetsExportJobPerformanceData)
	PutSignedUriDestination(value *GoogleMigrationCenterAssetsExportJobSignedUriDestination)
	PutTimeouts(value *GoogleMigrationCenterAssetsExportJobTimeouts)
	ResetCondition()
	ResetDeletionPolicy()
	ResetId()
	ResetLabels()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetPerformanceData()
	ResetProject()
	ResetShowHidden()
	ResetSignedUriDestination()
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

// The jsii proxy struct for GoogleMigrationCenterAssetsExportJob
type jsiiProxy_GoogleMigrationCenterAssetsExportJob struct {
	internal.Type__cdktfTerraformResource
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) AssetsExportJobId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"assetsExportJobId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) AssetsExportJobIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"assetsExportJobIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) CdktfStack() cdktf.TerraformStack {
	var returns cdktf.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) Condition() GoogleMigrationCenterAssetsExportJobConditionOutputReference {
	var returns GoogleMigrationCenterAssetsExportJobConditionOutputReference
	_jsii_.Get(
		j,
		"condition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ConditionInput() *GoogleMigrationCenterAssetsExportJobCondition {
	var returns *GoogleMigrationCenterAssetsExportJobCondition
	_jsii_.Get(
		j,
		"conditionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) Connection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) CreateTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"createTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) DeletionPolicy() *string {
	var returns *string
	_jsii_.Get(
		j,
		"deletionPolicy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) DeletionPolicyInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"deletionPolicyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) EffectiveLabels() cdktf.StringMap {
	var returns cdktf.StringMap
	_jsii_.Get(
		j,
		"effectiveLabels",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ForEach() cdktf.ITerraformIterator {
	var returns cdktf.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) IdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"idInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) Inventory() GoogleMigrationCenterAssetsExportJobInventoryList {
	var returns GoogleMigrationCenterAssetsExportJobInventoryList
	_jsii_.Get(
		j,
		"inventory",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) Labels() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"labels",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) LabelsInput() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"labelsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) Lifecycle() *cdktf.TerraformResourceLifecycle {
	var returns *cdktf.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) Location() *string {
	var returns *string
	_jsii_.Get(
		j,
		"location",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) LocationInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"locationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) NetworkDependencies() GoogleMigrationCenterAssetsExportJobNetworkDependenciesList {
	var returns GoogleMigrationCenterAssetsExportJobNetworkDependenciesList
	_jsii_.Get(
		j,
		"networkDependencies",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) PerformanceData() GoogleMigrationCenterAssetsExportJobPerformanceDataOutputReference {
	var returns GoogleMigrationCenterAssetsExportJobPerformanceDataOutputReference
	_jsii_.Get(
		j,
		"performanceData",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) PerformanceDataInput() *GoogleMigrationCenterAssetsExportJobPerformanceData {
	var returns *GoogleMigrationCenterAssetsExportJobPerformanceData
	_jsii_.Get(
		j,
		"performanceDataInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) Project() *string {
	var returns *string
	_jsii_.Get(
		j,
		"project",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ProjectInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"projectInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) Provider() cdktf.TerraformProvider {
	var returns cdktf.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) Provisioners() *[]interface{} {
	var returns *[]interface{}
	_jsii_.Get(
		j,
		"provisioners",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) RecentExecutions() GoogleMigrationCenterAssetsExportJobRecentExecutionsList {
	var returns GoogleMigrationCenterAssetsExportJobRecentExecutionsList
	_jsii_.Get(
		j,
		"recentExecutions",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ShowHidden() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"showHidden",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ShowHiddenInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"showHiddenInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) SignedUriDestination() GoogleMigrationCenterAssetsExportJobSignedUriDestinationOutputReference {
	var returns GoogleMigrationCenterAssetsExportJobSignedUriDestinationOutputReference
	_jsii_.Get(
		j,
		"signedUriDestination",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) SignedUriDestinationInput() *GoogleMigrationCenterAssetsExportJobSignedUriDestination {
	var returns *GoogleMigrationCenterAssetsExportJobSignedUriDestination
	_jsii_.Get(
		j,
		"signedUriDestinationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) TerraformGeneratorMetadata() *cdktf.TerraformProviderGeneratorMetadata {
	var returns *cdktf.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) TerraformLabels() cdktf.StringMap {
	var returns cdktf.StringMap
	_jsii_.Get(
		j,
		"terraformLabels",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) Timeouts() GoogleMigrationCenterAssetsExportJobTimeoutsOutputReference {
	var returns GoogleMigrationCenterAssetsExportJobTimeoutsOutputReference
	_jsii_.Get(
		j,
		"timeouts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) TimeoutsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"timeoutsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob) UpdateTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"updateTime",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_migration_center_assets_export_job google_migration_center_assets_export_job} Resource.
func NewGoogleMigrationCenterAssetsExportJob(scope constructs.Construct, id *string, config *GoogleMigrationCenterAssetsExportJobConfig) GoogleMigrationCenterAssetsExportJob {
	_init_.Initialize()

	if err := validateNewGoogleMigrationCenterAssetsExportJobParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_GoogleMigrationCenterAssetsExportJob{}

	_jsii_.Create(
		"@cdktf/provider-google_beta.googleMigrationCenterAssetsExportJob.GoogleMigrationCenterAssetsExportJob",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_migration_center_assets_export_job google_migration_center_assets_export_job} Resource.
func NewGoogleMigrationCenterAssetsExportJob_Override(g GoogleMigrationCenterAssetsExportJob, scope constructs.Construct, id *string, config *GoogleMigrationCenterAssetsExportJobConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google_beta.googleMigrationCenterAssetsExportJob.GoogleMigrationCenterAssetsExportJob",
		[]interface{}{scope, id, config},
		g,
	)
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob)SetAssetsExportJobId(val *string) {
	if err := j.validateSetAssetsExportJobIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"assetsExportJobId",
		val,
	)
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob)SetConnection(val interface{}) {
	if err := j.validateSetConnectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"connection",
		val,
	)
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob)SetDeletionPolicy(val *string) {
	if err := j.validateSetDeletionPolicyParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"deletionPolicy",
		val,
	)
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob)SetForEach(val cdktf.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob)SetId(val *string) {
	if err := j.validateSetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"id",
		val,
	)
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob)SetLabels(val *map[string]*string) {
	if err := j.validateSetLabelsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"labels",
		val,
	)
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob)SetLifecycle(val *cdktf.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob)SetLocation(val *string) {
	if err := j.validateSetLocationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"location",
		val,
	)
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob)SetProject(val *string) {
	if err := j.validateSetProjectParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"project",
		val,
	)
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob)SetProvider(val cdktf.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob)SetProvisioners(val *[]interface{}) {
	if err := j.validateSetProvisionersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"provisioners",
		val,
	)
}

func (j *jsiiProxy_GoogleMigrationCenterAssetsExportJob)SetShowHidden(val interface{}) {
	if err := j.validateSetShowHiddenParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"showHidden",
		val,
	)
}

// Generates CDKTF code for importing a GoogleMigrationCenterAssetsExportJob resource upon running "cdktf plan <stack-name>".
func GoogleMigrationCenterAssetsExportJob_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktf.TerraformProvider) cdktf.ImportableResource {
	_init_.Initialize()

	if err := validateGoogleMigrationCenterAssetsExportJob_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktf.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktf/provider-google_beta.googleMigrationCenterAssetsExportJob.GoogleMigrationCenterAssetsExportJob",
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
func GoogleMigrationCenterAssetsExportJob_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateGoogleMigrationCenterAssetsExportJob_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google_beta.googleMigrationCenterAssetsExportJob.GoogleMigrationCenterAssetsExportJob",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func GoogleMigrationCenterAssetsExportJob_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateGoogleMigrationCenterAssetsExportJob_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google_beta.googleMigrationCenterAssetsExportJob.GoogleMigrationCenterAssetsExportJob",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func GoogleMigrationCenterAssetsExportJob_IsTerraformResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateGoogleMigrationCenterAssetsExportJob_IsTerraformResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google_beta.googleMigrationCenterAssetsExportJob.GoogleMigrationCenterAssetsExportJob",
		"isTerraformResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func GoogleMigrationCenterAssetsExportJob_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktf/provider-google_beta.googleMigrationCenterAssetsExportJob.GoogleMigrationCenterAssetsExportJob",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) AddMoveTarget(moveTarget *string) {
	if err := g.validateAddMoveTargetParameters(moveTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"addMoveTarget",
		[]interface{}{moveTarget},
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) AddOverride(path *string, value interface{}) {
	if err := g.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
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

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) GetStringAttribute(terraformAttribute *string) *string {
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

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) HasResourceMove() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		g,
		"hasResourceMove",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ImportFrom(id *string, provider cdktf.TerraformProvider) {
	if err := g.validateImportFromParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"importFrom",
		[]interface{}{id, provider},
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) InterpolationForAttribute(terraformAttribute *string) cdktf.IResolvable {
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

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) MoveFromId(id *string) {
	if err := g.validateMoveFromIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"moveFromId",
		[]interface{}{id},
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) MoveTo(moveTarget *string, index interface{}) {
	if err := g.validateMoveToParameters(moveTarget, index); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"moveTo",
		[]interface{}{moveTarget, index},
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) MoveToId(id *string) {
	if err := g.validateMoveToIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"moveToId",
		[]interface{}{id},
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) OverrideLogicalId(newLogicalId *string) {
	if err := g.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) PutCondition(value *GoogleMigrationCenterAssetsExportJobCondition) {
	if err := g.validatePutConditionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putCondition",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) PutPerformanceData(value *GoogleMigrationCenterAssetsExportJobPerformanceData) {
	if err := g.validatePutPerformanceDataParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putPerformanceData",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) PutSignedUriDestination(value *GoogleMigrationCenterAssetsExportJobSignedUriDestination) {
	if err := g.validatePutSignedUriDestinationParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putSignedUriDestination",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) PutTimeouts(value *GoogleMigrationCenterAssetsExportJobTimeouts) {
	if err := g.validatePutTimeoutsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putTimeouts",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ResetCondition() {
	_jsii_.InvokeVoid(
		g,
		"resetCondition",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ResetDeletionPolicy() {
	_jsii_.InvokeVoid(
		g,
		"resetDeletionPolicy",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ResetId() {
	_jsii_.InvokeVoid(
		g,
		"resetId",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ResetLabels() {
	_jsii_.InvokeVoid(
		g,
		"resetLabels",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		g,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ResetPerformanceData() {
	_jsii_.InvokeVoid(
		g,
		"resetPerformanceData",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ResetProject() {
	_jsii_.InvokeVoid(
		g,
		"resetProject",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ResetShowHidden() {
	_jsii_.InvokeVoid(
		g,
		"resetShowHidden",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ResetSignedUriDestination() {
	_jsii_.InvokeVoid(
		g,
		"resetSignedUriDestination",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ResetTimeouts() {
	_jsii_.InvokeVoid(
		g,
		"resetTimeouts",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		g,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		g,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		g,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		g,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		g,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleMigrationCenterAssetsExportJob) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		g,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

