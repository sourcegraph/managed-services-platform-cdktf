package googlechroniclebigqueryexport

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google_beta/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google_beta/googlechroniclebigqueryexport/internal"
)

// Represents a {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_chronicle_big_query_export google_chronicle_big_query_export}.
type GoogleChronicleBigQueryExport interface {
	cdktf.TerraformResource
	BigQueryExportPackage() *string
	SetBigQueryExportPackage(val *string)
	BigQueryExportPackageInput() *string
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
	// Experimental.
	DependsOn() *[]*string
	// Experimental.
	SetDependsOn(val *[]*string)
	EntityGraphSettings() GoogleChronicleBigQueryExportEntityGraphSettingsOutputReference
	EntityGraphSettingsInput() *GoogleChronicleBigQueryExportEntityGraphSettings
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
	Instance() *string
	SetInstance(val *string)
	InstanceInput() *string
	IocMatchesSettings() GoogleChronicleBigQueryExportIocMatchesSettingsOutputReference
	IocMatchesSettingsInput() *GoogleChronicleBigQueryExportIocMatchesSettings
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
	Provisioned() cdktf.IResolvable
	// Experimental.
	Provisioners() *[]interface{}
	// Experimental.
	SetProvisioners(val *[]interface{})
	// Experimental.
	RawOverrides() interface{}
	RuleDetectionsSettings() GoogleChronicleBigQueryExportRuleDetectionsSettingsOutputReference
	RuleDetectionsSettingsInput() *GoogleChronicleBigQueryExportRuleDetectionsSettings
	// Experimental.
	TerraformGeneratorMetadata() *cdktf.TerraformProviderGeneratorMetadata
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	Timeouts() GoogleChronicleBigQueryExportTimeoutsOutputReference
	TimeoutsInput() interface{}
	UdmEventsAggregatesSettings() GoogleChronicleBigQueryExportUdmEventsAggregatesSettingsOutputReference
	UdmEventsAggregatesSettingsInput() *GoogleChronicleBigQueryExportUdmEventsAggregatesSettings
	UdmEventsSettings() GoogleChronicleBigQueryExportUdmEventsSettingsOutputReference
	UdmEventsSettingsInput() *GoogleChronicleBigQueryExportUdmEventsSettings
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
	PutEntityGraphSettings(value *GoogleChronicleBigQueryExportEntityGraphSettings)
	PutIocMatchesSettings(value *GoogleChronicleBigQueryExportIocMatchesSettings)
	PutRuleDetectionsSettings(value *GoogleChronicleBigQueryExportRuleDetectionsSettings)
	PutTimeouts(value *GoogleChronicleBigQueryExportTimeouts)
	PutUdmEventsAggregatesSettings(value *GoogleChronicleBigQueryExportUdmEventsAggregatesSettings)
	PutUdmEventsSettings(value *GoogleChronicleBigQueryExportUdmEventsSettings)
	ResetBigQueryExportPackage()
	ResetEntityGraphSettings()
	ResetId()
	ResetIocMatchesSettings()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetProject()
	ResetRuleDetectionsSettings()
	ResetTimeouts()
	ResetUdmEventsAggregatesSettings()
	ResetUdmEventsSettings()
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

// The jsii proxy struct for GoogleChronicleBigQueryExport
type jsiiProxy_GoogleChronicleBigQueryExport struct {
	internal.Type__cdktfTerraformResource
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) BigQueryExportPackage() *string {
	var returns *string
	_jsii_.Get(
		j,
		"bigQueryExportPackage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) BigQueryExportPackageInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"bigQueryExportPackageInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) CdktfStack() cdktf.TerraformStack {
	var returns cdktf.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) Connection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) EntityGraphSettings() GoogleChronicleBigQueryExportEntityGraphSettingsOutputReference {
	var returns GoogleChronicleBigQueryExportEntityGraphSettingsOutputReference
	_jsii_.Get(
		j,
		"entityGraphSettings",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) EntityGraphSettingsInput() *GoogleChronicleBigQueryExportEntityGraphSettings {
	var returns *GoogleChronicleBigQueryExportEntityGraphSettings
	_jsii_.Get(
		j,
		"entityGraphSettingsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) ForEach() cdktf.ITerraformIterator {
	var returns cdktf.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) IdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"idInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) Instance() *string {
	var returns *string
	_jsii_.Get(
		j,
		"instance",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) InstanceInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"instanceInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) IocMatchesSettings() GoogleChronicleBigQueryExportIocMatchesSettingsOutputReference {
	var returns GoogleChronicleBigQueryExportIocMatchesSettingsOutputReference
	_jsii_.Get(
		j,
		"iocMatchesSettings",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) IocMatchesSettingsInput() *GoogleChronicleBigQueryExportIocMatchesSettings {
	var returns *GoogleChronicleBigQueryExportIocMatchesSettings
	_jsii_.Get(
		j,
		"iocMatchesSettingsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) Lifecycle() *cdktf.TerraformResourceLifecycle {
	var returns *cdktf.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) Location() *string {
	var returns *string
	_jsii_.Get(
		j,
		"location",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) LocationInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"locationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) Project() *string {
	var returns *string
	_jsii_.Get(
		j,
		"project",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) ProjectInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"projectInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) Provider() cdktf.TerraformProvider {
	var returns cdktf.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) Provisioned() cdktf.IResolvable {
	var returns cdktf.IResolvable
	_jsii_.Get(
		j,
		"provisioned",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) Provisioners() *[]interface{} {
	var returns *[]interface{}
	_jsii_.Get(
		j,
		"provisioners",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) RuleDetectionsSettings() GoogleChronicleBigQueryExportRuleDetectionsSettingsOutputReference {
	var returns GoogleChronicleBigQueryExportRuleDetectionsSettingsOutputReference
	_jsii_.Get(
		j,
		"ruleDetectionsSettings",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) RuleDetectionsSettingsInput() *GoogleChronicleBigQueryExportRuleDetectionsSettings {
	var returns *GoogleChronicleBigQueryExportRuleDetectionsSettings
	_jsii_.Get(
		j,
		"ruleDetectionsSettingsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) TerraformGeneratorMetadata() *cdktf.TerraformProviderGeneratorMetadata {
	var returns *cdktf.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) Timeouts() GoogleChronicleBigQueryExportTimeoutsOutputReference {
	var returns GoogleChronicleBigQueryExportTimeoutsOutputReference
	_jsii_.Get(
		j,
		"timeouts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) TimeoutsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"timeoutsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) UdmEventsAggregatesSettings() GoogleChronicleBigQueryExportUdmEventsAggregatesSettingsOutputReference {
	var returns GoogleChronicleBigQueryExportUdmEventsAggregatesSettingsOutputReference
	_jsii_.Get(
		j,
		"udmEventsAggregatesSettings",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) UdmEventsAggregatesSettingsInput() *GoogleChronicleBigQueryExportUdmEventsAggregatesSettings {
	var returns *GoogleChronicleBigQueryExportUdmEventsAggregatesSettings
	_jsii_.Get(
		j,
		"udmEventsAggregatesSettingsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) UdmEventsSettings() GoogleChronicleBigQueryExportUdmEventsSettingsOutputReference {
	var returns GoogleChronicleBigQueryExportUdmEventsSettingsOutputReference
	_jsii_.Get(
		j,
		"udmEventsSettings",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport) UdmEventsSettingsInput() *GoogleChronicleBigQueryExportUdmEventsSettings {
	var returns *GoogleChronicleBigQueryExportUdmEventsSettings
	_jsii_.Get(
		j,
		"udmEventsSettingsInput",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_chronicle_big_query_export google_chronicle_big_query_export} Resource.
func NewGoogleChronicleBigQueryExport(scope constructs.Construct, id *string, config *GoogleChronicleBigQueryExportConfig) GoogleChronicleBigQueryExport {
	_init_.Initialize()

	if err := validateNewGoogleChronicleBigQueryExportParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_GoogleChronicleBigQueryExport{}

	_jsii_.Create(
		"@cdktf/provider-google_beta.googleChronicleBigQueryExport.GoogleChronicleBigQueryExport",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_chronicle_big_query_export google_chronicle_big_query_export} Resource.
func NewGoogleChronicleBigQueryExport_Override(g GoogleChronicleBigQueryExport, scope constructs.Construct, id *string, config *GoogleChronicleBigQueryExportConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google_beta.googleChronicleBigQueryExport.GoogleChronicleBigQueryExport",
		[]interface{}{scope, id, config},
		g,
	)
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport)SetBigQueryExportPackage(val *string) {
	if err := j.validateSetBigQueryExportPackageParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"bigQueryExportPackage",
		val,
	)
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport)SetConnection(val interface{}) {
	if err := j.validateSetConnectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"connection",
		val,
	)
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport)SetForEach(val cdktf.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport)SetId(val *string) {
	if err := j.validateSetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"id",
		val,
	)
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport)SetInstance(val *string) {
	if err := j.validateSetInstanceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"instance",
		val,
	)
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport)SetLifecycle(val *cdktf.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport)SetLocation(val *string) {
	if err := j.validateSetLocationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"location",
		val,
	)
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport)SetProject(val *string) {
	if err := j.validateSetProjectParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"project",
		val,
	)
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport)SetProvider(val cdktf.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_GoogleChronicleBigQueryExport)SetProvisioners(val *[]interface{}) {
	if err := j.validateSetProvisionersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"provisioners",
		val,
	)
}

// Generates CDKTF code for importing a GoogleChronicleBigQueryExport resource upon running "cdktf plan <stack-name>".
func GoogleChronicleBigQueryExport_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktf.TerraformProvider) cdktf.ImportableResource {
	_init_.Initialize()

	if err := validateGoogleChronicleBigQueryExport_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktf.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktf/provider-google_beta.googleChronicleBigQueryExport.GoogleChronicleBigQueryExport",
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
func GoogleChronicleBigQueryExport_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateGoogleChronicleBigQueryExport_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google_beta.googleChronicleBigQueryExport.GoogleChronicleBigQueryExport",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func GoogleChronicleBigQueryExport_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateGoogleChronicleBigQueryExport_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google_beta.googleChronicleBigQueryExport.GoogleChronicleBigQueryExport",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func GoogleChronicleBigQueryExport_IsTerraformResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateGoogleChronicleBigQueryExport_IsTerraformResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google_beta.googleChronicleBigQueryExport.GoogleChronicleBigQueryExport",
		"isTerraformResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func GoogleChronicleBigQueryExport_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktf/provider-google_beta.googleChronicleBigQueryExport.GoogleChronicleBigQueryExport",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) AddMoveTarget(moveTarget *string) {
	if err := g.validateAddMoveTargetParameters(moveTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"addMoveTarget",
		[]interface{}{moveTarget},
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) AddOverride(path *string, value interface{}) {
	if err := g.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (g *jsiiProxy_GoogleChronicleBigQueryExport) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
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

func (g *jsiiProxy_GoogleChronicleBigQueryExport) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (g *jsiiProxy_GoogleChronicleBigQueryExport) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (g *jsiiProxy_GoogleChronicleBigQueryExport) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (g *jsiiProxy_GoogleChronicleBigQueryExport) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (g *jsiiProxy_GoogleChronicleBigQueryExport) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (g *jsiiProxy_GoogleChronicleBigQueryExport) GetStringAttribute(terraformAttribute *string) *string {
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

func (g *jsiiProxy_GoogleChronicleBigQueryExport) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (g *jsiiProxy_GoogleChronicleBigQueryExport) HasResourceMove() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		g,
		"hasResourceMove",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) ImportFrom(id *string, provider cdktf.TerraformProvider) {
	if err := g.validateImportFromParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"importFrom",
		[]interface{}{id, provider},
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) InterpolationForAttribute(terraformAttribute *string) cdktf.IResolvable {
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

func (g *jsiiProxy_GoogleChronicleBigQueryExport) MoveFromId(id *string) {
	if err := g.validateMoveFromIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"moveFromId",
		[]interface{}{id},
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) MoveTo(moveTarget *string, index interface{}) {
	if err := g.validateMoveToParameters(moveTarget, index); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"moveTo",
		[]interface{}{moveTarget, index},
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) MoveToId(id *string) {
	if err := g.validateMoveToIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"moveToId",
		[]interface{}{id},
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) OverrideLogicalId(newLogicalId *string) {
	if err := g.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) PutEntityGraphSettings(value *GoogleChronicleBigQueryExportEntityGraphSettings) {
	if err := g.validatePutEntityGraphSettingsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putEntityGraphSettings",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) PutIocMatchesSettings(value *GoogleChronicleBigQueryExportIocMatchesSettings) {
	if err := g.validatePutIocMatchesSettingsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putIocMatchesSettings",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) PutRuleDetectionsSettings(value *GoogleChronicleBigQueryExportRuleDetectionsSettings) {
	if err := g.validatePutRuleDetectionsSettingsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putRuleDetectionsSettings",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) PutTimeouts(value *GoogleChronicleBigQueryExportTimeouts) {
	if err := g.validatePutTimeoutsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putTimeouts",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) PutUdmEventsAggregatesSettings(value *GoogleChronicleBigQueryExportUdmEventsAggregatesSettings) {
	if err := g.validatePutUdmEventsAggregatesSettingsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putUdmEventsAggregatesSettings",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) PutUdmEventsSettings(value *GoogleChronicleBigQueryExportUdmEventsSettings) {
	if err := g.validatePutUdmEventsSettingsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putUdmEventsSettings",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) ResetBigQueryExportPackage() {
	_jsii_.InvokeVoid(
		g,
		"resetBigQueryExportPackage",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) ResetEntityGraphSettings() {
	_jsii_.InvokeVoid(
		g,
		"resetEntityGraphSettings",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) ResetId() {
	_jsii_.InvokeVoid(
		g,
		"resetId",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) ResetIocMatchesSettings() {
	_jsii_.InvokeVoid(
		g,
		"resetIocMatchesSettings",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		g,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) ResetProject() {
	_jsii_.InvokeVoid(
		g,
		"resetProject",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) ResetRuleDetectionsSettings() {
	_jsii_.InvokeVoid(
		g,
		"resetRuleDetectionsSettings",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) ResetTimeouts() {
	_jsii_.InvokeVoid(
		g,
		"resetTimeouts",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) ResetUdmEventsAggregatesSettings() {
	_jsii_.InvokeVoid(
		g,
		"resetUdmEventsAggregatesSettings",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) ResetUdmEventsSettings() {
	_jsii_.InvokeVoid(
		g,
		"resetUdmEventsSettings",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		g,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		g,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		g,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		g,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		g,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleChronicleBigQueryExport) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		g,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

