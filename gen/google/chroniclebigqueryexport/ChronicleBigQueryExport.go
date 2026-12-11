package chroniclebigqueryexport

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google/chroniclebigqueryexport/internal"
)

// Represents a {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_big_query_export google_chronicle_big_query_export}.
type ChronicleBigQueryExport interface {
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
	EntityGraphSettings() ChronicleBigQueryExportEntityGraphSettingsOutputReference
	EntityGraphSettingsInput() *ChronicleBigQueryExportEntityGraphSettings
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
	IocMatchesSettings() ChronicleBigQueryExportIocMatchesSettingsOutputReference
	IocMatchesSettingsInput() *ChronicleBigQueryExportIocMatchesSettings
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
	RuleDetectionsSettings() ChronicleBigQueryExportRuleDetectionsSettingsOutputReference
	RuleDetectionsSettingsInput() *ChronicleBigQueryExportRuleDetectionsSettings
	// Experimental.
	TerraformGeneratorMetadata() *cdktf.TerraformProviderGeneratorMetadata
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	Timeouts() ChronicleBigQueryExportTimeoutsOutputReference
	TimeoutsInput() interface{}
	UdmEventsAggregatesSettings() ChronicleBigQueryExportUdmEventsAggregatesSettingsOutputReference
	UdmEventsAggregatesSettingsInput() *ChronicleBigQueryExportUdmEventsAggregatesSettings
	UdmEventsSettings() ChronicleBigQueryExportUdmEventsSettingsOutputReference
	UdmEventsSettingsInput() *ChronicleBigQueryExportUdmEventsSettings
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
	PutEntityGraphSettings(value *ChronicleBigQueryExportEntityGraphSettings)
	PutIocMatchesSettings(value *ChronicleBigQueryExportIocMatchesSettings)
	PutRuleDetectionsSettings(value *ChronicleBigQueryExportRuleDetectionsSettings)
	PutTimeouts(value *ChronicleBigQueryExportTimeouts)
	PutUdmEventsAggregatesSettings(value *ChronicleBigQueryExportUdmEventsAggregatesSettings)
	PutUdmEventsSettings(value *ChronicleBigQueryExportUdmEventsSettings)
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

// The jsii proxy struct for ChronicleBigQueryExport
type jsiiProxy_ChronicleBigQueryExport struct {
	internal.Type__cdktfTerraformResource
}

func (j *jsiiProxy_ChronicleBigQueryExport) BigQueryExportPackage() *string {
	var returns *string
	_jsii_.Get(
		j,
		"bigQueryExportPackage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) BigQueryExportPackageInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"bigQueryExportPackageInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) CdktfStack() cdktf.TerraformStack {
	var returns cdktf.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) Connection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) EntityGraphSettings() ChronicleBigQueryExportEntityGraphSettingsOutputReference {
	var returns ChronicleBigQueryExportEntityGraphSettingsOutputReference
	_jsii_.Get(
		j,
		"entityGraphSettings",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) EntityGraphSettingsInput() *ChronicleBigQueryExportEntityGraphSettings {
	var returns *ChronicleBigQueryExportEntityGraphSettings
	_jsii_.Get(
		j,
		"entityGraphSettingsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) ForEach() cdktf.ITerraformIterator {
	var returns cdktf.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) IdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"idInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) Instance() *string {
	var returns *string
	_jsii_.Get(
		j,
		"instance",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) InstanceInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"instanceInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) IocMatchesSettings() ChronicleBigQueryExportIocMatchesSettingsOutputReference {
	var returns ChronicleBigQueryExportIocMatchesSettingsOutputReference
	_jsii_.Get(
		j,
		"iocMatchesSettings",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) IocMatchesSettingsInput() *ChronicleBigQueryExportIocMatchesSettings {
	var returns *ChronicleBigQueryExportIocMatchesSettings
	_jsii_.Get(
		j,
		"iocMatchesSettingsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) Lifecycle() *cdktf.TerraformResourceLifecycle {
	var returns *cdktf.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) Location() *string {
	var returns *string
	_jsii_.Get(
		j,
		"location",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) LocationInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"locationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) Project() *string {
	var returns *string
	_jsii_.Get(
		j,
		"project",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) ProjectInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"projectInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) Provider() cdktf.TerraformProvider {
	var returns cdktf.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) Provisioned() cdktf.IResolvable {
	var returns cdktf.IResolvable
	_jsii_.Get(
		j,
		"provisioned",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) Provisioners() *[]interface{} {
	var returns *[]interface{}
	_jsii_.Get(
		j,
		"provisioners",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) RuleDetectionsSettings() ChronicleBigQueryExportRuleDetectionsSettingsOutputReference {
	var returns ChronicleBigQueryExportRuleDetectionsSettingsOutputReference
	_jsii_.Get(
		j,
		"ruleDetectionsSettings",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) RuleDetectionsSettingsInput() *ChronicleBigQueryExportRuleDetectionsSettings {
	var returns *ChronicleBigQueryExportRuleDetectionsSettings
	_jsii_.Get(
		j,
		"ruleDetectionsSettingsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) TerraformGeneratorMetadata() *cdktf.TerraformProviderGeneratorMetadata {
	var returns *cdktf.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) Timeouts() ChronicleBigQueryExportTimeoutsOutputReference {
	var returns ChronicleBigQueryExportTimeoutsOutputReference
	_jsii_.Get(
		j,
		"timeouts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) TimeoutsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"timeoutsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) UdmEventsAggregatesSettings() ChronicleBigQueryExportUdmEventsAggregatesSettingsOutputReference {
	var returns ChronicleBigQueryExportUdmEventsAggregatesSettingsOutputReference
	_jsii_.Get(
		j,
		"udmEventsAggregatesSettings",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) UdmEventsAggregatesSettingsInput() *ChronicleBigQueryExportUdmEventsAggregatesSettings {
	var returns *ChronicleBigQueryExportUdmEventsAggregatesSettings
	_jsii_.Get(
		j,
		"udmEventsAggregatesSettingsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) UdmEventsSettings() ChronicleBigQueryExportUdmEventsSettingsOutputReference {
	var returns ChronicleBigQueryExportUdmEventsSettingsOutputReference
	_jsii_.Get(
		j,
		"udmEventsSettings",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ChronicleBigQueryExport) UdmEventsSettingsInput() *ChronicleBigQueryExportUdmEventsSettings {
	var returns *ChronicleBigQueryExportUdmEventsSettings
	_jsii_.Get(
		j,
		"udmEventsSettingsInput",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_big_query_export google_chronicle_big_query_export} Resource.
func NewChronicleBigQueryExport(scope constructs.Construct, id *string, config *ChronicleBigQueryExportConfig) ChronicleBigQueryExport {
	_init_.Initialize()

	if err := validateNewChronicleBigQueryExportParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_ChronicleBigQueryExport{}

	_jsii_.Create(
		"@cdktf/provider-google.chronicleBigQueryExport.ChronicleBigQueryExport",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/chronicle_big_query_export google_chronicle_big_query_export} Resource.
func NewChronicleBigQueryExport_Override(c ChronicleBigQueryExport, scope constructs.Construct, id *string, config *ChronicleBigQueryExportConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google.chronicleBigQueryExport.ChronicleBigQueryExport",
		[]interface{}{scope, id, config},
		c,
	)
}

func (j *jsiiProxy_ChronicleBigQueryExport)SetBigQueryExportPackage(val *string) {
	if err := j.validateSetBigQueryExportPackageParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"bigQueryExportPackage",
		val,
	)
}

func (j *jsiiProxy_ChronicleBigQueryExport)SetConnection(val interface{}) {
	if err := j.validateSetConnectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"connection",
		val,
	)
}

func (j *jsiiProxy_ChronicleBigQueryExport)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_ChronicleBigQueryExport)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_ChronicleBigQueryExport)SetForEach(val cdktf.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_ChronicleBigQueryExport)SetId(val *string) {
	if err := j.validateSetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"id",
		val,
	)
}

func (j *jsiiProxy_ChronicleBigQueryExport)SetInstance(val *string) {
	if err := j.validateSetInstanceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"instance",
		val,
	)
}

func (j *jsiiProxy_ChronicleBigQueryExport)SetLifecycle(val *cdktf.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_ChronicleBigQueryExport)SetLocation(val *string) {
	if err := j.validateSetLocationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"location",
		val,
	)
}

func (j *jsiiProxy_ChronicleBigQueryExport)SetProject(val *string) {
	if err := j.validateSetProjectParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"project",
		val,
	)
}

func (j *jsiiProxy_ChronicleBigQueryExport)SetProvider(val cdktf.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_ChronicleBigQueryExport)SetProvisioners(val *[]interface{}) {
	if err := j.validateSetProvisionersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"provisioners",
		val,
	)
}

// Generates CDKTF code for importing a ChronicleBigQueryExport resource upon running "cdktf plan <stack-name>".
func ChronicleBigQueryExport_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktf.TerraformProvider) cdktf.ImportableResource {
	_init_.Initialize()

	if err := validateChronicleBigQueryExport_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktf.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktf/provider-google.chronicleBigQueryExport.ChronicleBigQueryExport",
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
func ChronicleBigQueryExport_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateChronicleBigQueryExport_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google.chronicleBigQueryExport.ChronicleBigQueryExport",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func ChronicleBigQueryExport_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateChronicleBigQueryExport_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google.chronicleBigQueryExport.ChronicleBigQueryExport",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func ChronicleBigQueryExport_IsTerraformResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateChronicleBigQueryExport_IsTerraformResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google.chronicleBigQueryExport.ChronicleBigQueryExport",
		"isTerraformResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func ChronicleBigQueryExport_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktf/provider-google.chronicleBigQueryExport.ChronicleBigQueryExport",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_ChronicleBigQueryExport) AddMoveTarget(moveTarget *string) {
	if err := c.validateAddMoveTargetParameters(moveTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addMoveTarget",
		[]interface{}{moveTarget},
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) AddOverride(path *string, value interface{}) {
	if err := c.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (c *jsiiProxy_ChronicleBigQueryExport) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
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

func (c *jsiiProxy_ChronicleBigQueryExport) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (c *jsiiProxy_ChronicleBigQueryExport) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (c *jsiiProxy_ChronicleBigQueryExport) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (c *jsiiProxy_ChronicleBigQueryExport) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (c *jsiiProxy_ChronicleBigQueryExport) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (c *jsiiProxy_ChronicleBigQueryExport) GetStringAttribute(terraformAttribute *string) *string {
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

func (c *jsiiProxy_ChronicleBigQueryExport) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (c *jsiiProxy_ChronicleBigQueryExport) HasResourceMove() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		c,
		"hasResourceMove",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_ChronicleBigQueryExport) ImportFrom(id *string, provider cdktf.TerraformProvider) {
	if err := c.validateImportFromParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"importFrom",
		[]interface{}{id, provider},
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) InterpolationForAttribute(terraformAttribute *string) cdktf.IResolvable {
	if err := c.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		c,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_ChronicleBigQueryExport) MoveFromId(id *string) {
	if err := c.validateMoveFromIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"moveFromId",
		[]interface{}{id},
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) MoveTo(moveTarget *string, index interface{}) {
	if err := c.validateMoveToParameters(moveTarget, index); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"moveTo",
		[]interface{}{moveTarget, index},
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) MoveToId(id *string) {
	if err := c.validateMoveToIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"moveToId",
		[]interface{}{id},
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) OverrideLogicalId(newLogicalId *string) {
	if err := c.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) PutEntityGraphSettings(value *ChronicleBigQueryExportEntityGraphSettings) {
	if err := c.validatePutEntityGraphSettingsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"putEntityGraphSettings",
		[]interface{}{value},
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) PutIocMatchesSettings(value *ChronicleBigQueryExportIocMatchesSettings) {
	if err := c.validatePutIocMatchesSettingsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"putIocMatchesSettings",
		[]interface{}{value},
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) PutRuleDetectionsSettings(value *ChronicleBigQueryExportRuleDetectionsSettings) {
	if err := c.validatePutRuleDetectionsSettingsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"putRuleDetectionsSettings",
		[]interface{}{value},
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) PutTimeouts(value *ChronicleBigQueryExportTimeouts) {
	if err := c.validatePutTimeoutsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"putTimeouts",
		[]interface{}{value},
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) PutUdmEventsAggregatesSettings(value *ChronicleBigQueryExportUdmEventsAggregatesSettings) {
	if err := c.validatePutUdmEventsAggregatesSettingsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"putUdmEventsAggregatesSettings",
		[]interface{}{value},
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) PutUdmEventsSettings(value *ChronicleBigQueryExportUdmEventsSettings) {
	if err := c.validatePutUdmEventsSettingsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"putUdmEventsSettings",
		[]interface{}{value},
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) ResetBigQueryExportPackage() {
	_jsii_.InvokeVoid(
		c,
		"resetBigQueryExportPackage",
		nil, // no parameters
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) ResetEntityGraphSettings() {
	_jsii_.InvokeVoid(
		c,
		"resetEntityGraphSettings",
		nil, // no parameters
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) ResetId() {
	_jsii_.InvokeVoid(
		c,
		"resetId",
		nil, // no parameters
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) ResetIocMatchesSettings() {
	_jsii_.InvokeVoid(
		c,
		"resetIocMatchesSettings",
		nil, // no parameters
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		c,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) ResetProject() {
	_jsii_.InvokeVoid(
		c,
		"resetProject",
		nil, // no parameters
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) ResetRuleDetectionsSettings() {
	_jsii_.InvokeVoid(
		c,
		"resetRuleDetectionsSettings",
		nil, // no parameters
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) ResetTimeouts() {
	_jsii_.InvokeVoid(
		c,
		"resetTimeouts",
		nil, // no parameters
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) ResetUdmEventsAggregatesSettings() {
	_jsii_.InvokeVoid(
		c,
		"resetUdmEventsAggregatesSettings",
		nil, // no parameters
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) ResetUdmEventsSettings() {
	_jsii_.InvokeVoid(
		c,
		"resetUdmEventsSettings",
		nil, // no parameters
	)
}

func (c *jsiiProxy_ChronicleBigQueryExport) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		c,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_ChronicleBigQueryExport) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		c,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_ChronicleBigQueryExport) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		c,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_ChronicleBigQueryExport) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		c,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_ChronicleBigQueryExport) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_ChronicleBigQueryExport) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		c,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

