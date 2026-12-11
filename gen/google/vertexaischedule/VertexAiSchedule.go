package vertexaischedule

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google/vertexaischedule/internal"
)

// Represents a {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/vertex_ai_schedule google_vertex_ai_schedule}.
type VertexAiSchedule interface {
	cdktf.TerraformResource
	AllowQueueing() interface{}
	SetAllowQueueing(val interface{})
	AllowQueueingInput() interface{}
	CatchUp() cdktf.IResolvable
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
	CreateNotebookExecutionJobRequest() VertexAiScheduleCreateNotebookExecutionJobRequestOutputReference
	CreateNotebookExecutionJobRequestInput() *VertexAiScheduleCreateNotebookExecutionJobRequest
	CreatePipelineJobRequest() VertexAiScheduleCreatePipelineJobRequestOutputReference
	CreatePipelineJobRequestInput() *VertexAiScheduleCreatePipelineJobRequest
	CreateTime() *string
	Cron() *string
	SetCron(val *string)
	CronInput() *string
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
	EndTime() *string
	SetEndTime(val *string)
	EndTimeInput() *string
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
	LastPauseTime() *string
	LastResumeTime() *string
	LastScheduledRunResponse() VertexAiScheduleLastScheduledRunResponseList
	// Experimental.
	Lifecycle() *cdktf.TerraformResourceLifecycle
	// Experimental.
	SetLifecycle(val *cdktf.TerraformResourceLifecycle)
	Location() *string
	SetLocation(val *string)
	LocationInput() *string
	MaxConcurrentActiveRunCount() *string
	SetMaxConcurrentActiveRunCount(val *string)
	MaxConcurrentActiveRunCountInput() *string
	MaxConcurrentRunCount() *string
	SetMaxConcurrentRunCount(val *string)
	MaxConcurrentRunCountInput() *string
	MaxRunCount() *string
	SetMaxRunCount(val *string)
	MaxRunCountInput() *string
	Name() *string
	NextRunTime() *string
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
	StartedRunCount() *string
	StartTime() *string
	SetStartTime(val *string)
	StartTimeInput() *string
	State() *string
	// Experimental.
	TerraformGeneratorMetadata() *cdktf.TerraformProviderGeneratorMetadata
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	Timeouts() VertexAiScheduleTimeoutsOutputReference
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
	PutCreateNotebookExecutionJobRequest(value *VertexAiScheduleCreateNotebookExecutionJobRequest)
	PutCreatePipelineJobRequest(value *VertexAiScheduleCreatePipelineJobRequest)
	PutTimeouts(value *VertexAiScheduleTimeouts)
	ResetAllowQueueing()
	ResetCreateNotebookExecutionJobRequest()
	ResetCreatePipelineJobRequest()
	ResetCron()
	ResetDeletionPolicy()
	ResetEndTime()
	ResetId()
	ResetMaxConcurrentActiveRunCount()
	ResetMaxRunCount()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetProject()
	ResetStartTime()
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

// The jsii proxy struct for VertexAiSchedule
type jsiiProxy_VertexAiSchedule struct {
	internal.Type__cdktfTerraformResource
}

func (j *jsiiProxy_VertexAiSchedule) AllowQueueing() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"allowQueueing",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) AllowQueueingInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"allowQueueingInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) CatchUp() cdktf.IResolvable {
	var returns cdktf.IResolvable
	_jsii_.Get(
		j,
		"catchUp",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) CdktfStack() cdktf.TerraformStack {
	var returns cdktf.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) Connection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) CreateNotebookExecutionJobRequest() VertexAiScheduleCreateNotebookExecutionJobRequestOutputReference {
	var returns VertexAiScheduleCreateNotebookExecutionJobRequestOutputReference
	_jsii_.Get(
		j,
		"createNotebookExecutionJobRequest",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) CreateNotebookExecutionJobRequestInput() *VertexAiScheduleCreateNotebookExecutionJobRequest {
	var returns *VertexAiScheduleCreateNotebookExecutionJobRequest
	_jsii_.Get(
		j,
		"createNotebookExecutionJobRequestInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) CreatePipelineJobRequest() VertexAiScheduleCreatePipelineJobRequestOutputReference {
	var returns VertexAiScheduleCreatePipelineJobRequestOutputReference
	_jsii_.Get(
		j,
		"createPipelineJobRequest",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) CreatePipelineJobRequestInput() *VertexAiScheduleCreatePipelineJobRequest {
	var returns *VertexAiScheduleCreatePipelineJobRequest
	_jsii_.Get(
		j,
		"createPipelineJobRequestInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) CreateTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"createTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) Cron() *string {
	var returns *string
	_jsii_.Get(
		j,
		"cron",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) CronInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"cronInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) DeletionPolicy() *string {
	var returns *string
	_jsii_.Get(
		j,
		"deletionPolicy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) DeletionPolicyInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"deletionPolicyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) DisplayName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"displayName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) DisplayNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"displayNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) EndTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"endTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) EndTimeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"endTimeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) ForEach() cdktf.ITerraformIterator {
	var returns cdktf.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) IdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"idInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) LastPauseTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"lastPauseTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) LastResumeTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"lastResumeTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) LastScheduledRunResponse() VertexAiScheduleLastScheduledRunResponseList {
	var returns VertexAiScheduleLastScheduledRunResponseList
	_jsii_.Get(
		j,
		"lastScheduledRunResponse",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) Lifecycle() *cdktf.TerraformResourceLifecycle {
	var returns *cdktf.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) Location() *string {
	var returns *string
	_jsii_.Get(
		j,
		"location",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) LocationInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"locationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) MaxConcurrentActiveRunCount() *string {
	var returns *string
	_jsii_.Get(
		j,
		"maxConcurrentActiveRunCount",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) MaxConcurrentActiveRunCountInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"maxConcurrentActiveRunCountInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) MaxConcurrentRunCount() *string {
	var returns *string
	_jsii_.Get(
		j,
		"maxConcurrentRunCount",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) MaxConcurrentRunCountInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"maxConcurrentRunCountInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) MaxRunCount() *string {
	var returns *string
	_jsii_.Get(
		j,
		"maxRunCount",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) MaxRunCountInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"maxRunCountInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) NextRunTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nextRunTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) Project() *string {
	var returns *string
	_jsii_.Get(
		j,
		"project",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) ProjectInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"projectInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) Provider() cdktf.TerraformProvider {
	var returns cdktf.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) Provisioners() *[]interface{} {
	var returns *[]interface{}
	_jsii_.Get(
		j,
		"provisioners",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) StartedRunCount() *string {
	var returns *string
	_jsii_.Get(
		j,
		"startedRunCount",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) StartTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"startTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) StartTimeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"startTimeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) State() *string {
	var returns *string
	_jsii_.Get(
		j,
		"state",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) TerraformGeneratorMetadata() *cdktf.TerraformProviderGeneratorMetadata {
	var returns *cdktf.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) Timeouts() VertexAiScheduleTimeoutsOutputReference {
	var returns VertexAiScheduleTimeoutsOutputReference
	_jsii_.Get(
		j,
		"timeouts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) TimeoutsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"timeoutsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VertexAiSchedule) UpdateTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"updateTime",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/vertex_ai_schedule google_vertex_ai_schedule} Resource.
func NewVertexAiSchedule(scope constructs.Construct, id *string, config *VertexAiScheduleConfig) VertexAiSchedule {
	_init_.Initialize()

	if err := validateNewVertexAiScheduleParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_VertexAiSchedule{}

	_jsii_.Create(
		"@cdktf/provider-google.vertexAiSchedule.VertexAiSchedule",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/vertex_ai_schedule google_vertex_ai_schedule} Resource.
func NewVertexAiSchedule_Override(v VertexAiSchedule, scope constructs.Construct, id *string, config *VertexAiScheduleConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google.vertexAiSchedule.VertexAiSchedule",
		[]interface{}{scope, id, config},
		v,
	)
}

func (j *jsiiProxy_VertexAiSchedule)SetAllowQueueing(val interface{}) {
	if err := j.validateSetAllowQueueingParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"allowQueueing",
		val,
	)
}

func (j *jsiiProxy_VertexAiSchedule)SetConnection(val interface{}) {
	if err := j.validateSetConnectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"connection",
		val,
	)
}

func (j *jsiiProxy_VertexAiSchedule)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_VertexAiSchedule)SetCron(val *string) {
	if err := j.validateSetCronParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"cron",
		val,
	)
}

func (j *jsiiProxy_VertexAiSchedule)SetDeletionPolicy(val *string) {
	if err := j.validateSetDeletionPolicyParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"deletionPolicy",
		val,
	)
}

func (j *jsiiProxy_VertexAiSchedule)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_VertexAiSchedule)SetDisplayName(val *string) {
	if err := j.validateSetDisplayNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"displayName",
		val,
	)
}

func (j *jsiiProxy_VertexAiSchedule)SetEndTime(val *string) {
	if err := j.validateSetEndTimeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"endTime",
		val,
	)
}

func (j *jsiiProxy_VertexAiSchedule)SetForEach(val cdktf.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_VertexAiSchedule)SetId(val *string) {
	if err := j.validateSetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"id",
		val,
	)
}

func (j *jsiiProxy_VertexAiSchedule)SetLifecycle(val *cdktf.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_VertexAiSchedule)SetLocation(val *string) {
	if err := j.validateSetLocationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"location",
		val,
	)
}

func (j *jsiiProxy_VertexAiSchedule)SetMaxConcurrentActiveRunCount(val *string) {
	if err := j.validateSetMaxConcurrentActiveRunCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"maxConcurrentActiveRunCount",
		val,
	)
}

func (j *jsiiProxy_VertexAiSchedule)SetMaxConcurrentRunCount(val *string) {
	if err := j.validateSetMaxConcurrentRunCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"maxConcurrentRunCount",
		val,
	)
}

func (j *jsiiProxy_VertexAiSchedule)SetMaxRunCount(val *string) {
	if err := j.validateSetMaxRunCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"maxRunCount",
		val,
	)
}

func (j *jsiiProxy_VertexAiSchedule)SetProject(val *string) {
	if err := j.validateSetProjectParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"project",
		val,
	)
}

func (j *jsiiProxy_VertexAiSchedule)SetProvider(val cdktf.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_VertexAiSchedule)SetProvisioners(val *[]interface{}) {
	if err := j.validateSetProvisionersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"provisioners",
		val,
	)
}

func (j *jsiiProxy_VertexAiSchedule)SetStartTime(val *string) {
	if err := j.validateSetStartTimeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"startTime",
		val,
	)
}

// Generates CDKTF code for importing a VertexAiSchedule resource upon running "cdktf plan <stack-name>".
func VertexAiSchedule_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktf.TerraformProvider) cdktf.ImportableResource {
	_init_.Initialize()

	if err := validateVertexAiSchedule_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktf.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktf/provider-google.vertexAiSchedule.VertexAiSchedule",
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
func VertexAiSchedule_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateVertexAiSchedule_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google.vertexAiSchedule.VertexAiSchedule",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func VertexAiSchedule_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateVertexAiSchedule_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google.vertexAiSchedule.VertexAiSchedule",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func VertexAiSchedule_IsTerraformResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateVertexAiSchedule_IsTerraformResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktf/provider-google.vertexAiSchedule.VertexAiSchedule",
		"isTerraformResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func VertexAiSchedule_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktf/provider-google.vertexAiSchedule.VertexAiSchedule",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (v *jsiiProxy_VertexAiSchedule) AddMoveTarget(moveTarget *string) {
	if err := v.validateAddMoveTargetParameters(moveTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"addMoveTarget",
		[]interface{}{moveTarget},
	)
}

func (v *jsiiProxy_VertexAiSchedule) AddOverride(path *string, value interface{}) {
	if err := v.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (v *jsiiProxy_VertexAiSchedule) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := v.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		v,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiSchedule) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
	if err := v.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		v,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiSchedule) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := v.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		v,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiSchedule) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := v.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		v,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiSchedule) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := v.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		v,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiSchedule) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := v.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		v,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiSchedule) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := v.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		v,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiSchedule) GetStringAttribute(terraformAttribute *string) *string {
	if err := v.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		v,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiSchedule) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := v.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		v,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiSchedule) HasResourceMove() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		v,
		"hasResourceMove",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiSchedule) ImportFrom(id *string, provider cdktf.TerraformProvider) {
	if err := v.validateImportFromParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"importFrom",
		[]interface{}{id, provider},
	)
}

func (v *jsiiProxy_VertexAiSchedule) InterpolationForAttribute(terraformAttribute *string) cdktf.IResolvable {
	if err := v.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		v,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiSchedule) MoveFromId(id *string) {
	if err := v.validateMoveFromIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"moveFromId",
		[]interface{}{id},
	)
}

func (v *jsiiProxy_VertexAiSchedule) MoveTo(moveTarget *string, index interface{}) {
	if err := v.validateMoveToParameters(moveTarget, index); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"moveTo",
		[]interface{}{moveTarget, index},
	)
}

func (v *jsiiProxy_VertexAiSchedule) MoveToId(id *string) {
	if err := v.validateMoveToIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"moveToId",
		[]interface{}{id},
	)
}

func (v *jsiiProxy_VertexAiSchedule) OverrideLogicalId(newLogicalId *string) {
	if err := v.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (v *jsiiProxy_VertexAiSchedule) PutCreateNotebookExecutionJobRequest(value *VertexAiScheduleCreateNotebookExecutionJobRequest) {
	if err := v.validatePutCreateNotebookExecutionJobRequestParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"putCreateNotebookExecutionJobRequest",
		[]interface{}{value},
	)
}

func (v *jsiiProxy_VertexAiSchedule) PutCreatePipelineJobRequest(value *VertexAiScheduleCreatePipelineJobRequest) {
	if err := v.validatePutCreatePipelineJobRequestParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"putCreatePipelineJobRequest",
		[]interface{}{value},
	)
}

func (v *jsiiProxy_VertexAiSchedule) PutTimeouts(value *VertexAiScheduleTimeouts) {
	if err := v.validatePutTimeoutsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"putTimeouts",
		[]interface{}{value},
	)
}

func (v *jsiiProxy_VertexAiSchedule) ResetAllowQueueing() {
	_jsii_.InvokeVoid(
		v,
		"resetAllowQueueing",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiSchedule) ResetCreateNotebookExecutionJobRequest() {
	_jsii_.InvokeVoid(
		v,
		"resetCreateNotebookExecutionJobRequest",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiSchedule) ResetCreatePipelineJobRequest() {
	_jsii_.InvokeVoid(
		v,
		"resetCreatePipelineJobRequest",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiSchedule) ResetCron() {
	_jsii_.InvokeVoid(
		v,
		"resetCron",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiSchedule) ResetDeletionPolicy() {
	_jsii_.InvokeVoid(
		v,
		"resetDeletionPolicy",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiSchedule) ResetEndTime() {
	_jsii_.InvokeVoid(
		v,
		"resetEndTime",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiSchedule) ResetId() {
	_jsii_.InvokeVoid(
		v,
		"resetId",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiSchedule) ResetMaxConcurrentActiveRunCount() {
	_jsii_.InvokeVoid(
		v,
		"resetMaxConcurrentActiveRunCount",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiSchedule) ResetMaxRunCount() {
	_jsii_.InvokeVoid(
		v,
		"resetMaxRunCount",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiSchedule) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		v,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiSchedule) ResetProject() {
	_jsii_.InvokeVoid(
		v,
		"resetProject",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiSchedule) ResetStartTime() {
	_jsii_.InvokeVoid(
		v,
		"resetStartTime",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiSchedule) ResetTimeouts() {
	_jsii_.InvokeVoid(
		v,
		"resetTimeouts",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VertexAiSchedule) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		v,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiSchedule) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		v,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiSchedule) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		v,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiSchedule) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		v,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiSchedule) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		v,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VertexAiSchedule) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		v,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

