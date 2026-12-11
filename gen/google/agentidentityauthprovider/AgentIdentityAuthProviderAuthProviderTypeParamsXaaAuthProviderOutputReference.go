package agentidentityauthprovider

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google/jsii"

	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google/agentidentityauthprovider/internal"
)

type AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference interface {
	cdktf.ComplexObject
	AdditionalParameters() *map[string]*string
	SetAdditionalParameters(val *map[string]*string)
	AdditionalParametersInput() *map[string]*string
	ClientAssertionJwtAuth() AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderClientAssertionJwtAuthOutputReference
	ClientAssertionJwtAuthInput() *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderClientAssertionJwtAuth
	ClientSecretAuth() AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderClientSecretAuthOutputReference
	ClientSecretAuthInput() *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderClientSecretAuth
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
	CustomIssuer() AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderCustomIssuerOutputReference
	CustomIssuerInput() *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderCustomIssuer
	// Experimental.
	Fqn() *string
	IdTokenInput() AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderIdTokenInputOutputReference
	IdTokenInputInput() *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderIdTokenInput
	InternalValue() *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProvider
	SetInternalValue(val *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProvider)
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktf.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktf.IInterpolatingParent)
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
	PutClientAssertionJwtAuth(value *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderClientAssertionJwtAuth)
	PutClientSecretAuth(value *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderClientSecretAuth)
	PutCustomIssuer(value *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderCustomIssuer)
	PutIdTokenInput(value *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderIdTokenInput)
	ResetAdditionalParameters()
	ResetClientAssertionJwtAuth()
	ResetClientSecretAuth()
	ResetCustomIssuer()
	ResetIdTokenInput()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(_context cdktf.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference
type jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference struct {
	internal.Type__cdktfComplexObject
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) AdditionalParameters() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"additionalParameters",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) AdditionalParametersInput() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"additionalParametersInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) ClientAssertionJwtAuth() AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderClientAssertionJwtAuthOutputReference {
	var returns AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderClientAssertionJwtAuthOutputReference
	_jsii_.Get(
		j,
		"clientAssertionJwtAuth",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) ClientAssertionJwtAuthInput() *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderClientAssertionJwtAuth {
	var returns *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderClientAssertionJwtAuth
	_jsii_.Get(
		j,
		"clientAssertionJwtAuthInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) ClientSecretAuth() AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderClientSecretAuthOutputReference {
	var returns AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderClientSecretAuthOutputReference
	_jsii_.Get(
		j,
		"clientSecretAuth",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) ClientSecretAuthInput() *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderClientSecretAuth {
	var returns *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderClientSecretAuth
	_jsii_.Get(
		j,
		"clientSecretAuthInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) CustomIssuer() AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderCustomIssuerOutputReference {
	var returns AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderCustomIssuerOutputReference
	_jsii_.Get(
		j,
		"customIssuer",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) CustomIssuerInput() *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderCustomIssuer {
	var returns *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderCustomIssuer
	_jsii_.Get(
		j,
		"customIssuerInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) IdTokenInput() AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderIdTokenInputOutputReference {
	var returns AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderIdTokenInputOutputReference
	_jsii_.Get(
		j,
		"idTokenInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) IdTokenInputInput() *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderIdTokenInput {
	var returns *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderIdTokenInput
	_jsii_.Get(
		j,
		"idTokenInputInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) InternalValue() *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProvider {
	var returns *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProvider
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) TerraformResource() cdktf.IInterpolatingParent {
	var returns cdktf.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewAgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference(terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference {
	_init_.Initialize()

	if err := validateNewAgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference{}

	_jsii_.Create(
		"@cdktf/provider-google.agentIdentityAuthProvider.AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewAgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference_Override(a AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference, terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google.agentIdentityAuthProvider.AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		a,
	)
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference)SetAdditionalParameters(val *map[string]*string) {
	if err := j.validateSetAdditionalParametersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"additionalParameters",
		val,
	)
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference)SetInternalValue(val *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProvider) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference)SetTerraformResource(val cdktf.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := a.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		a,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
	if err := a.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		a,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := a.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		a,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := a.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		a,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := a.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		a,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := a.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		a,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := a.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		a,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := a.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		a,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := a.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		a,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) InterpolationAsList() cdktf.IResolvable {
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		a,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) InterpolationForAttribute(property *string) cdktf.IResolvable {
	if err := a.validateInterpolationForAttributeParameters(property); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		a,
		"interpolationForAttribute",
		[]interface{}{property},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) PutClientAssertionJwtAuth(value *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderClientAssertionJwtAuth) {
	if err := a.validatePutClientAssertionJwtAuthParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putClientAssertionJwtAuth",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) PutClientSecretAuth(value *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderClientSecretAuth) {
	if err := a.validatePutClientSecretAuthParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putClientSecretAuth",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) PutCustomIssuer(value *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderCustomIssuer) {
	if err := a.validatePutCustomIssuerParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putCustomIssuer",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) PutIdTokenInput(value *AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderIdTokenInput) {
	if err := a.validatePutIdTokenInputParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putIdTokenInput",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) ResetAdditionalParameters() {
	_jsii_.InvokeVoid(
		a,
		"resetAdditionalParameters",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) ResetClientAssertionJwtAuth() {
	_jsii_.InvokeVoid(
		a,
		"resetClientAssertionJwtAuth",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) ResetClientSecretAuth() {
	_jsii_.InvokeVoid(
		a,
		"resetClientSecretAuth",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) ResetCustomIssuer() {
	_jsii_.InvokeVoid(
		a,
		"resetCustomIssuer",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) ResetIdTokenInput() {
	_jsii_.InvokeVoid(
		a,
		"resetIdTokenInput",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) Resolve(_context cdktf.IResolveContext) interface{} {
	if err := a.validateResolveParameters(_context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		a,
		"resolve",
		[]interface{}{_context},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AgentIdentityAuthProviderAuthProviderTypeParamsXaaAuthProviderOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

