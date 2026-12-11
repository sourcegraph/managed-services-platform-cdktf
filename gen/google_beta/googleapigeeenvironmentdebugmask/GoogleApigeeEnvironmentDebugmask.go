package googleapigeeenvironmentdebugmask

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google_beta/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google_beta/googleapigeeenvironmentdebugmask/internal"
)

// Represents a {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_apigee_environment_debugmask google_apigee_environment_debugmask}.
type GoogleApigeeEnvironmentDebugmask interface {
	cdktf.TerraformResource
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
	EnvId() *string
	SetEnvId(val *string)
	EnvIdInput() *string
	FaultXPaths() *[]*string
	SetFaultXPaths(val *[]*string)
	FaultXPathsInput() *[]*string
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
	Name() *string
	Namespaces() *map[string]*string
	SetNamespaces(val *map[string]*string)
	NamespacesInput() *map[string]*string
	// The tree node.
	Node() constructs.Node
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
	RequestJsonPaths() *[]*string
	SetRequestJsonPaths(val *[]*string)
	RequestJsonPathsInput() *[]*string
	RequestXPaths() *[]*string
	SetRequestXPaths(val *[]*string)
	RequestXPathsInput() *[]*string
	ResponseJsonPaths() *[]*string
	SetResponseJsonPaths(val *[]*string)
	ResponseJsonPathsInput() *[]*string
	ResponseXPaths() *[]*string
	SetResponseXPaths(val *[]*string)
	ResponseXPathsInput() *[]*string
	// Experimental.
	TerraformGeneratorMetadata() *cdktf.TerraformProviderGeneratorMetadata
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	Timeouts() GoogleApigeeEnvironmentDebugmaskTimeoutsOutputReference
	TimeoutsInput() interface{}
	Variables() *[]*string
	SetVariables(val *[]*string)
	VariablesInput() *[]*string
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
	PutTimeouts(value *GoogleApigeeEnvironmentDebugmaskTimeouts)
	ResetFaultXPaths()
	ResetId()
	ResetNamespaces()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetRequestJsonPaths()
	ResetRequestXPaths()
	ResetResponseJsonPaths()
	ResetResponseXPaths()
	ResetTimeouts()
	ResetVariables()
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

// The jsii proxy struct for GoogleApigeeEnvironmentDebugmask
type jsiiProxy_GoogleApigeeEnvironmentDebugmask struct {
	internal.Type__cdktfTerraformResource
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) CdktfStack() cdktf.TerraformStack {
	var returns cdktf.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) Connection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) EnvId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"envId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) EnvIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"envIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) FaultXPaths() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"faultXPaths",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) FaultXPathsInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"faultXPathsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ForEach() cdktf.ITerraformIterator {
	var returns cdktf.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) IdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"idInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) Lifecycle() *cdktf.TerraformResourceLifecycle {
	var returns *cdktf.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) Namespaces() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"namespaces",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) NamespacesInput() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"namespacesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) Provider() cdktf.TerraformProvider {
	var returns cdktf.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) Provisioners() *[]interface{} {
	var returns *[]interface{}
	_jsii_.Get(
		j,
		"provisioners",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) RequestJsonPaths() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"requestJsonPaths",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) RequestJsonPathsInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"requestJsonPathsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) RequestXPaths() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"requestXPaths",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) RequestXPathsInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"requestXPathsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ResponseJsonPaths() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"responseJsonPaths",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ResponseJsonPathsInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"responseJsonPathsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ResponseXPaths() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"responseXPaths",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ResponseXPathsInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"responseXPathsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) TerraformGeneratorMetadata() *cdktf.TerraformProviderGeneratorMetadata {
	var returns *cdktf.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) Timeouts() GoogleApigeeEnvironmentDebugmaskTimeoutsOutputReference {
	var returns GoogleApigeeEnvironmentDebugmaskTimeoutsOutputReference
	_jsii_.Get(
		j,
		"timeouts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) TimeoutsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"timeoutsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) Variables() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"variables",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask) VariablesInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"variablesInput",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_apigee_environment_debugmask google_apigee_environment_debugmask} Resource.
func NewGoogleApigeeEnvironmentDebugmask(scope constructs.Construct, id *string, config *GoogleApigeeEnvironmentDebugmaskConfig) GoogleApigeeEnvironmentDebugmask {
	_init_.Initialize()

	if err := validateNewGoogleApigeeEnvironmentDebugmaskParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_GoogleApigeeEnvironmentDebugmask{}

	_jsii_.Create(
		"@cdktf/provider-google_beta.googleApigeeEnvironmentDebugmask.GoogleApigeeEnvironmentDebugmask",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_apigee_environment_debugmask google_apigee_environment_debugmask} Resource.
func NewGoogleApigeeEnvironmentDebugmask_Override(g GoogleApigeeEnvironmentDebugmask, scope constructs.Construct, id *string, config *GoogleApigeeEnvironmentDebugmaskConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google_beta.googleApigeeEnvironmentDebugmask.GoogleApigeeEnvironmentDebugmask",
		[]interface{}{scope, id, config},
		g,
	)
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask)SetConnection(val interface{}) {
	if err := j.validateSetConnectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"connection",
		val,
	)
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask)SetEnvId(val *string) {
	if err := j.validateSetEnvIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"envId",
		val,
	)
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask)SetFaultXPaths(val *[]*string) {
	if err := j.validateSetFaultXPathsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"faultXPaths",
		val,
	)
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask)SetForEach(val cdktf.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask)SetId(val *string) {
	if err := j.validateSetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"id",
		val,
	)
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask)SetLifecycle(val *cdktf.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask)SetNamespaces(val *map[string]*string) {
	if err := j.validateSetNamespacesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"namespaces",
		val,
	)
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask)SetProvider(val cdktf.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask)SetProvisioners(val *[]interface{}) {
	if err := j.validateSetProvisionersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"provisioners",
		val,
	)
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask)SetRequestJsonPaths(val *[]*string) {
	if err := j.validateSetRequestJsonPathsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"requestJsonPaths",
		val,
	)
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask)SetRequestXPaths(val *[]*string) {
	if err := j.validateSetRequestXPathsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"requestXPaths",
		val,
	)
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask)SetResponseJsonPaths(val *[]*string) {
	if err := j.validateSetResponseJsonPathsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"responseJsonPaths",
		val,
	)
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask)SetResponseXPaths(val *[]*string) {
	if err := j.validateSetResponseXPathsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"responseXPaths",
		val,
	)
}

func (j *jsiiProxy_GoogleApigeeEnvironmentDebugmask)SetVariables(val *[]*string) {
	if err := j.validateSetVariablesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"variables",
		val,
	)
}

// Generates CDKTF code for importing a GoogleApigeeEnvironmentDebugmask resource upon running "cdktf plan <stack-name>".
func GoogleApigeeEnvironmentDebugmask_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktf.TerraformProvider) cdktf.ImportableResource {
	_init_.Initialize()

	if err := validateGoogleApigeeEnvironmentDebugmask_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktf.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktf/provider-google_beta.googleApigeeEnvironmentDebugmask.GoogleApigeeEnvironmentDebugmask",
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
func GoogleApigeeEnvironmentDebugmask_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateGoogleApigeeEnvironmentDebugmask_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google_beta.googleApigeeEnvironmentDebugmask.GoogleApigeeEnvironmentDebugmask",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func GoogleApigeeEnvironmentDebugmask_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateGoogleApigeeEnvironmentDebugmask_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google_beta.googleApigeeEnvironmentDebugmask.GoogleApigeeEnvironmentDebugmask",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func GoogleApigeeEnvironmentDebugmask_IsTerraformResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateGoogleApigeeEnvironmentDebugmask_IsTerraformResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google_beta.googleApigeeEnvironmentDebugmask.GoogleApigeeEnvironmentDebugmask",
		"isTerraformResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func GoogleApigeeEnvironmentDebugmask_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktf/provider-google_beta.googleApigeeEnvironmentDebugmask.GoogleApigeeEnvironmentDebugmask",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) AddMoveTarget(moveTarget *string) {
	if err := g.validateAddMoveTargetParameters(moveTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"addMoveTarget",
		[]interface{}{moveTarget},
	)
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) AddOverride(path *string, value interface{}) {
	if err := g.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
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

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) GetStringAttribute(terraformAttribute *string) *string {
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

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) HasResourceMove() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		g,
		"hasResourceMove",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ImportFrom(id *string, provider cdktf.TerraformProvider) {
	if err := g.validateImportFromParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"importFrom",
		[]interface{}{id, provider},
	)
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) InterpolationForAttribute(terraformAttribute *string) cdktf.IResolvable {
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

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) MoveFromId(id *string) {
	if err := g.validateMoveFromIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"moveFromId",
		[]interface{}{id},
	)
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) MoveTo(moveTarget *string, index interface{}) {
	if err := g.validateMoveToParameters(moveTarget, index); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"moveTo",
		[]interface{}{moveTarget, index},
	)
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) MoveToId(id *string) {
	if err := g.validateMoveToIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"moveToId",
		[]interface{}{id},
	)
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) OverrideLogicalId(newLogicalId *string) {
	if err := g.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) PutTimeouts(value *GoogleApigeeEnvironmentDebugmaskTimeouts) {
	if err := g.validatePutTimeoutsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putTimeouts",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ResetFaultXPaths() {
	_jsii_.InvokeVoid(
		g,
		"resetFaultXPaths",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ResetId() {
	_jsii_.InvokeVoid(
		g,
		"resetId",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ResetNamespaces() {
	_jsii_.InvokeVoid(
		g,
		"resetNamespaces",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		g,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ResetRequestJsonPaths() {
	_jsii_.InvokeVoid(
		g,
		"resetRequestJsonPaths",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ResetRequestXPaths() {
	_jsii_.InvokeVoid(
		g,
		"resetRequestXPaths",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ResetResponseJsonPaths() {
	_jsii_.InvokeVoid(
		g,
		"resetResponseJsonPaths",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ResetResponseXPaths() {
	_jsii_.InvokeVoid(
		g,
		"resetResponseXPaths",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ResetTimeouts() {
	_jsii_.InvokeVoid(
		g,
		"resetTimeouts",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ResetVariables() {
	_jsii_.InvokeVoid(
		g,
		"resetVariables",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		g,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		g,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		g,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		g,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		g,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleApigeeEnvironmentDebugmask) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		g,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

